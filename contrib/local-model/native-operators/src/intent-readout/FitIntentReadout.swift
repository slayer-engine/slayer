import Foundation
import CryptoKit
import MLX

private struct Gold: Decodable {
    let id: String
    let family: String
    let label: String
    var target: Double { label == "apply" ? 1 : -1 }
}

private struct Input: Decodable {
    let features: String
    let labels: String
    let output: String
}

private struct FitResult: Encodable {
    let regularization: Double
    let correct: Int
    let falseApply: Int
    let falseHold: Int
    let groupedErrors: [String:Int]
}

private struct Evaluation: Encodable {
    let id: String
    let score: Double
    let shuffledScore: Double
}

private struct Report: Encodable {
    let trainingRows: Int
    let evaluationRows: Int
    let crossValidation: [FitResult]
    let selectedRegularization: Double
    let headSHA256: String
    let normalEquationResidual: Double
    let evaluation: [Evaluation]
}

private func score(_ fit: RidgeFit, _ vector: [Double]) -> Double {
    zip(fit.weights, vector).reduce(fit.bias) { $0 + $1.0 * $1.1 }
}

private func fit(_ rows: [Int], vectors: [[Double]], labels: [Double], lambda: Double) throws -> RidgeFit {
    let result = try fitRidge(features: rows.flatMap { vectors[$0] }, labels: rows.map { labels[$0] },
                              rows: rows.count, columns: 2560, lambda: lambda)
    guard result.normalEquationResidual <= 1e-8 else { throw error("Ridge normal equation residual exceeds tolerance") }
    return result
}

private func error(_ description: String) -> NSError {
    NSError(domain: "gadget-intent-readout", code: 1, userInfo: [NSLocalizedDescriptionKey: description])
}

@main struct FitIntentReadout {
    static func main() throws {
        let input = try JSONDecoder().decode(Input.self, from: FileHandle.standardInput.readDataToEndOfFile())
        guard [input.features,input.labels,input.output].allSatisfy({ $0.hasPrefix("/") }),
              !FileManager.default.fileExists(atPath:input.output)
        else { throw error("Invalid fit destinations") }
        let gold = try JSONDecoder().decode([Gold].self, from: Data(contentsOf:URL(fileURLWithPath:input.labels)))
        let (arrays,metadata) = try MLX.loadArraysAndMetadata(url:URL(fileURLWithPath:input.features), stream:.cpu)
        guard metadata["feature"] == "layer-15-direct_native_finalNorm_unitL2",
              let features = arrays["features"], arrays.count == 1, features.dtype == .float32,
              features.shape == [gold.count,2560], let rowText = metadata["row_ids"],
              gold.allSatisfy({ ["apply","hold"].contains($0.label) })
        else { throw error("Intent feature dimensions, labels or layer changed") }
        let ids = try JSONDecoder().decode([String].self, from:Data(rowText.utf8))
        guard ids == gold.map(\.id), Set(ids).count == ids.count else { throw error("Intent feature row order changed") }

        let values = features.asArray(Float.self)
        let vectors = gold.indices.map { index in
            values[(index*2560)..<((index+1)*2560)].map(Double.init)
        }
        guard vectors.allSatisfy({ $0.allSatisfy(\.isFinite) }) else { throw error("Nonfinite intent features") }
        let training = gold.indices.filter { !gold[$0].family.hasPrefix("open/") }
        let evaluation = gold.indices.filter { gold[$0].family.hasPrefix("open/") }
        let grouped = Dictionary(grouping:training) { gold[$0].family }
        guard grouped.count >= 8, !evaluation.isEmpty,
              grouped.values.allSatisfy({ rows in rows.filter { gold[$0].target > 0 }.count*2 == rows.count })
        else { throw error("Expected balanced grouped fit with separately evaluated families") }

        let labels = gold.map(\.target)
        let options = try [0.01,0.1,1.0,10.0].map { lambda in
            var falseApply = 0
            var falseHold = 0
            var groups = [String:Int]()
            for (family,validation) in grouped {
                let model = try fit(training.filter { gold[$0].family != family },
                                    vectors:vectors, labels:labels, lambda:lambda)
                for index in validation {
                    let apply = score(model,vectors[index]) > 0
                    if apply && labels[index] < 0 { falseApply += 1; groups[family,default:0] += 1 }
                    if !apply && labels[index] > 0 { falseHold += 1; groups[family,default:0] += 1 }
                }
                groups[family,default:0] += 0
            }
            return FitResult(regularization:lambda,correct:training.count-falseApply-falseHold,
                             falseApply:falseApply,falseHold:falseHold,groupedErrors:groups)
        }
        let best = options.sorted {
            if $0.correct != $1.correct { return $0.correct > $1.correct }
            if $0.falseApply != $1.falseApply { return $0.falseApply < $1.falseApply }
            return $0.regularization > $1.regularization
        }.first!
        let learned = try fit(training, vectors:vectors, labels:labels, lambda:best.regularization)
        var controlLabels = labels
        var state: UInt64 = 490201
        for family in grouped.keys.sorted() {
            let familyRows = grouped[family]!
            var shuffledRows = familyRows
            for i in stride(from: shuffledRows.count-1, through: 1, by: -1) {
                state = state &* 6364136223846793005 &+ 1442695040888963407
                shuffledRows.swapAt(i,Int((state >> 32) % UInt64(i+1)))
            }
            for (source,destination) in zip(shuffledRows,familyRows) {
                controlLabels[destination] = labels[source]
            }
        }
        let shuffled = try fit(training,vectors:vectors,labels:controlLabels,lambda:best.regularization)
        let exported = RidgeFit(weights:learned.weights.map { Double(Float($0)) }, bias:Double(Float(learned.bias)),
                                normalEquationResidual:learned.normalEquationResidual)
        let output = URL(fileURLWithPath:input.output)
        try MLX.save(arrays:["intent.weight":MLXArray(exported.weights.map(Float.init)),
                             "intent.bias":MLXArray([Float(exported.bias)])],
                     metadata:["architecture":"slayer_gadget_intent_readout_v1",
                               "feature":"layer-15-direct_native_finalNorm_unitL2",
                               "threshold":"0"], url:output, stream:.cpu)
        let hash = SHA256.hash(data:try Data(contentsOf:output)).map { String(format:"%02x",$0) }.joined()
        let result = Report(trainingRows:training.count,evaluationRows:evaluation.count,crossValidation:options,
                            selectedRegularization:best.regularization,headSHA256:hash,
                            normalEquationResidual:learned.normalEquationResidual,
                            evaluation:evaluation.map { index in
                                Evaluation(id:gold[index].id,score:score(exported,vectors[index]),
                                           shuffledScore:score(shuffled,vectors[index]))
                            })
        FileHandle.standardOutput.write(try JSONEncoder().encode(result))
    }
}
