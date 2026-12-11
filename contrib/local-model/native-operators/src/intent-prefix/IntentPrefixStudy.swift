import Foundation
import MLX
import MLXLMCommon
import Tokenizers

private struct Study: Decodable {
    let model: String
    let adapter: String
    let cacheBytes: Int
    let cases: [NoopCase]
}

private struct Observation: Encodable {
    let mode: String
    let layers: Int
    let token: Int
    let text: String
    let margin: Float?
    let milliseconds: Double
}

private struct Reading: Encodable {
    let caseID: String
    let inputTokens: Int
    let observations: [Observation]
    let generated: NoopRecord
}

private func elapsed(_ started: UInt64) -> Double {
    Double(DispatchTime.now().uptimeNanoseconds - started) / 1_000_000
}

private func contrast(_ feature: MLXArray, direction: MLXArray) throws -> Float {
    let margin = sum(feature * direction).item(Float.self)
    guard margin.isFinite, margin != 0 else { throw failure("Undefined intent margin") }
    return margin
}

private func observe(
    _ ids: [Int], model: ProbeQwen35Model, layer: Int, direction: MLXArray, tokens: [Int]
) throws -> Observation {
    let input = MLXArray(ids).reshaped(1, ids.count)
    let cache = model.newCache(parameters: nil).map { Optional($0) }
    let inner = model.languageModel.model
    let started = DispatchTime.now().uptimeNanoseconds
    let margin: Float
    if layer == 32 {
        margin = try contrast(noopFeature(inner(input, cache: cache)), direction: direction)
    } else {
        let prefix = try inner.prefillPrefix(
            input, cache: cache, decisionLayer: layer - 1, mode: .active
        ) { feature in
            let score = try contrast(feature, direction: direction)
            return PrefixObservation(featureSHA256: "", score: score, threshold: 0, wouldRouteToNoop: true)
        }
        guard prefix.stopped, prefix.layerInvocations == layer, let sample = prefix.observation else {
            throw failure("Layer cutoff did not execute")
        }
        margin = sample.score
    }
    return Observation(
        mode: "two-label", layers: layer, token: tokens[margin > 0 ? 0 : 1],
        text: margin > 0 ? "apply" : "hold", margin: margin, milliseconds: elapsed(started)
    )
}

@main struct IntentPrefixStudy {
    static func main() async throws {
        let request = try JSONDecoder().decode(Study.self, from: FileHandle.standardInput.readDataToEndOfFile())
        guard request.model.hasPrefix("/"), request.adapter.hasPrefix("/"),
              (0...(2 << 30)).contains(request.cacheBytes), (2...64).contains(request.cases.count),
              Set(request.cases.map(\.id)).count == request.cases.count,
              request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && $0.maxTokens == 8 })
        else { throw failure("Invalid input for intent cutoff study") }
        Memory.cacheLimit = request.cacheBytes
        let model = try loadProbeModel(model: request.model, adapter: request.adapter)
        let tokenizer = try await AutoTokenizer.from(modelFolder: URL(fileURLWithPath: request.model))
        let tokens = [9974, 6084]
        guard model.languageModel.lmHead == nil,
              zip(tokens, ["apply", "hold"]).allSatisfy({ tokenizer.encode(text: $0.1) == [$0.0] })
        else { throw failure("Intent token identity or tied embeddings differ") }
        let weight = model.languageModel.model.embedTokens.weight
        let direction = weight[tokens[0]].asType(.float32) - weight[tokens[1]].asType(.float32)
        eval(direction)
        Memory.clearCache()

        let forward = [24, 32, 16]
        let reverse = [16, 32, 24]
        let variant = NoopVariant(name: "full-cached-reference",head: nil,headSHA256: nil,mode: .original)
        let warmup = request.cases[0]
        let warmIDs = tokenizer.encode(text: warmup.prompt)
        for layer in forward {
            _ = try autoreleasepool { try observe(warmIDs, model: model, layer: layer, direction: direction, tokens: tokens) }
        }
        _ = try autoreleasepool {
            try generateNoop(warmup, variant: variant, head: nil, model: model, tokenizer: tokenizer,
                             projection: nil, projectionActiveByteDelta: 0)
        }
        for (index, item) in request.cases.enumerated() {
            let ids = tokenizer.encode(text: item.prompt)
            guard (1...1024).contains(ids.count) else { throw failure("Intent input is outside scope") }
            let observations = try (index.isMultiple(of: 2) ? forward : reverse).map { layer in
                try autoreleasepool { try observe(ids, model: model, layer: layer, direction: direction, tokens: tokens) }
            }
            let result = try autoreleasepool {
                try generateNoop(item, variant: variant, head: nil, model: model, tokenizer: tokenizer,
                                 projection: nil, projectionActiveByteDelta: 0)
            }
            let reading = Reading(caseID: item.id, inputTokens: ids.count, observations: observations, generated: result)
            var data = try JSONEncoder().encode(reading)
            data.append(0x0a)
            FileHandle.standardOutput.write(data)
        }
    }
}
