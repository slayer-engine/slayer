import Foundation
import MLX
import MLXNN
@main struct ConstraintAudit {
 static func main() {
  let selected=frozenAdapterKeys.sorted().first!
  let input=ModuleParameters.unflattened([(selected,MLXArray([Float(3.5),-7])),("protected.gradient",MLXArray([Float(-2.25),9]))])
  let result=Dictionary(uniqueKeysWithValues:constrainAdapterGradient(input).flattened())
  guard result.keys.count==2 && result[selected]!.asArray(Float.self)==[0,0] else {fputs("FAIL: selected gradient not zero\n",stderr);exit(1)}
  guard result["protected.gradient"]!.asArray(Float.self)==[-2.25,9] else {fputs("FAIL: protected gradient changed\n",stderr);exit(1)}
  print("PASS: selected gradient zero; unrelated gradient bit-preserved")
 }
}
