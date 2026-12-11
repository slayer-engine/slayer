import Foundation
import MLX
import MLXLMCommon
import Tokenizers

@main struct SingleOperator {
 static func main()async throws {
  let request=try JSONDecoder().decode(SingleOperatorRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  try validateSingleOperator(request)
  let mode:FullHeadMode=request.cacheOutput ? .cached : .original
  let variant=NoopVariant(name:"operator",head:request.head,headSHA256:request.headSHA256,mode:mode)
  guard let head=try loadNoopHead(variant) else { throw failure("Single operator requires a trained task head") }
  Memory.cacheLimit=request.cacheBytes
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("Single operator requires tied original embeddings") }
  var projection:FullHeadProjection?=nil
  var projectionActiveByteDelta=0
  if request.cacheOutput {
   let before=Memory.activeMemory
   projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
   projectionActiveByteDelta=Memory.activeMemory-before
  }
  model.languageModel.fullHeadProjection=projection
  model.languageModel.fullHeadMode=mode
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  Memory.clearCache()
  for item in request.cases {
   let record=try autoreleasepool {
    try generateNoop(item,variant:variant,head:head,model:model,tokenizer:tokenizer,projection:projection,projectionActiveByteDelta:projectionActiveByteDelta)
   }
   var data=try JSONEncoder().encode(record);data.append(0x0a);FileHandle.standardOutput.write(data)
  }
 }
}
