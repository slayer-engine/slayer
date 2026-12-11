import Foundation
import MLX

@main struct ReadoutAudit {
 static func main() throws {
  Memory.cacheLimit=32 << 20
  let h:[Float]=[0.75,-1.25]
  let matrix:[Float]=[2,-1,0.5,3]
  let raw:[Float]=[0.00390625,-0.001953125]
  let head:[Float]=[1,-2,0.5,4,-3,1]
  let epsilon:Float=0.000001
  for transported in [false,true] {
   let z:[Float]=transported ? [h[0]*matrix[0]+h[1]*matrix[1],h[0]*matrix[2]+h[1]*matrix[3]] : h
   let norm:Float=sqrtf((z[0]*z[0]+z[1]*z[1])/2+epsilon)
   let normalized0:Float=z[0]/norm*(Float(1)+raw[0])
   let normalized1:Float=z[1]/norm*(Float(1)+raw[1])
   let expected:[Float]=(0..<3).map { i in normalized0*head[i*2]+normalized1*head[i*2+1] }
   let result=try readoutFP32(residual:MLXArray(h).asType(.bfloat16),transport:transported ? MLXArray(matrix).reshaped(2,2) : nil,rawGain:MLXArray(raw).asType(.bfloat16),head:MLXArray(head).reshaped(3,2).asType(.bfloat16),epsilon:epsilon)
   guard result.dtype == .float32 else { throw failure("FAIL: readout not FP32") }
   let got=result.asArray(Float.self)
   guard zip(got,expected).allSatisfy({ pair in Swift.abs(pair.0-pair.1)<Float(0.000002) }) else { throw failure("FAIL: transport, FP32 gain or normalization mismatch; got \(got), expected \(expected)") }
  }
  for bad in [MLXArray([Float(0),0]),MLXArray([Float.infinity,1]),MLXArray([Float.nan,1])] {
   do { _=try readoutFP32(residual:bad,transport:nil,rawGain:MLXArray(raw),head:MLXArray(head).reshaped(3,2),epsilon:epsilon);throw failure("FAIL: invalid residual accepted") }
   catch let error as NSError { if error.localizedDescription.hasPrefix("FAIL:") { throw error } }
  }
  do { _=try readoutFP32(residual:MLXArray(h),transport:MLXArray(matrix).reshaped(2,2).asType(.bfloat16),rawGain:MLXArray(raw),head:MLXArray(head).reshaped(3,2),epsilon:epsilon);throw failure("FAIL: nonFP32 map accepted") }
  catch let error as NSError { if error.localizedDescription.hasPrefix("FAIL:") { throw error } }
  print("PASS: independent scalar direct/transport readout, matrix orientation, FP32 offset-one gain, normalization, dtype and invalid residual checks")
 }
}
