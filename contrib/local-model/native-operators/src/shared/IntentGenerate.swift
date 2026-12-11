import Foundation
import MLX
import MLXLMCommon
import Tokenizers
struct IntentRecord:Encodable {
 let variant:String;let caseID:String;let inputTokens:Int;let tokens:[Int];let modelGeneratedTokens:[Int];let text:String
 let completed:Bool;let completionKind:String;let routedToNoop:Bool;let intentScores:[Float];let intentClass:String;let intentGap:Float;let intentConfident:Bool;let headSHA256:String
 let featureSHA256:String;let prefillMilliseconds:Double;let decodeMilliseconds:Double
 let activeMemoryBytes:Int;let cacheMemoryBytes:Int;let peakMemoryBytes:Int
 let projectionMode:FullHeadMode;let projectionSetupMilliseconds:Double;let projectionActiveByteDelta:Int
}
func generateIntent(_ item:NoopCase,head:LoadedIntentHead,model:ProbeQwen35Model,tokenizer:any Tokenizers.Tokenizer,projection:FullHeadProjection,projectionActiveByteDelta:Int)throws->IntentRecord {
 let ids=tokenizer.encode(text:item.prompt)
 guard (1...1024).contains(ids.count),let eos=tokenizer.eosTokenId else { throw failure("No-op input outside bounded token scope") }
 let started=DispatchTime.now().uptimeNanoseconds;let cache=model.newCache(parameters:nil)
 let hidden=model.languageModel.model(MLXArray(ids).reshaped(1,ids.count),cache:cache.map { Optional($0) })
 let feature=try noopFeature(hidden)
 let rawFeature=feature.asArray(Float.self);let featureHash=rawFeature.withUnsafeBytes { noopHash(Data($0)) }
 let scores=try intentScores(feature:feature,head:head);let choice=try chooseIntent(scores)
 let routed=choice.confident && choice.label=="none"
 var generated:[Int]=[];var outputTokens:[Int]=[];var completed=false;var completionKind="max-tokens"
 var prefill=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
 var decode:Double=0
 let projectionInput=try operatorProjectionInput(hidden,routedToNoop:routed,mode:model.languageModel.fullHeadMode)
 if projectionInput==nil {
  outputTokens=tokenizer.encode(text:"{}");completed=true;completionKind="intent-head-noop"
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
 return IntentRecord(variant:"intent",caseID:item.id,inputTokens:ids.count,tokens:outputTokens,modelGeneratedTokens:generated,
 text:tokenizer.decode(tokens:outputTokens),completed:completed,completionKind:completionKind,routedToNoop:routed,
 intentScores:scores,intentClass:choice.label,intentGap:choice.gap,intentConfident:choice.confident,headSHA256:head.sha256,featureSHA256:featureHash,
 prefillMilliseconds:prefill,decodeMilliseconds:decode,activeMemoryBytes:Memory.activeMemory,cacheMemoryBytes:Memory.cacheMemory,peakMemoryBytes:Memory.peakMemory,projectionMode:model.languageModel.fullHeadMode,projectionSetupMilliseconds:projection.setupMilliseconds,projectionActiveByteDelta:projectionActiveByteDelta)
}
