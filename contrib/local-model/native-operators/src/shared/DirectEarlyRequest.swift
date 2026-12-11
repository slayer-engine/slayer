import Foundation
struct DirectEarlyRequest:Decodable {
 let model:String;let adapter:String
 let finalHead:String;let finalHeadSHA256:String
 let earlyHead:String;let earlyHeadSHA256:String
 let decisionLayer:Int;let cases:[NoopCase];let cacheBytes:Int
}
func validateDirectEarly(_ request:DirectEarlyRequest)throws {
 guard request.model.hasPrefix("/"),request.adapter.hasPrefix("/"),
  [request.earlyHead,request.finalHead].allSatisfy({ $0.hasPrefix("/") && $0.hasSuffix(".safetensors") }),
  [request.earlyHeadSHA256,request.finalHeadSHA256].allSatisfy({ $0.count==64 && $0.allSatisfy({ $0.isHexDigit }) }),
  request.decisionLayer==7,(1...256).contains(request.cases.count),Set(request.cases.map(\.id)).count==request.cases.count,
  request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty && $0.prompt.utf8.count<=8192 && (1...96).contains($0.maxTokens) }),
  (0...(2<<30)).contains(request.cacheBytes) else { throw failure("Invalid direct early request") }
}
