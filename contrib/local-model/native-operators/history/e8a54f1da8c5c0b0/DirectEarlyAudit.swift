import Foundation
@main struct DirectEarlyAudit {
 static func main()throws {
  func request(model:String="/model",adapter:String="/adapter",early:String="/early.safetensors",final:String="/final.safetensors",earlyHash:String=String(repeating:"a",count:64),finalHash:String=String(repeating:"b",count:64),layer:Int=7,cases:[NoopCase]=[NoopCase(id:"one",prompt:"hello",maxTokens:96)],cache:Int=536870912)->DirectEarlyRequest {
   DirectEarlyRequest(model:model,adapter:adapter,finalHead:final,finalHeadSHA256:finalHash,earlyHead:early,earlyHeadSHA256:earlyHash,decisionLayer:layer,cases:cases,cacheBytes:cache)
  }
  try validateDirectEarly(request());try validateDirectEarly(request(cache:0))
  let bad=[request(model:"relative"),request(adapter:"relative"),request(early:"/early.bin"),request(final:"final.safetensors"),request(earlyHash:"bad"),request(finalHash:String(repeating:"g",count:64)),request(layer:15),request(cases:[]),request(cases:[NoopCase(id:"one",prompt:"hello",maxTokens:97)]),request(cases:[NoopCase(id:"one",prompt:"",maxTokens:8)]),request(cases:[NoopCase(id:"one",prompt:String(repeating:"a",count:8193),maxTokens:8)]),request(cases:[NoopCase(id:"one",prompt:"a",maxTokens:8),NoopCase(id:"one",prompt:"b",maxTokens:8)]),request(cache:3<<30)]
  var refused=0
  for input in bad { do { try validateDirectEarly(input) } catch { refused+=1 } }
  guard refused==bad.count else { throw failure("FAIL: Direct early request boundaries escaped") }
  print("PASS: valid direct active requests and13malformed input refusals")
 }
}
