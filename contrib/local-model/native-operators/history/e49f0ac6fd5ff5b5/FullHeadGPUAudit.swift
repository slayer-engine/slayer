import Foundation
import MLX
@main struct FullHeadGPUAudit {
 static func main()throws {
  let raw:[Float]=[0.9989,-0.031,0.513,1.0001,0.127,-0.933,0.767,0.211,-0.999,0.501,0.017,0.623]
  let input:[Float]=[0.7711,-0.513,0.199,0.917,0.61,0.103,-0.552,0.87]
  for weightType in [DType.float32,DType.bfloat16] {
   let weight=MLXArray(raw).reshaped(3,4).asType(weightType)
   let before=weight.asArray(Float.self)
   let projection=try FullHeadProjection(weight:weight)
   guard projection.cachedWeight.dtype == .float32,projection.cachedWeight.shape==weight.shape else { throw failure("FAIL: F32 cache shape or dtype") }
   guard projection.cachedWeight.asArray(Float.self)==before else { throw failure("FAIL: cache changes rounded source values") }
   for hiddenType in [DType.float32,DType.bfloat16] {
    let hidden=MLXArray(input).reshaped(1,2,4).asType(hiddenType)
    let original=try projection.apply(hidden,mode:.full);let cached=try projection.apply(hidden,mode:.cached)
    guard original.dtype==cached.dtype,original.shape==cached.shape,max(abs(original-cached)).item(Float.self)==0 else { throw failure("FAIL: mixed-precision dtype fallback or full projection parity") }
   }
   guard before==weight.asArray(Float.self) else { throw failure("FAIL: input embedding mutation") }
  }
  print("PASS: exact full output, original dtype fallback and embedding custody for all four F32/BF16 combinations")
 }
}
