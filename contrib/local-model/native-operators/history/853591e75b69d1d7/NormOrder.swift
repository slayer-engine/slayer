import Foundation
func normIn16Lanes(_ values:UnsafeBufferPointer<Float>)throws->Float {
 let width=16
 var accumulators=Array(repeating:Float(0),count:width)
 let vectorEnd=values.count-values.count%width
 var i=0
 while i<vectorEnd {
  for lane in 0..<width {
   let value=values[i+lane]
   guard value.isFinite else { throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"Nonfinite input"]) }
   let squared:Float=value*value
   accumulators[lane]=accumulators[lane]+squared
  }
  i+=width
 }
 var total=accumulators[0]
 for lane in 1..<width { total=total+accumulators[lane] }
 while i<values.count {
  let value=values[i]
  guard value.isFinite else { throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"Nonfinite input"]) }
  total=total+value*value;i+=1
 }
 return sqrtf(total)
}
