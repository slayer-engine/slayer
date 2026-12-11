import Foundation
import MLX
import MLXLMCommon
import Tokenizers
@main struct IntentOperator {
 static func main()async throws {
  let request=try JSONDecoder().decode(SingleOperatorRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  try validateSingleOperator(request)
  guard request.cacheOutput else { throw failure("Intent operator requires cached original projection") }
  let head=try loadIntentHead(path:request.head,sha256:request.headSHA256)
  Memory.cacheLimit=request.cacheBytes
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("Intent operator requires tied embeddings") }
  let before=Memory.activeMemory
  let projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
  let delta=Memory.activeMemory-before
  model.languageModel.fullHeadProjection=projection;model.languageModel.fullHeadMode = .cached
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  Memory.clearCache()
  for item in request.cases {
   let record=try autoreleasepool { try generateIntent(item,head:head,model:model,tokenizer:tokenizer,projection:projection,projectionActiveByteDelta:delta) }
   var data=try JSONEncoder().encode(record);data.append(0x0a);FileHandle.standardOutput.write(data)
  }
 }
}
