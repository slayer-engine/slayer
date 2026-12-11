import Foundation
@main struct StreamRequestAudit {
 static func main()throws {
  func check(_ okay:Bool,_ message:String)throws { if !okay { throw NSError(domain:"stream-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: "+message]) } }
  let baseline:[String:Any]=["model":"/missing-model","adapter":"/missing-adapter","head":"/missing/head.safetensors","headSHA256":String(repeating:"a",count:64),"cacheBytes":536870912,"maxCases":64,"deadlineSeconds":300]
  func initial(_ patch:[String:Any])throws->StreamInit { try decodeStreamInit(JSONSerialization.data(withJSONObject:baseline.merging(patch) { _,new in new })) }
  let valid=try initial([:]);try check(valid.maxCases==64 && valid.deadlineSeconds==300,"bounded valid setup")
  let invalid:[[String:Any]]=[["model":"relative"],["adapter":"relative"],["head":"relative.safetensors"],["head":"/bad.txt"],["headSHA256":"abcd"],["cacheBytes":-1],["cacheBytes":2147483649 as Int64],["maxCases":0],["maxCases":65],["deadlineSeconds":4],["deadlineSeconds":301],["unknown":true],["model":1]]
  var rejected=0;for patch in invalid { do { _=try initial(patch) } catch { rejected+=1 } };try check(rejected==invalid.count,"all invalid setups refuse")
  var oversized=false;do { _=try initial(["model":"/"+String(repeating:"a",count:32768)]) } catch { oversized=true };try check(oversized,"otherwise valid setup exceeding wire byte budget refuses")
  let item:[String:Any]=["caseID":"turn-0","prompt":"A bounded prompt","maxTokens":96]
  func next(_ patch:[String:Any],seen:Set<String>=[])throws->StreamCase { try decodeStreamCase(JSONSerialization.data(withJSONObject:item.merging(patch) { _,new in new }),seen:seen,limit:64) }
  let accepted=try next([:]);try check(accepted.caseID=="turn-0" && accepted.maxTokens==96,"valid case decoded")
  let badCases:[[String:Any]]=[["caseID":""],["caseID":String(repeating:"🙂",count:40)],["prompt":" \n "],["maxTokens":0],["maxTokens":97],["prompt":String(repeating:"a",count:16385)],["prompt":String(repeating:"🙂",count:5000)],["unknown":true],["caseID":false]]
  rejected=0;for patch in badCases { do { _=try next(patch) } catch { rejected+=1 } };try check(rejected==badCases.count,"all invalid cases refuse")
  var duplicate=false;do { _=try next([:],seen:["turn-0"]) } catch { duplicate=true };try check(duplicate,"duplicate IDs refuse")
  var full=false;do { _=try decodeStreamCase(JSONSerialization.data(withJSONObject:item),seen:["one"],limit:1) } catch { full=true };try check(full,"exhausted budget refuses")
  for data in [Data("[]".utf8),Data("{".utf8),Data(String(repeating:" ",count:32769).utf8)] {
   var denied=false;do { _=try decodeStreamInit(data) } catch { denied=true };try check(denied,"malformed or overlarge setup refuses")
  }
  print("PASS:bounded stream setup,cases,unknown keys,duplicates and exhausted budgets")
 }
}
