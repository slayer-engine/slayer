import Foundation
import MLX

func readoutFP32(residual:MLXArray,transport:MLXArray?,rawGain:MLXArray,head:MLXArray,epsilon:Float) throws -> MLXArray {
 guard residual.ndim==1,rawGain.ndim==1,head.ndim==2,head.dim(1)==residual.dim(0),
 rawGain.dim(0)==residual.dim(0),epsilon.isFinite,epsilon>0 else { throw failure("Invalid FP32 readout dimensions") }
 if let transport {
  guard transport.dtype == .float32 && transport.shape == [residual.dim(0),residual.dim(0)] else { throw failure("Invalid FP32 transport") }
 }
 let h=residual.asType(.float32)
 guard all(isFinite(h)).item(Bool.self),sum(h*h).item(Float.self)>0 else { throw failure("Expected finite nonzero residual") }
 #if WRONG_TRANSPOSE
 let z=transport.map { matmul(h,$0) } ?? h
 #else
 let z=transport.map { matmul(h,$0.T) } ?? h
 #endif
 #if ROUNDED_GAIN
 let gain=(rawGain+MLXArray(1,dtype:rawGain.dtype)).asType(.float32)
 #else
 let gain=rawGain.asType(.float32)+MLXArray(Float(1))
 #endif
 #if OMIT_NORMALIZATION
 let normalized=z
 #else
 let normalized=z*rsqrt(mean(z*z,axis:-1,keepDims:true)+MLXArray(epsilon))
 #endif
 return matmul(normalized*gain,head.asType(.float32).T)
}
