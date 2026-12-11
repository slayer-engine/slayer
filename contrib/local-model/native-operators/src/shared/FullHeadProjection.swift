import Foundation
import MLX

enum FullHeadMode:String,Codable { case original,full,cached }
final class FullHeadProjection {
 let weight:MLXArray
 let cachedWeight:MLXArray
 let setupMilliseconds:Double
 let additionalPersistentBytes:Int
 init(weight:MLXArray)throws {
  guard weight.ndim==2,weight.dim(0)>0,weight.dim(1)>0 else { throw failure("Invalid full output matrix") }
  self.weight=weight
  let started=DispatchTime.now().uptimeNanoseconds
  cachedWeight=weight.asType(.float32)
  eval(cachedWeight)
  setupMilliseconds=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
  additionalPersistentBytes=weight.dtype == .float32 ? 0 : weight.size*4
 }
 func apply(_ hidden:MLXArray,mode:FullHeadMode)throws->MLXArray {
  guard hidden.ndim>=2,hidden.dim(-1)==weight.dim(1) else { throw failure("Invalid full output hidden shape") }
  // Cache only the observed F32 projection. Other dtypes retain the original promotion behavior.
  let projectedWeight=mode == .cached && hidden.dtype == .float32 ? cachedWeight : weight
  return matmul(hidden,projectedWeight.T)
 }
}
