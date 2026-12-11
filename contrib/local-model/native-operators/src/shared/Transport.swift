import Foundation
import MLX
func transportTaskResidual(_ residual:MLXArray,matrix:MLXArray,permutation:[Int]?)throws->MLXArray {
 guard residual.ndim==1,residual.dim(0)>0,residual.dtype == .float32,matrix.shape==[residual.dim(0),residual.dim(0)],
  matrix.dtype == .float32 || matrix.dtype == .float16 else { throw failure("Invalid original J transport shape or dtype") }
 guard all(isFinite(residual)).item(Bool.self) else { throw failure("Nonfinite cached residual") }
 var input=residual
 if let permutation {
  guard permutation.sorted()==Array(0..<residual.dim(0)) else { throw failure("Invalid input-channel permutation") }
  input=residual.take(MLXArray(permutation.map(Int32.init)),axis:0)
 }
 let transported=matmul(input,matrix.asType(.float32).T)
 guard all(isFinite(transported)).item(Bool.self) else { throw failure("Nonfinite original J transport") }
 return transported
}
