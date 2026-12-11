import Foundation
import MLX
func noopFeature(_ hidden:MLXArray)throws->MLXArray {
 guard hidden.ndim==3,hidden.dim(0)==1,hidden.dim(1)>0,hidden.dim(2)==2560 else { throw failure("Invalid decision-feature shape") }
 let vector=hidden[0,hidden.dim(1)-1,0...].asType(.float32)
 let squared=sum(vector*vector)
 let norm=squared.item(Float.self)
 guard norm.isFinite,norm>0 else { throw failure("Invalid decision-feature norm") }
 let feature=vector*rsqrt(squared)
 eval(feature)
 guard all(isFinite(feature)).item(Bool.self) else { throw failure("Nonfinite decision feature") }
 return feature
}
