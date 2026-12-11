import Foundation
import MLX
import MLXNN
@main struct LossAudit {
 static func main() {
  let x=MLXArray.zeros([1,22,2],type:Float.self)
  let targets=MLXArray.zeros([1,22],type:Int32.self)
  func mask(_ n:Int)->MLXArray { MLXArray((0..<22).map { $0>=22-n ? Float(1):Float(0) }).reshaped([1,22]) }
  func gradient(_ n:Int,_ denominator:Float?)->[Float] {
   let g=grad { (v:MLXArray)->MLXArray in assistantObjective(logits:v,targets:targets,mask:mask(n),normalizer:denominator).0 }(x)
   return g.asArray(Float.self)
  }
  func check(_ yes:Bool,_ reason:String) { guard yes else { fputs("FAIL: \(reason)\n",stderr);exit(1) } }
  let short=gradient(2,11),long=gradient(20,11)
  check(abs(short[40]+1/22)<0.000001,"short answer per-token gradient must use corpus normalizer")
  check(abs(long[40]+1/22)<0.000001,"long answer per-token gradient must use corpus normalizer")
  check(abs(short[40]-long[40])<0.000001,"equal logits and labels require equal per-token gradient")
  check(short.prefix(40).allSatisfy { $0==0 },"prompt/padding gradients must remain zero")
  check(long.prefix(4).allSatisfy { $0==0 },"long answer prompt gradients must remain zero")
  let seqShort=gradient(2,nil),seqLong=gradient(20,nil)
  check(abs(seqShort[40]+0.25)<0.000001 && abs(seqLong[40]+0.025)<0.000001,"sequence control must retain analytical mean-loss gradients")
  let a=assistantObjective(logits:x,targets:targets,mask:mask(2),normalizer:11).0.item(Float.self)
  let b=assistantObjective(logits:x,targets:targets,mask:mask(20),normalizer:11).0.item(Float.self)
  check(abs((a+b)/2-log(2))<0.000001,"corpus-mean normalizer must preserve average uniform-loss scale")
  check(assistantObjective(logits:x,targets:targets,mask:mask(2),normalizer:11).1.item(Float.self)==2,"token telemetry must remain actual mask count")
  print("PASS: analytical gradients, protected prompt, sequence control, loss scale and telemetry")
 }
}
