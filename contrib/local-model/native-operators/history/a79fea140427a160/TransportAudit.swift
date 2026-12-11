import Foundation
import MLX
@main struct TransportAudit {
 static func main()throws {
  try Stream.withNewDefaultStream(device:.cpu) {
   let x=MLXArray([Float(2),-1]);let matrix=MLXArray([Float(1),2,3,4]).reshaped(2,2)
   let direct=try transportTaskResidual(x,matrix:matrix,permutation:nil)
   guard direct.asArray(Float.self)==[0,2] else { throw failure("FAIL: independent nonsymmetric J times column-vector convention") }
   let permuted=try transportTaskResidual(x,matrix:matrix,permutation:[1,0])
   guard permuted.asArray(Float.self)==[3,5] else { throw failure("FAIL: input-channel permutation control") }
   guard x.asArray(Float.self)==[2,-1],matrix.asArray(Float.self)==[1,2,3,4] else { throw failure("FAIL: residual or lens mutation") }
   var rejected=0
   for bad in [[0,0],[-1,1],[0],[0,2]] {
    do { _=try transportTaskResidual(x,matrix:matrix,permutation:bad) } catch { rejected += 1 }
   }
   do { _=try transportTaskResidual(x,matrix:MLXArray.ones([2,3]),permutation:nil) } catch { rejected += 1 }
   do { _=try transportTaskResidual(MLXArray.ones([1,2]),matrix:matrix,permutation:nil) } catch { rejected += 1 }
   do { _=try transportTaskResidual(MLXArray([Float.nan,1]),matrix:matrix,permutation:nil) } catch { rejected += 1 }
   guard rejected==7 else { throw failure("FAIL: malformed transport refused") }
   print("PASS: independent original J orientation, channel-permutation control, custody and seven anti-tests")
  }
 }
}
