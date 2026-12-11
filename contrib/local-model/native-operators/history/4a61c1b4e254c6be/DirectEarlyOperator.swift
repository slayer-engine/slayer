import Foundation
import MLX
import MLXLMCommon
import Tokenizers

@main struct DirectEarlyOperator {
 static func main()async throws {
  let input=try JSONDecoder().decode(DirectEarlyRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  try validateDirectEarly(input)
  let variant=PrefixVariant(name:"operator",mode:.active)
  let request=PrefixRequest(model:input.model,adapter:input.adapter,finalHead:input.finalHead,finalHeadSHA256:input.finalHeadSHA256,
   earlyHead:input.earlyHead,earlyHeadSHA256:input.earlyHeadSHA256,decisionLayer:input.decisionLayer,
   variants:[variant],cases:input.cases,cacheBytes:input.cacheBytes,expectedEarlyFeatures:[:],expectedFinalFeatures:[:])
  let early=try loadPrefixHead(request)
  guard let final=try loadNoopHead(NoopVariant(name:"final",head:input.finalHead,headSHA256:input.finalHeadSHA256,mode:.cached)) else { throw failure("Direct early operator requires final task head") }
  Memory.cacheLimit=input.cacheBytes
  let model=try loadProbeModel(model:input.model,adapter:input.adapter)
  guard model.languageModel.lmHead==nil else { throw failure("Direct early operator requires tied embeddings") }
  let projection=try FullHeadProjection(weight:model.languageModel.model.embedTokens.weight)
  model.languageModel.fullHeadProjection=projection;model.languageModel.fullHeadMode = .cached
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:input.model));Memory.clearCache()
  for item in input.cases {
   let record=try autoreleasepool {
    try generatePrefix(item,variant:variant,request:request,model:model,tokenizer:tokenizer,early:early,final:final,projection:projection)
   }
   var data=try JSONEncoder().encode(record);data.append(0x0a);FileHandle.standardOutput.write(data)
  }
 }
}
