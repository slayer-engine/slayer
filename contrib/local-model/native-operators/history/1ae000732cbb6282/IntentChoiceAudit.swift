import Foundation
@main struct IntentChoiceAudit {
 static func main()throws {
  func check(_ condition:Bool,_ message:String)throws {
   if !condition { throw NSError(domain:"intent-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: "+message]) }
  }
  let set=try chooseIntent([0.8,-0.3,-0.4,-0.5])
  try check(set.label=="set" && set.confident && abs(set.gap-1.1)<0.00001,"class order and positive gap")
  let none=try chooseIntent([-0.5,-0.4,-0.3,0.9]);try check(none.label=="none" && none.confident,"none is fourth class")
  let exact=try chooseIntent([0.1,0,-0.1,-0.2]);try check(!exact.confident,"exact0.1gap does not override")
  let tie=try chooseIntent([0.2,0.2,0.1,0]);try check(tie.label=="set" && !tie.confident,"ties defer and have stable class order")
  var refused=0
  for value:[Float] in [[],[1,2,3],[1,2,3,4,5],[0,0,0,Float.nan]] {
   do { _=try chooseIntent(value) } catch { refused+=1 }
  }
  try check(refused==4,"malformed/nonfinite score arrays refuse")
  print("PASS: four-class choice, confidence boundary, ties and malformed inputs")
 }
}
