import Foundation
import MLX
import MLXLMCommon
import Tokenizers

struct PrefixVariant:Decodable { let name:String;let mode:PrefixMode }
struct PrefixRequest:Decodable {
 let model:String;let adapter:String;let finalHead:String;let finalHeadSHA256:String
 let earlyHead:String;let earlyHeadSHA256:String;let decisionLayer:Int
 let variants:[PrefixVariant];let cases:[NoopCase];let cacheBytes:Int
 let expectedEarlyFeatures:[String:String];let expectedFinalFeatures:[String:String]
}
struct PrefixRecord:Encodable {
 let variant:String;let mode:PrefixMode;let caseID:String;let inputTokens:Int
 let tokens:[Int];let modelGeneratedTokens:[Int];let text:String;let completed:Bool;let completionKind:String
 let routedToNoop:Bool;let headStage:String;let decisionLayer:Int;let prefillLayerInvocations:Int
 let earlyObservation:PrefixObservation?;let earlyHeadSHA256:String;let finalHeadSHA256:String
 let finalFeatureSHA256:String?;let finalScore:Float?;let finalThreshold:Float?
 let prefillMilliseconds:Double;let decodeMilliseconds:Double
 let activeMemoryBytes:Int;let cacheMemoryBytes:Int;let peakMemoryBytes:Int
}
func loadPrefixHead(_ request:PrefixRequest)throws->LoadedNoopHead {
 let url=URL(fileURLWithPath:request.earlyHead);let hash=noopHash(try Data(contentsOf:url))
 guard hash==request.earlyHeadSHA256 else { throw failure("Prefix head hash mismatch") }
 let (arrays,metadata)=try MLX.loadArraysAndMetadata(url:url)
 guard metadata["architecture"]=="slayer_early_noop_linear_head_v1",
  metadata["feature"]=="layer-\(request.decisionLayer)-direct_native_finalNorm_unitL2",
  Set(arrays.keys)==Set(["slayer_router.weight","slayer_router.bias","slayer_router.threshold"]),
  let weight=arrays["slayer_router.weight"],let bias=arrays["slayer_router.bias"],let threshold=arrays["slayer_router.threshold"],
  weight.dtype == .float32,bias.dtype == .float32,threshold.dtype == .float32,
  weight.shape==[2560],bias.shape==[1],threshold.shape==[1],
  all(isFinite(weight)).item(Bool.self),all(isFinite(bias)).item(Bool.self),all(isFinite(threshold)).item(Bool.self)
 else { throw failure("Invalid direct prefix head") }
 return LoadedNoopHead(weight:weight,bias:bias,threshold:threshold.item(Float.self),sha256:hash)
}
func validatePrefixRequest(_ request:PrefixRequest)throws {
 guard request.model.hasPrefix("/"),request.adapter.hasPrefix("/"),request.finalHead.hasPrefix("/"),request.earlyHead.hasPrefix("/"),
  [7,15,23].contains(request.decisionLayer),(1...256).contains(request.cases.count),(1...256).contains(request.variants.count),
  request.variants.first?.mode == .full,Set(request.variants.map(\.name)).count==request.variants.count,
  request.variants.allSatisfy({ !$0.name.isEmpty }),Set(request.cases.map(\.id)).count==request.cases.count,
  request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && (1...96).contains($0.maxTokens) }),
  (0...(2<<30)).contains(request.cacheBytes),
  [request.finalHeadSHA256,request.earlyHeadSHA256].allSatisfy({ $0.count==64 && $0.allSatisfy({ $0.isHexDigit }) })
 else { throw failure("Invalid native prefix request") }
 let ids=Set(request.cases.map(\.id))
 guard [request.expectedEarlyFeatures,request.expectedFinalFeatures].allSatisfy({ map in
  Set(map.keys).isSubset(of:ids) && map.values.allSatisfy({ $0.count==64 && $0.allSatisfy({ $0.isHexDigit }) })
 }) else { throw failure("Invalid prefix feature calibrations") }
}
func prefixVectorHash(_ feature:MLXArray)->String {
 feature.asArray(Float.self).withUnsafeBytes { noopHash(Data($0)) }
}
func generatePrefix(_ item:NoopCase,variant:PrefixVariant,request:PrefixRequest,
 model:ProbeQwen35Model,tokenizer:any Tokenizers.Tokenizer,early:LoadedNoopHead,final:LoadedNoopHead,
 projection:FullHeadProjection)throws->PrefixRecord {
 let ids=tokenizer.encode(text:item.prompt)
 guard (1...1024).contains(ids.count),let eos=tokenizer.eosTokenId else { throw failure("Native prefix input outside bounded scope") }
 let started=DispatchTime.now().uptimeNanoseconds;let cache=model.newCache(parameters:nil)
 let prefilled=try model.languageModel.model.prefillPrefix(
  MLXArray(ids).reshaped(1,ids.count),cache:cache.map { Optional($0) },decisionLayer:request.decisionLayer,mode:variant.mode) { feature in
   let hash=prefixVectorHash(feature)
   if let expected=request.expectedEarlyFeatures[item.id] { guard hash==expected else { throw failure("Prefix feature calibration differs: \(item.id)") } }
   let score=try linearNoopScore(feature:feature,weight:early.weight,bias:early.bias)
   return PrefixObservation(featureSHA256:hash,score:score,threshold:early.threshold,wouldRouteToNoop:try routeToNoop(score:score,threshold:early.threshold))
  }
 var routed=prefilled.stopped;var stage=routed ? "early" : "decoder"
 var finalHash:String?=nil;var finalScore:Float?=nil;var finalThreshold:Float?=nil
 var generated:[Int]=[];var tokens:[Int]=[];var completed=false;var completion="max-tokens";var decode=Double(0)
 var prefill=Double(0)
 if let hidden=prefilled.hidden {
  guard !prefilled.stopped,prefilled.layerInvocations==32 else { throw failure("Invalid completed prefix schedule") }
  let feature=try noopFeature(hidden);let hash=prefixVectorHash(feature);finalHash=hash
  if let expected=request.expectedFinalFeatures[item.id] { guard hash==expected else { throw failure("Full prefix feature calibration differs: \(item.id)") } }
  let score=try linearNoopScore(feature:feature,weight:final.weight,bias:final.bias)
  finalScore=score;finalThreshold=final.threshold
  routed=try routeToNoop(score:score,threshold:final.threshold)
  if routed { stage="final" }
  else {
   let input=try operatorProjectionInput(hidden,routedToNoop:false,mode:.cached)!
   let logits=try projection.apply(input,mode:.cached)
   var next=Int(argMax(logits[0,0,0...]).item(Int32.self))
   prefill=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
   let decoding=DispatchTime.now().uptimeNanoseconds
   for _ in 0..<item.maxTokens {
    if next==eos { completed=true;completion="model-eos";break }
    generated.append(next)
    if generated.count<item.maxTokens {
     let following=model(MLXArray([next]).reshaped(1,1),cache:cache)
     next=Int(argMax(following[0,0,0...]).item(Int32.self))
    }
   }
   decode=Double(DispatchTime.now().uptimeNanoseconds-decoding)/1_000_000
   tokens=generated
  }
 } else {
  guard variant.mode == .active,prefilled.stopped,prefilled.layerInvocations==request.decisionLayer+1,
   prefilled.observation?.wouldRouteToNoop==true else { throw failure("False native early-stop claim") }
 }
 if routed {
  tokens=tokenizer.encode(text:"{}");completed=true;completion="task-head-noop"
  prefill=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
 }
 return PrefixRecord(variant:variant.name,mode:variant.mode,caseID:item.id,inputTokens:ids.count,
  tokens:tokens,modelGeneratedTokens:generated,text:tokenizer.decode(tokens:tokens),completed:completed,completionKind:completion,
  routedToNoop:routed,headStage:stage,decisionLayer:request.decisionLayer,prefillLayerInvocations:prefilled.layerInvocations,
  earlyObservation:prefilled.observation,earlyHeadSHA256:early.sha256,finalHeadSHA256:final.sha256,
  finalFeatureSHA256:finalHash,finalScore:finalScore,finalThreshold:finalThreshold,
  prefillMilliseconds:prefill,decodeMilliseconds:decode,activeMemoryBytes:Memory.activeMemory,cacheMemoryBytes:Memory.cacheMemory,peakMemoryBytes:Memory.peakMemory)
}
@main struct PrefixGenerate {
 static func main()async throws {
  let request=try JSONDecoder().decode(PrefixRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  try validatePrefixRequest(request)
  let early=try loadPrefixHead(request)
  guard let final=try loadNoopHead(NoopVariant(name:"final",head:request.finalHead,headSHA256:request.finalHeadSHA256,mode:.cached)) else { throw failure("Prefix run requires final task head") }
  Memory.cacheLimit=request.cacheBytes
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("Prefix run requires tied output weights") }
  let projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
  model.languageModel.fullHeadProjection=projection;model.languageModel.fullHeadMode = .cached
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model));Memory.clearCache()
  for variant in request.variants {
   for item in request.cases {
    let record=try autoreleasepool { try generatePrefix(item,variant:variant,request:request,model:model,tokenizer:tokenizer,early:early,final:final,projection:projection) }
    var data=try JSONEncoder().encode(record);data.append(0x0a);FileHandle.standardOutput.write(data)
   }
  }
 }
}
