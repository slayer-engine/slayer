import Foundation
func prefixCheck(_ condition:Bool,_ message:String)throws {
 if !condition { throw NSError(domain:"prefix-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: "+message]) }
}
func prefixRefuses(_ operation:()throws->Void)throws {
 var refused=false
 do { try operation() } catch { refused=true }
 try prefixCheck(refused,"Invalid prefix transition must refuse")
}
@main struct PrefixScheduleAudit {
 static func main()throws {
  let context=NSObject()
  let stopped=try PrefixSchedule(layerCount:4,decisionLayer:1,context:context)
  try stopped.enterLayer(0,context:context);try stopped.enterLayer(1,context:context)
  try prefixCheck(stopped.phase == .awaitingDecision && stopped.invocations==2,"Decision follows the independently specified two-layer prefix")
  try stopped.decide(stop:true)
  try prefixCheck(stopped.phase == .stopped && stopped.invocations==2,"Early route stops without scheduling later layers")
  try prefixRefuses { try stopped.enterLayer(2,context:context) }
  try prefixRefuses { try stopped.finish() }
  let continued=try PrefixSchedule(layerCount:4,decisionLayer:1,context:context)
  try continued.enterLayer(0,context:context);try continued.enterLayer(1,context:context)
  try prefixRefuses { try continued.enterLayer(2,context:context) }
  try continued.decide(stop:false)
  try prefixRefuses { try continued.decide(stop:false) }
  try prefixRefuses { try continued.enterLayer(2,context:NSObject()) }
  try continued.enterLayer(2,context:context);try continued.enterLayer(3,context:context);try continued.finish()
  try prefixCheck(continued.phase == .finished && continued.invocations==4,"Continuation schedules every remaining layer once")
  try prefixRefuses { try continued.enterLayer(4,context:context) }
  try prefixRefuses { _=try PrefixSchedule(layerCount:0,decisionLayer:0,context:context) }
  try prefixRefuses { _=try PrefixSchedule(layerCount:4,decisionLayer:4,context:context) }
  try prefixRefuses { _=try PrefixSchedule(layerCount:4,decisionLayer:-1,context:context) }
  let sequence=try PrefixSchedule(layerCount:4,decisionLayer:1,context:context)
  try prefixRefuses { try sequence.decide(stop:true) }
  try prefixRefuses { try sequence.enterLayer(1,context:context) }
  try prefixRefuses { try sequence.finish() }
  print("PASS: prefix count, actual stop, ordered continuation, shared owner and invalid transitions")
 }
}
