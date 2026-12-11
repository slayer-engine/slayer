import Foundation
import MLX
import MLXLMCommon
import Tokenizers

struct BatchRequest: Decodable {
    let model: String
    let adapter: String
    let head: String
    let headSHA256: String
    let cacheBytes: Int
    let cases: [NoopCase]
    let capacities: [Int]
    let warmup: [NoopCase]?
}
struct BatchEvent: Encodable {
    let event: String
    let arm: Int
    let capacity: Int
    let record: NoopRecord?
    let elapsedMilliseconds: Double?
    let groups: Int?
    let peakMemoryBytes: Int?
}
func batchEmit(_ event: BatchEvent) throws {
    var data = try JSONEncoder().encode(event)
    data.append(0x0a)
    FileHandle.standardOutput.write(data)
}

func generateBatch(_ items: [NoopCase], head: LoadedNoopHead, model: ProbeQwen35Model,
                   tokenizer: any Tokenizers.Tokenizer, projection: FullHeadProjection,
                   projectionDelta: Int) throws -> [NoopRecord] {
    let ids = items.map {tokenizer.encode(text: $0.prompt)}
    guard let length = ids.first?.count, !ids.isEmpty, ids.allSatisfy({$0.count == length}),
          (1...1024).contains(length), let eos = tokenizer.eosTokenId else {
        throw failure("Batch requires equal bounded token lengths")
    }
    let count = items.count
    let started = DispatchTime.now().uptimeNanoseconds
    let cache = model.newCache(parameters: nil)
    let hidden = model.languageModel.model(MLXArray(ids.flatMap {$0}).reshaped(count,length),
                                          cache: cache.map {Optional($0)})
    var hashes: [String] = []
    var scores: [Float] = []
    var routed: [Bool] = []
    for row in 0..<count {
        let feature = try noopFeature(hidden[row...row,0...,0...])
        let values = feature.asArray(Float.self)
        hashes.append(values.withUnsafeBytes {noopHash(Data($0))})
        let score = try linearNoopScore(feature: feature, weight: head.weight, bias: head.bias)
        scores.append(score)
        routed.append(try routeToNoop(score: score, threshold: head.threshold))
    }
    var generated = Array(repeating: [Int](), count: count)
    var finished = routed
    var completed = routed
    var next = Array(repeating: eos, count: count)
    if finished.contains(false) {
        let logits = try projection.apply(hidden[0...,(length-1)..<length,0...],mode: .cached)
        next = argMax(logits[0...,0,0...],axis: -1).asArray(Int32.self).map {Int($0)}
    }
    let prefill = Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
    let decodeStarted = DispatchTime.now().uptimeNanoseconds
    for _ in 0..<(items.map {$0.maxTokens}.max() ?? 0) {
        for row in 0..<count where !finished[row] {
            if next[row] == eos { completed[row] = true; finished[row] = true }
            else {
                generated[row].append(next[row])
                if generated[row].count == items[row].maxTokens { finished[row] = true }
            }
        }
        if !finished.contains(false) { break }
        let input = (0..<count).map {finished[$0] ? eos : next[$0]}
        let logits = model(MLXArray(input).reshaped(count,1),cache: cache)
        next = argMax(logits[0...,0,0...],axis: -1).asArray(Int32.self).map {Int($0)}
    }
    let decode = Double(DispatchTime.now().uptimeNanoseconds-decodeStarted)/1_000_000
    return items.indices.map { row in
        let output = routed[row] ? tokenizer.encode(text:"{}") : generated[row]
        return NoopRecord(variant:"operator",caseID:items[row].id,inputTokens:length,tokens:output,
            modelGeneratedTokens:generated[row],text:tokenizer.decode(tokens:output),completed:completed[row],
            completionKind:routed[row] ? "task-head-noop" : (completed[row] ? "model-eos" : "max-tokens"),
            routedToNoop:routed[row],score:scores[row],threshold:head.threshold,headSHA256:head.sha256,
            featureSHA256:hashes[row],prefillMilliseconds:prefill,decodeMilliseconds:decode,
            activeMemoryBytes:Memory.activeMemory,cacheMemoryBytes:Memory.cacheMemory,peakMemoryBytes:Memory.peakMemory,
            projectionMode:.cached,projectionSetupMilliseconds:projection.setupMilliseconds,
            projectionActiveByteDelta:projectionDelta)
    }
}

