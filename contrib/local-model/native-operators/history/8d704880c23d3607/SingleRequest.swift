import Foundation
struct SingleOperatorRequest:Decodable {
 let model:String;let adapter:String;let head:String;let headSHA256:String
 let cases:[NoopCase];let cacheBytes:Int;let cacheOutput:Bool
}
func validateSingleOperator(_ request:SingleOperatorRequest)throws {
 guard request.model.hasPrefix("/"),request.adapter.hasPrefix("/"),request.head.hasPrefix("/"),request.head.hasSuffix(".safetensors"),
  request.headSHA256.count==64,request.headSHA256.allSatisfy({ $0.isHexDigit }),
  (1...256).contains(request.cases.count),Set(request.cases.map(\.id)).count==request.cases.count,
  request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && (1...96).contains($0.maxTokens) }),
  (0...(2<<30)).contains(request.cacheBytes) else { throw failure("Invalid single-operator request") }
}
