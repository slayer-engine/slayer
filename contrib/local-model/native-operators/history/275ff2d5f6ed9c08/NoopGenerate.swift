import Foundation
import CryptoKit
import MLX
import MLXLMCommon
import Tokenizers

struct NoopVariant:Decodable { let name:String;let head:String?;let headSHA256:String?;let mode:FullHeadMode? }
struct NoopCase:Decodable { let id:String;let prompt:String;let maxTokens:Int }
struct NoopRequest:Decodable { let model:String;let adapter:String;let variants:[NoopVariant];let cases:[NoopCase];let cacheBytes:Int }
struct LoadedNoopHead { let weight:MLXArray;let bias:MLXArray;let threshold:Float;let sha256:String }
struct NoopRecord:Encodable {
 let variant:String;let caseID:String;let inputTokens:Int;let tokens:[Int];let modelGeneratedTokens:[Int];let text:String
 let completed:Bool;let completionKind:String;let routedToNoop:Bool;let score:Float?;let threshold:Float?;let headSHA256:String?
 let featureSHA256:String;let prefillMilliseconds:Double;let decodeMilliseconds:Double
 let activeMemoryBytes:Int;let cacheMemoryBytes:Int;let peakMemoryBytes:Int
 let projectionMode:FullHeadMode;let projectionSetupMilliseconds:Double;let projectionActiveByteDelta:Int
}
func noopHash(_ data:Data)->String { SHA256.hash(data:data).map { String(format:"%02x",$0) }.joined() }
func loadNoopHead(_ variant:NoopVariant)throws->LoadedNoopHead? {
 guard let path=variant.head else { return nil }
 let url=URL(fileURLWithPath:path);let hash=noopHash(try Data(contentsOf:url))
 guard hash==variant.headSHA256 else { throw failure("No-op head hash mismatch") }
 let (arrays,metadata)=try MLX.loadArraysAndMetadata(url:url)
 guard Set(arrays.keys)==Set(["slayer_router.weight","slayer_router.bias","slayer_router.threshold"]),
 metadata["architecture"]=="slayer_noop_linear_head_v1",let weight=arrays["slayer_router.weight"],let bias=arrays["slayer_router.bias"],let threshold=arrays["slayer_router.threshold"],
 weight.dtype == .float32,bias.dtype == .float32,threshold.dtype == .float32,
 weight.shape==[2560],bias.shape==[1],threshold.shape==[1] else { throw failure("Invalid calibrated no-op head") }
 eval(weight,bias,threshold)
 guard all(isFinite(weight)).item(Bool.self),all(isFinite(bias)).item(Bool.self),all(isFinite(threshold)).item(Bool.self) else { throw failure("Nonfinite no-op head") }
 return LoadedNoopHead(weight:weight,bias:bias,threshold:threshold.item(Float.self),sha256:hash)
}
func validateNoop(_ request:NoopRequest)throws {
 guard request.model.hasPrefix("/"),request.adapter.hasPrefix("/"),(0...(2<<30)).contains(request.cacheBytes),
 (1...256).contains(request.variants.count),(1...256).contains(request.cases.count),
 Set(request.variants.map(\.name)).count==request.variants.count,Set(request.cases.map(\.id)).count==request.cases.count,
 request.variants[0].name=="disabled",request.variants[0].head==nil,request.variants[0].headSHA256==nil,(request.variants[0].mode ?? .original) == .original else { throw failure("Invalid no-op generation request") }
 for variant in request.variants {
  guard !variant.name.isEmpty,(variant.mode ?? .original) != .full else { throw failure("Invalid no-op variant") }
  if let head=variant.head {
   guard head.hasPrefix("/"),head.hasSuffix(".safetensors"),let hash=variant.headSHA256,hash.count==64,hash.allSatisfy({ $0.isHexDigit }) else { throw failure("Invalid no-op variant") }
  } else { guard variant.name=="disabled",variant.headSHA256==nil else { throw failure("Invalid no-op variant") } }
 }
 guard request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && (1...192).contains($0.maxTokens) }) else { throw failure("Invalid no-op case") }
}
func generateNoop(_ item:NoopCase,variant:NoopVariant,head:LoadedNoopHead?,model:ProbeQwen35Model,tokenizer:any Tokenizers.Tokenizer,projection:FullHeadProjection,projectionActiveByteDelta:Int)throws->NoopRecord {
 let ids=tokenizer.encode(text:item.prompt)
 guard (1...1024).contains(ids.count),let eos=tokenizer.eosTokenId else { throw failure("No-op input outside bounded token scope") }
 let started=DispatchTime.now().uptimeNanoseconds;let cache=model.newCache(parameters:nil)
 let hidden=model.languageModel.model(MLXArray(ids).reshaped(1,ids.count),cache:cache.map { Optional($0) })
 let feature=try noopFeature(hidden)
 let rawFeature=feature.asArray(Float.self);let featureHash=rawFeature.withUnsafeBytes { noopHash(Data($0)) }
 var score:Float?=nil;var routed=false
 if let head {
  let value=try linearNoopScore(feature:feature,weight:head.weight,bias:head.bias);score=value
  routed=try routeToNoop(score:value,threshold:head.threshold)
 }
 var generated:[Int]=[];var outputTokens:[Int]=[];var completed=false;var completionKind="max-tokens"
 var prefill=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
 var decode:Double=0
 let projectionInput=try operatorProjectionInput(hidden,routedToNoop:routed,mode:model.languageModel.fullHeadMode)
 if projectionInput==nil {
  outputTokens=tokenizer.encode(text:"{}");completed=true;completionKind="task-head-noop"
 } else {
  let logits=try projection.apply(projectionInput!,mode:model.languageModel.fullHeadMode)
  var next=Int(argMax(logits[0,logits.dim(1)-1,0...]).item(Int32.self))
  prefill=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
  let decodeStarted=DispatchTime.now().uptimeNanoseconds
  for _ in 0..<item.maxTokens {
   if next==eos { completed=true;completionKind="model-eos";break }
   generated.append(next)
   if generated.count<item.maxTokens {
    let following=model(MLXArray([next]).reshaped(1,1),cache:cache)
    next=Int(argMax(following[0,0,0...]).item(Int32.self))
   }
  }
  decode=Double(DispatchTime.now().uptimeNanoseconds-decodeStarted)/1_000_000
  outputTokens=generated
 }
 return NoopRecord(variant:variant.name,caseID:item.id,inputTokens:ids.count,tokens:outputTokens,modelGeneratedTokens:generated,
 text:tokenizer.decode(tokens:outputTokens),completed:completed,completionKind:completionKind,routedToNoop:routed,
 score:score,threshold:head?.threshold,headSHA256:head?.sha256,featureSHA256:featureHash,
 prefillMilliseconds:prefill,decodeMilliseconds:decode,activeMemoryBytes:Memory.activeMemory,cacheMemoryBytes:Memory.cacheMemory,peakMemoryBytes:Memory.peakMemory,projectionMode:model.languageModel.fullHeadMode,projectionSetupMilliseconds:projection.setupMilliseconds,projectionActiveByteDelta:projectionActiveByteDelta)
}
@main struct NoopGenerate {
 static func main()async throws {
  let request=try JSONDecoder().decode(NoopRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  try validateNoop(request)
  Memory.cacheLimit=request.cacheBytes
  let heads=try request.variants.map { try loadNoopHead($0) }
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("No-op experiment requires tied original output embeddings") }
  let beforeProjection=Memory.activeMemory
  let projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
  let projectionActiveByteDelta=Memory.activeMemory-beforeProjection
  model.languageModel.fullHeadProjection=projection
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  Memory.clearCache()
  for (index,variant) in request.variants.enumerated() {
   model.languageModel.fullHeadMode=variant.mode ?? .original
   for item in request.cases {
    let record=try autoreleasepool { try generateNoop(item,variant:variant,head:heads[index],model:model,tokenizer:tokenizer,projection:projection,projectionActiveByteDelta:projectionActiveByteDelta) }
    var data=try JSONEncoder().encode(record);data.append(0x0a);FileHandle.standardOutput.write(data)
   }
  }
 }
}
