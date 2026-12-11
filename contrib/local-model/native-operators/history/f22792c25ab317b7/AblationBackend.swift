import Foundation
import CryptoKit
import MLX
import MLXLMCommon
import Tokenizers

struct AblationVariant: Decodable { let name: String; let skipMLP: [Int]; let neurons: [NeuronAblation]?; let projectionMode:ProjectionMode }
struct AblationCase: Decodable { let id: String; let prompt: String; let maxTokens: Int }
struct AblationRequest: Decodable {
 let model: String
 let adapter: String
 let variants: [AblationVariant]
 let cases: [AblationCase]
 let cacheBytes: Int?
 let allowedTokenIDs:[Int]
 let allowedTokenSHA256:String
}
struct AblationRecord: Encodable {
 let variant: String
 let caseID: String
 let inputTokens: Int
 let tokens: [Int]
 let text: String
 let terminated: Bool
 let prefillMilliseconds: Double
 let decodeMilliseconds: Double
 let activeMemoryBytes: Int
 let cacheMemoryBytes: Int
 let peakMemoryBytes: Int
 let skipMLP: [Int]
 let neurons: [NeuronAblation]
 let neuronAudit: [NeuronAudit]
 let projectionMode:ProjectionMode
 let allowedTokenSHA256:String
 let allowedTokenCount:Int
 let hiddenDType:String
}

func milliseconds(since start: UInt64) -> Double {
 Double(DispatchTime.now().uptimeNanoseconds - start) / 1_000_000
}

func validate(_ request: AblationRequest) throws {
 if let bytes = request.cacheBytes { guard (0...(2 << 30)).contains(bytes) else { throw failure("Invalid cache budget") } }
 guard (1...40).contains(request.variants.count), (1...256).contains(request.cases.count),
 request.variants[0].name == "control", request.variants[0].projectionMode == .original, request.variants[0].skipMLP.isEmpty, (request.variants[0].neurons ?? []).isEmpty,
 Set(request.variants.map(\.name)).count == request.variants.count,
 Set(request.cases.map(\.id)).count == request.cases.count else { throw failure("Invalid ablation manifest") }
 let tokenData=try JSONEncoder().encode(request.allowedTokenIDs)
 let hash=SHA256.hash(data:tokenData).map { String(format:"%02x",$0) }.joined()
 guard hash==request.allowedTokenSHA256, request.allowedTokenIDs.contains(248046),
 request.allowedTokenIDs==request.allowedTokenIDs.sorted(), Set(request.allowedTokenIDs).count==request.allowedTokenIDs.count,
 request.allowedTokenIDs.allSatisfy({ (0..<248320).contains($0) }), !request.allowedTokenIDs.isEmpty else { throw failure("Invalid allowed output vocabulary") }
 for variant in request.variants {

  guard !variant.name.isEmpty, Set(variant.skipMLP).count == variant.skipMLP.count,
  variant.skipMLP.allSatisfy({ (0..<32).contains($0) }) else { throw failure("Invalid bypass variant") }
  let units = variant.neurons ?? []
  guard units.count <= 128, Set(units).count == units.count, units.allSatisfy({ (0..<32).contains($0.layer) && (0..<9216).contains($0.index) && !variant.skipMLP.contains($0.layer) }) else { throw failure("Invalid neuron variant") }
 }
 for item in request.cases {
  guard !item.id.isEmpty, !item.prompt.isEmpty, (1...192).contains(item.maxTokens) else { throw failure("Invalid ablation case") }
 }
}

func generateAblation(_ item: AblationCase, variant: AblationVariant, model: ProbeQwen35Model, tokenizer: any Tokenizers.Tokenizer) throws -> AblationRecord {
 let ids = tokenizer.encode(text: item.prompt)
 guard (1...1024).contains(ids.count), let eos = tokenizer.eosTokenId else { throw failure("Unsupported prompt or missing EOS") }
 let cache = model.newCache(parameters: nil)
 let started = DispatchTime.now().uptimeNanoseconds
 var logits = model(MLXArray(ids).reshaped(1,ids.count), cache: cache)
 var next = Int(argMax(logits[0,logits.dim(1)-1,0...]).item(Int32.self))
 let prefill = milliseconds(since: started)
 let decodeStarted = DispatchTime.now().uptimeNanoseconds
 var generated: [Int] = []
 var terminated = false
 for _ in 0..<item.maxTokens {
  if next == eos { terminated = true; break }
  generated.append(next)
  if generated.count < item.maxTokens {
   logits = model(MLXArray([next]).reshaped(1,1), cache: cache)
   next = Int(argMax(logits[0,0,0...]).item(Int32.self))
  }
 }
 return AblationRecord(variant: variant.name, caseID: item.id, inputTokens: ids.count, tokens: generated,
 text: tokenizer.decode(tokens: generated), terminated: terminated,
 prefillMilliseconds: prefill, decodeMilliseconds: milliseconds(since: decodeStarted),
 activeMemoryBytes: Memory.activeMemory, cacheMemoryBytes: Memory.cacheMemory, peakMemoryBytes: Memory.peakMemory,
 skipMLP: variant.skipMLP, neurons: variant.neurons ?? [], neuronAudit: model.languageModel.model.neuronAudits(), projectionMode:variant.projectionMode, allowedTokenSHA256:model.languageModel.outputVocabularyHash, allowedTokenCount:model.languageModel.outputProjection!.tokenIDs.count, hiddenDType:model.languageModel.outputHiddenDType)
}

@main struct NativeAblationBackend {
 static func main() async throws {
  let request = try JSONDecoder().decode(AblationRequest.self, from: FileHandle.standardInput.readDataToEndOfFile())
  try validate(request)
  // A process-local experimental allocation budget, independent of learned weights.
  let defaultCacheBytes = 512 << 20
  Memory.cacheLimit = request.cacheBytes ?? defaultCacheBytes
  let model = try loadProbeModel(model: request.model, adapter: request.adapter)
  guard model.languageModel.lmHead == nil else { throw failure("Projection experiment requires tied embeddings") }
  model.languageModel.outputProjection=try StructuredOutputProjection(weight:model.languageModel.model.embedTokens.weight,tokenIDs:request.allowedTokenIDs)
  model.languageModel.outputVocabularyHash=request.allowedTokenSHA256
  Memory.clearCache()

  let tokenizer = try await AutoTokenizer.from(modelFolder: URL(fileURLWithPath: request.model))
  for variant in request.variants {
   model.languageModel.outputProjectionMode=variant.projectionMode
   try model.languageModel.model.setMLPBypasses(Set(variant.skipMLP))
   try model.languageModel.model.setNeuronBypasses(variant.neurons ?? [])
   for item in request.cases {
    let record = try autoreleasepool { try generateAblation(item, variant: variant, model: model, tokenizer: tokenizer) }
    var data = try JSONEncoder().encode(record)
    data.append(0x0a)
    FileHandle.standardOutput.write(data)
   }
  }
  try model.languageModel.model.setMLPBypasses([])
 }
}
