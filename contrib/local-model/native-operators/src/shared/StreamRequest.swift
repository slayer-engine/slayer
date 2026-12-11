import Foundation
struct StreamInit:Decodable { let model:String;let adapter:String;let head:String;let headSHA256:String;let cacheBytes:Int;let maxCases:Int;let deadlineSeconds:Int }
struct StreamCase:Decodable { let caseID:String;let prompt:String;let maxTokens:Int }
private func streamObject<T:Decodable>(_ data:Data,keys:Set<String>,as type:T.Type)throws->T {
 guard (1...32768).contains(data.count),let object=try JSONSerialization.jsonObject(with:data) as? [String:Any],Set(object.keys)==keys else {
  throw NSError(domain:"stream-request",code:1,userInfo:[NSLocalizedDescriptionKey:"Invalid stream wire object"])
 }
 return try JSONDecoder().decode(type,from:data)
}
func decodeStreamInit(_ data:Data)throws->StreamInit {
 let value=try streamObject(data,keys:["model","adapter","head","headSHA256","cacheBytes","maxCases","deadlineSeconds"],as:StreamInit.self)
 guard value.model.hasPrefix("/"),value.adapter.hasPrefix("/"),value.head.hasPrefix("/"),value.head.hasSuffix(".safetensors"),
 value.headSHA256.count==64,value.headSHA256.allSatisfy({ $0.isHexDigit }),
 (0...(2<<30)).contains(value.cacheBytes),(1...64).contains(value.maxCases),(5...300).contains(value.deadlineSeconds) else {
  throw NSError(domain:"stream-request",code:2,userInfo:[NSLocalizedDescriptionKey:"Invalid bounded stream setup"])
 }
 return value
}
func decodeStreamCase(_ data:Data,seen:Set<String>,limit:Int)throws->StreamCase {
 let value=try streamObject(data,keys:["caseID","prompt","maxTokens"],as:StreamCase.self)
 guard (1...64).contains(limit),seen.count<limit,!seen.contains(value.caseID),(1...128).contains(value.caseID.utf8.count),
 !value.prompt.trimmingCharacters(in:.whitespacesAndNewlines).isEmpty,value.prompt.utf8.count<=16384,(1...96).contains(value.maxTokens) else {
  throw NSError(domain:"stream-request",code:3,userInfo:[NSLocalizedDescriptionKey:"Invalid stream case or exhausted budget"])
 }
 return value
}
