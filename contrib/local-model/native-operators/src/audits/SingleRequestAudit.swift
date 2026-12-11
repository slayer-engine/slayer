import Foundation
func checkSingle(_ condition:Bool,_ message:String)throws { if !condition { throw failure("FAIL: "+message) } }
@main struct SingleRequestAudit {
 static func main()throws {
  func request(model:String="/model",adapter:String="/adapter",head:String="/head.safetensors",hash:String=String(repeating:"a",count:64),cases:[NoopCase]=[NoopCase(id:"one",prompt:"hello",maxTokens:96)],cache:Int=536870912,enabled:Bool=true)->SingleOperatorRequest {
   SingleOperatorRequest(model:model,adapter:adapter,head:head,headSHA256:hash,cases:cases,cacheBytes:cache,cacheOutput:enabled)
  }
  try validateSingleOperator(request());try validateSingleOperator(request(enabled:false))
  let bad=[request(model:"relative"),request(adapter:"relative"),request(head:"/head.bin"),request(hash:"bad"),request(cases:[]),request(cases:[NoopCase(id:"one",prompt:"hello",maxTokens:97)]),request(cases:[NoopCase(id:"one",prompt:"",maxTokens:8)]),request(cases:[NoopCase(id:"one",prompt:"a",maxTokens:8),NoopCase(id:"one",prompt:"b",maxTokens:8)]),request(cache:3<<30)]
  var refused=0
  for input in bad { do { try validateSingleOperator(input) } catch { refused+=1 } }
  try checkSingle(refused==bad.count,"Paths, pinned head identity, token budget, unique cases and cache bounds refuse invalid requests")
  print("PASS: required head, both cache configurations and malformed request refusals")
 }
}
