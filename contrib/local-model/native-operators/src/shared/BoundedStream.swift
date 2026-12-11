import Foundation
import Darwin
import MLX
import MLXLMCommon
import Tokenizers
struct StreamReady:Encodable { let event:String;let headSHA256:String;let maxCases:Int;let deadlineSeconds:Int;let readyMilliseconds:Double;let projectionSetupMilliseconds:Double }
struct StreamFinished:Encodable { let event:String;let records:Int;let reason:String }
func streamWrite<T:Encodable>(_ value:T)throws {
 var data=try JSONEncoder().encode(value);data.append(0x0a);FileHandle.standardOutput.write(data)
}
@main struct BoundedStream {
 static func main()async {
  do { try await run() } catch { FileHandle.standardError.write(Data("Stream refused: \(error.localizedDescription)\n".utf8));exit(1) }
 }
 static func run()async throws {
  guard let line=readLine() else { throw failure("Missing stream setup") }
  let request=try decodeStreamInit(Data(line.utf8))
  let watchdog=try startStreamDeadline(seconds:Double(request.deadlineSeconds));defer { watchdog.cancel() }
  let started=DispatchTime.now().uptimeNanoseconds
  let variant=NoopVariant(name:"operator",head:request.head,headSHA256:request.headSHA256,mode:.cached)
  guard let head=try loadNoopHead(variant) else { throw failure("Stream requires trained no-op head") }
  Memory.cacheLimit=request.cacheBytes
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("Stream requires tied original embeddings") }
  let before=Memory.activeMemory;let projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight);let delta=Memory.activeMemory-before
  model.languageModel.fullHeadProjection=projection;model.languageModel.fullHeadMode = .cached
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model));Memory.clearCache()
  try streamWrite(StreamReady(event:"ready",headSHA256:head.sha256,maxCases:request.maxCases,deadlineSeconds:request.deadlineSeconds,readyMilliseconds:Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000,projectionSetupMilliseconds:projection.setupMilliseconds))
  var seen=Set<String>();var count=0
  while count<request.maxCases,let line=readLine() {
   let next=try decodeStreamCase(Data(line.utf8),seen:seen,limit:request.maxCases);seen.insert(next.caseID)
   let item=NoopCase(id:next.caseID,prompt:next.prompt,maxTokens:next.maxTokens)
   let record=try autoreleasepool { try generateNoop(item,variant:variant,head:head,model:model,tokenizer:tokenizer,projection:projection,projectionActiveByteDelta:delta) }
   try streamWrite(record);count+=1
  }
  try streamWrite(StreamFinished(event:"finished",records:count,reason:count==request.maxCases ? "case-limit" : "eof"))
 }
}
