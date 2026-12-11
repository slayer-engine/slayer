import Foundation
import MLX
import MLXLMCommon
import Tokenizers

struct FullHeadVariant:Decodable { let name:String;let mode:FullHeadMode }
struct FullHeadCase:Decodable { let id:String;let prompt:String;let maxTokens:Int }
struct FullHeadRequest:Decodable { let model:String;let adapter:String;let variants:[FullHeadVariant];let cases:[FullHeadCase];let cacheBytes:Int }
struct FullHeadRecord:Encodable {
 let variant:String;let caseID:String;let mode:FullHeadMode;let tokens:[Int];let text:String;let terminated:Bool;let inputTokens:Int
 let prefillMilliseconds:Double;let decodeMilliseconds:Double;let projectionSetupMilliseconds:Double;let projectionActiveByteDelta:Int
 let projectionAdditionalPersistentBytes:Int;let activeMemoryBytes:Int;let cacheMemoryBytes:Int;let peakMemoryBytes:Int;let hiddenDType:String
}
@main struct FullHeadBackend {
 static func main()async throws {
  let req=try JSONDecoder().decode(FullHeadRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  guard req.model.hasPrefix("/"),req.adapter.hasPrefix("/"),(1...512).contains(req.variants.count),(1...256).contains(req.cases.count),
   req.variants.first?.name=="control",req.variants.first?.mode == .original,Set(req.variants.map(\.name)).count==req.variants.count,
   Set(req.cases.map(\.id)).count==req.cases.count,(0...(2<<30)).contains(req.cacheBytes),
   req.variants.allSatisfy({ !$0.name.isEmpty }),req.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && (1...192).contains($0.maxTokens) }) else { throw failure("Invalid full-head request") }
  Memory.cacheLimit=req.cacheBytes
  let model=try loadProbeModel(model:req.model,adapter:req.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("Full-head experiment requires tied embeddings") }
  let before=Memory.activeMemory
  let projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
  let delta=Memory.activeMemory-before
  model.languageModel.fullHeadProjection=projection
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:req.model))
  Memory.clearCache()
  for variant in req.variants {
   model.languageModel.fullHeadMode=variant.mode
   for item in req.cases {
    let record=try autoreleasepool { ()throws->FullHeadRecord in
     let ids=tokenizer.encode(text:item.prompt)
     guard (1...1024).contains(ids.count),let eos=tokenizer.eosTokenId else { throw failure("Unsupported full-head prompt") }
     let cache=model.newCache(parameters:nil);let start=DispatchTime.now().uptimeNanoseconds
     var logits=model(MLXArray(ids).reshaped(1,ids.count),cache:cache)
     var next=Int(argMax(logits[0,logits.dim(1)-1,0...]).item(Int32.self))
     let prefill=Double(DispatchTime.now().uptimeNanoseconds-start)/1_000_000
     let decoding=DispatchTime.now().uptimeNanoseconds
     var generated:[Int]=[];var terminated=false
     for _ in 0..<item.maxTokens {
      if next==eos { terminated=true;break }
      generated.append(next)
      if generated.count<item.maxTokens {
       logits=model(MLXArray([next]).reshaped(1,1),cache:cache)
       next=Int(argMax(logits[0,0,0...]).item(Int32.self))
      }
     }
     let decode=Double(DispatchTime.now().uptimeNanoseconds-decoding)/1_000_000
     return FullHeadRecord(variant:variant.name,caseID:item.id,mode:variant.mode,tokens:generated,text:tokenizer.decode(tokens:generated),terminated:terminated,inputTokens:ids.count,
      prefillMilliseconds:prefill,decodeMilliseconds:decode,projectionSetupMilliseconds:projection.setupMilliseconds,projectionActiveByteDelta:delta,
      projectionAdditionalPersistentBytes:projection.additionalPersistentBytes,activeMemoryBytes:Memory.activeMemory,cacheMemoryBytes:Memory.cacheMemory,peakMemoryBytes:Memory.peakMemory,
      hiddenDType:model.languageModel.outputHiddenDType)
    }
    var data=try JSONEncoder().encode(record);data.append(0x0a);FileHandle.standardOutput.write(data)
   }
  }
 }
}
