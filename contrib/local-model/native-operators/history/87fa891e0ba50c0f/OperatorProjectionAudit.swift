import Foundation
import MLX
func checkOperator(_ condition:Bool,_ message:String)throws {
 if !condition { throw failure("FAIL: "+message) }
}
@main struct OperatorProjectionAudit {
 static func main()throws {
  try Stream.withNewDefaultStream(device:.cpu) {
   let hidden=MLXArray([Float(1),2,3,4,5,6]).reshaped(1,3,2)
   for mode in [FullHeadMode.original,.cached] {
    try checkOperator(try operatorProjectionInput(hidden,routedToNoop:true,mode:mode)==nil,"No-op skips output projection")
   }
   let original=try operatorProjectionInput(hidden,routedToNoop:false,mode:.original)
   try checkOperator(original?.shape==[1,3,2] && original?.asArray(Float.self)==[1,2,3,4,5,6],"Original projection input retains full sequence")
   let cached=try operatorProjectionInput(hidden,routedToNoop:false,mode:.cached)
   try checkOperator(cached?.shape==[1,1,2] && cached?.asArray(Float.self)==[5,6],"Cached projection selects actual final position")
   var refused=0
   do { _=try operatorProjectionInput(hidden,routedToNoop:false,mode:.full) } catch { refused+=1 }
   do { _=try operatorProjectionInput(MLXArray.ones([3,2]),routedToNoop:false,mode:.cached) } catch { refused+=1 }
   do { _=try operatorProjectionInput(MLXArray.ones([2,3,2]),routedToNoop:true,mode:.cached) } catch { refused+=1 }
   try checkOperator(refused==3,"Unsupported mode or batch shape refuses before routing")
   try checkOperator(hidden.asArray(Float.self)==[1,2,3,4,5,6],"Projection selection preserves source hidden state")
   print("PASS: route bypass, final position, original sequence, source preservation and refusals")
  }
 }
}
