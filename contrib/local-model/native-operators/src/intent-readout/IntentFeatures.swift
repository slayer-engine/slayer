import Foundation
import CryptoKit
import MLX
import MLXLMCommon
import Tokenizers

private struct Query: Decodable {
    let id: String
    let prompt: String
}

private struct Input: Decodable {
    let model: String
    let adapter: String
    let cacheBytes: Int
    let output: String
    let cases: [Query]
}

private struct Evidence: Encodable {
    let caseID: String
    let layerInvocations: Int
    let tokenCount: Int
    let featureSHA256: String
    let nativeMilliseconds: Double
    let directToken: Int
    let directMargin: Float
}

@main struct IntentFeatures {
    static func main() async throws {
        let input = try JSONDecoder().decode(Input.self, from: FileHandle.standardInput.readDataToEndOfFile())
        guard [input.model,input.adapter,input.output].allSatisfy({ $0.hasPrefix("/") }),
              input.output.hasSuffix(".safetensors"),
              !FileManager.default.fileExists(atPath: input.output),
              (0...(2 << 30)).contains(input.cacheBytes),
              (1...256).contains(input.cases.count),
              Set(input.cases.map(\.id)).count == input.cases.count,
              input.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && $0.prompt.utf8.count <= 8192 })
        else { throw failure("Invalid gadget intent feature request") }
        Memory.cacheLimit = input.cacheBytes
        let model = try loadProbeModel(model: input.model, adapter: input.adapter)
        let tokenizer = try await AutoTokenizer.from(modelFolder: URL(fileURLWithPath: input.model))
        guard model.languageModel.lmHead == nil,
              tokenizer.encode(text: "apply") == [9974], tokenizer.encode(text: "hold") == [6084]
        else { throw failure("Gadget intent token identities changed") }
        let inner = model.languageModel.model
        let weight = inner.embedTokens.weight
        let direction = weight[9974].asType(.float32) - weight[6084].asType(.float32)
        eval(direction)
        Memory.clearCache()
        var features = [MLXArray]()
        for query in input.cases {
            let ids = tokenizer.encode(text: query.prompt)
            guard (1...1024).contains(ids.count) else { throw failure("Gadget intent case outside token scope") }
            let (feature,record) = try autoreleasepool {
                let started = DispatchTime.now().uptimeNanoseconds
                let cache = model.newCache(parameters: nil).map { Optional($0) }
                var feature: MLXArray?
                let prefix = try inner.prefillPrefix(MLXArray(ids).reshaped(1, ids.count), cache: cache,
                                                     decisionLayer: 15, mode: .active) { vector in
                    feature = vector
                    let score = sum(vector * direction).item(Float.self)
                    guard score.isFinite else { throw failure("Nonfinite vocabulary-row margin") }
                    return PrefixObservation(featureSHA256: "", score: score, threshold: 0, wouldRouteToNoop: true)
                }
                guard prefix.stopped, prefix.layerInvocations == 16, let feature, let observation = prefix.observation
                else { throw failure("The intent feature did not stop at layer 16") }
                let sha = feature.asArray(Float.self).withUnsafeBytes {
                    SHA256.hash(data: Data($0)).map { String(format: "%02x", $0) }.joined()
                }
                let record = Evidence(caseID: query.id, layerInvocations: prefix.layerInvocations, tokenCount: ids.count,
                    featureSHA256: sha, nativeMilliseconds: Double(DispatchTime.now().uptimeNanoseconds - started) / 1_000_000,
                    directToken: observation.score>0 ? 9974 : 6084, directMargin: observation.score)
                return (feature, record)
            }
            features.append(feature)
            var line = try JSONEncoder().encode(record)
            line.append(0x0a)
            FileHandle.standardOutput.write(line)
        }
        let ids = String(decoding: try JSONEncoder().encode(input.cases.map(\.id)), as: UTF8.self)
        try MLX.save(arrays: ["features": stacked(features)],
                     metadata: ["row_ids":ids, "feature":"layer-15-direct_native_finalNorm_unitL2",
                                "backbone_adapter":input.adapter], url: URL(fileURLWithPath: input.output))
    }
}
