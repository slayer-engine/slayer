import Foundation
import MLX
import MLXLMCommon
import Tokenizers

struct CacheAuditRequest:Decodable {
 let model:String;let adapter:String?;let prompt:String;let continuationTokens:[Int];let caseID:String;let activationOutput:String
}
struct CacheTarget:Codable { let id:Int;let cached:Float;let rePrefill:Float }
struct CacheState:Codable { let layer:Int;let sourceDType:String }
struct CacheAuditResponse:Codable {
 let caseID:String;let tokenCount:Int;let continuationTokens:[Int]
 let capturedCachedForwardDifference:Float;let cachedNextToken:Int;let rePrefillNextToken:Int
 let stepForwardDifferences:[Float];let prefixGreedyMatches:[Bool];let providedPrefixWasGreedy:Bool
 let cachedVsRePrefillMaximumDifference:Float;let targets:[CacheTarget];let states:[CacheState];let activationOutput:String
}
@main struct CacheAudit {
 static func main() async throws {
  let request=try JSONDecoder().decode(CacheAuditRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  guard !request.prompt.isEmpty,!request.caseID.isEmpty,request.continuationTokens.count<=192,request.continuationTokens.allSatisfy({ (0..<248320).contains($0) }),request.activationOutput.hasPrefix("/"),request.activationOutput.hasSuffix(".safetensors") else { throw failure("Invalid cache-audit request") }
  guard !FileManager.default.fileExists(atPath:request.activationOutput) else { throw failure("Activation output already exists") }
  Memory.cacheLimit=512 << 20
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead == nil else { throw failure("Expected tied native head") }
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  let baseIDs=tokenizer.encode(text:request.prompt);let ids=baseIDs+request.continuationTokens
  guard !baseIDs.isEmpty,ids.count<=1024 else { throw failure("Invalid prompt-plus-prefix token count") }
  let captureCache=model.newCache(parameters:nil);let ordinaryCache=model.newCache(parameters:nil)
  let initial=MLXArray(baseIDs).reshaped(1,baseIDs.count)
  func captureLogits(_ states:[MLXArray])->MLXArray {
   model.languageModel.model.embedTokens.asLinear(model.languageModel.model.norm(states[31]))
  }
  func compareStep(captured:MLXArray,ordinary:MLXArray)throws->(Int,Float) {
   // Match production's argmax synchronization after every prefill/decode call.
   let next=Int(argMax(ordinary[0,ordinary.dim(1)-1,0...]).item(Int32.self))
   let captureNext=Int(argMax(captured[0,captured.dim(1)-1,0...]).item(Int32.self))
   let difference=max(abs(ordinary.asType(.float32)-captured.asType(.float32))).item(Float.self)
   guard difference==0 && next==captureNext else { throw failure("Captured cached forward differs from matched synchronized ordinary forward") }
   return (next,difference)
  }
  var states=model.languageModel.model.capture(initial,cache:captureCache.map { Optional($0) })
  var ordinary=model(initial,cache:ordinaryCache)
  var (ordinaryNext,stepDifference)=try compareStep(captured:captureLogits(states),ordinary:ordinary)
  var stepDifferences=[stepDifference];var prefixGreedyMatches:[Bool]=[]
  for token in request.continuationTokens {
   prefixGreedyMatches.append(ordinaryNext==token)
   let input=MLXArray([token]).reshaped(1,1)
   states=model.languageModel.model.capture(input,cache:captureCache.map { Optional($0) })
   ordinary=model(input,cache:ordinaryCache)
   (ordinaryNext,stepDifference)=try compareStep(captured:captureLogits(states),ordinary:ordinary)
   stepDifferences.append(stepDifference)
  }
  let difference=stepDifferences.max()!
  let cached=ordinary[0,ordinary.dim(1)-1,0...]
  let rePrefill=model(MLXArray(ids).reshaped(1,ids.count),cache:model.newCache(parameters:nil))
  let prefill=rePrefill[0,ids.count-1,0...]
  let maximum=max(abs(cached.asType(.float32)-prefill.asType(.float32))).item(Float.self)
  var vectors:[String:MLXArray]=[:];var info:[CacheState]=[]
  for layer in 0..<32 {
   let value=states[layer][0,states[layer].dim(1)-1,0...]
   guard value.shape==[2560],all(isFinite(value)).item(Bool.self) else { throw failure("Invalid raw cached state") }
   vectors["activation.\(layer)"]=value.asType(.float32);info.append(CacheState(layer:layer,sourceDType:String(describing:value.dtype)))
  }
  let output=URL(fileURLWithPath:request.activationOutput)
  let temporary=output.deletingLastPathComponent().appendingPathComponent(".capture-\(UUID().uuidString).safetensors")
  defer { try? FileManager.default.removeItem(at:temporary) }
  try MLX.save(arrays:vectors,metadata:["case_id":request.caseID,"semantics":"last-position raw block output from matched cached capture, before final norm","forward_difference":String(difference),"adapter":request.adapter ?? "none"],url:temporary)
  try FileManager.default.linkItem(at:temporary,to:output)
  let targets=[92,1288,4754,6061,248046].map { n in CacheTarget(id:n,cached:cached[n].item(Float.self),rePrefill:prefill[n].item(Float.self)) }
  let response=CacheAuditResponse(caseID:request.caseID,tokenCount:ids.count,continuationTokens:request.continuationTokens,capturedCachedForwardDifference:difference,cachedNextToken:ordinaryNext,rePrefillNextToken:Int(argMax(prefill).item(Int32.self)),stepForwardDifferences:stepDifferences,prefixGreedyMatches:prefixGreedyMatches,providedPrefixWasGreedy:prefixGreedyMatches.allSatisfy({ $0 }),cachedVsRePrefillMaximumDifference:maximum,targets:targets,states:info,activationOutput:request.activationOutput)
  FileHandle.standardOutput.write(try JSONEncoder().encode(response))
 }
}