@main struct BatchedOperator {
    static func main() async throws {
        let request = try JSONDecoder().decode(BatchRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
        let canonical = SingleOperatorRequest(model:request.model,adapter:request.adapter,head:request.head,
            headSHA256:request.headSHA256,cases:request.cases,cacheBytes:request.cacheBytes,cacheOutput:true)
        try validateSingleOperator(canonical)
        guard request.cases.count <= 96, (1...12).contains(request.capacities.count),
              request.capacities.allSatisfy({[1,2,4,8].contains($0)}) else { throw failure("Invalid bounded batch schedule") }
        if let warmup = request.warmup {
            guard (1...8).contains(warmup.count) else {throw failure("Invalid warmup count")}
            try validateSingleOperator(SingleOperatorRequest(model:request.model,adapter:request.adapter,
                head:request.head,headSHA256:request.headSHA256,cases:warmup,
                cacheBytes:request.cacheBytes,cacheOutput:true))
        }
        let deadline = try startStreamDeadline(seconds:300)
        defer {deadline.cancel()}
        Memory.cacheLimit = request.cacheBytes
        let variant = NoopVariant(name:"operator",head:request.head,headSHA256:request.headSHA256,mode:.cached)
        guard let head = try loadNoopHead(variant) else {throw failure("Batch head required")}
        let model = try loadProbeModel(model:request.model,adapter:request.adapter)
        guard model.languageModel.lmHead == nil else {throw failure("Batch requires tied embeddings")}
        let before = Memory.activeMemory
        let projection = try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
        let delta = Memory.activeMemory-before
        model.languageModel.fullHeadProjection = projection
        model.languageModel.fullHeadMode = .cached
        let tokenizer = try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
        let lengths = request.cases.map {tokenizer.encode(text:$0.prompt).count}
        for (arm,capacity) in request.capacities.enumerated() {
            let groups = try batchGroups(lengths:lengths,capacity:capacity)
            if let warmup = request.warmup {
                let warmLengths = warmup.map {tokenizer.encode(text:$0.prompt).count}
                let warmGroups = try batchGroups(lengths:warmLengths,capacity:capacity)
                for indices in warmGroups {
                    let items = indices.map {warmup[$0]}
                    let records = try autoreleasepool { () throws -> [NoopRecord] in
                        if capacity == 1 {
                            return [try generateNoop(items[0],variant:variant,head:head,model:model,
                                tokenizer:tokenizer,projection:projection,projectionActiveByteDelta:delta)]
                        }
                        return try generateBatch(items,head:head,model:model,tokenizer:tokenizer,
                                                 projection:projection,projectionDelta:delta)
                    }
                    for record in records {
                        try batchEmit(BatchEvent(event:"warmup-record",arm:arm,capacity:capacity,record:record,
                            elapsedMilliseconds:nil,groups:nil,peakMemoryBytes:nil))
                    }
                }
                try batchEmit(BatchEvent(event:"warmup-finished",arm:arm,capacity:capacity,record:nil,
                    elapsedMilliseconds:nil,groups:warmGroups.count,peakMemoryBytes:nil))
            }
            Memory.clearCache()
            let started = DispatchTime.now().uptimeNanoseconds
            for indices in groups {
                let items = indices.map {request.cases[$0]}
                let records = try autoreleasepool { () throws -> [NoopRecord] in
                    if capacity == 1 {
                        return [try generateNoop(items[0],variant:variant,head:head,model:model,tokenizer:tokenizer,
                            projection:projection,projectionActiveByteDelta:delta)]
                    }
                    return try generateBatch(items,head:head,model:model,tokenizer:tokenizer,
                                             projection:projection,projectionDelta:delta)
                }
                for record in records {
                    try batchEmit(BatchEvent(event:"record",arm:arm,capacity:capacity,record:record,
                                            elapsedMilliseconds:nil,groups:nil,peakMemoryBytes:nil))
                }
            }
            let elapsed = Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
            try batchEmit(BatchEvent(event:"arm-finished",arm:arm,capacity:capacity,record:nil,
                elapsedMilliseconds:elapsed,groups:groups.count,peakMemoryBytes:Memory.peakMemory))
        }
    }
}
