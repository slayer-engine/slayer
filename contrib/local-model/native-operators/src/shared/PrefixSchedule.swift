import Foundation
enum PrefixPhase { case running, awaitingDecision, stopped, finished }
final class PrefixSchedule {
 let layerCount:Int
 let decisionLayer:Int
 let context:AnyObject
 private(set) var invocations=0
 private(set) var phase:PrefixPhase = .running
 init(layerCount:Int,decisionLayer:Int,context:AnyObject)throws {
  guard layerCount>0,(0..<layerCount).contains(decisionLayer) else { throw Self.invalid() }
  self.layerCount=layerCount;self.decisionLayer=decisionLayer;self.context=context
 }
 private static func invalid()->NSError {
  NSError(domain:"prefix-schedule",code:1,userInfo:[NSLocalizedDescriptionKey:"Invalid prefix schedule or shared context"])
 }
 func enterLayer(_ index:Int,context:AnyObject)throws {
  guard phase == .running,index==invocations,index<layerCount,context === self.context else { throw Self.invalid() }
  invocations += 1
  if invocations==decisionLayer+1 { phase = .awaitingDecision }
 }
 func decide(stop:Bool)throws {
  guard phase == .awaitingDecision else { throw Self.invalid() }
  phase = stop ? .stopped : .running
 }
 func finish()throws {
  guard phase == .running,invocations==layerCount else { throw Self.invalid() }
  phase = .finished
 }
}
