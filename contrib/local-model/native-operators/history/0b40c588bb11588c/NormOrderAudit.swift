import Foundation
@main struct NormOrderAudit {
 static func main()throws {
  var values=Array(repeating:Float(1),count:16*1024);values[0]=10_000
  let actual=try values.withUnsafeBufferPointer { try normIn16Lanes($0) }
  let expected=sqrtf(Float(100_000_000)+Float(15*1024))
  guard actual==expected && actual != Float(10_000) else { throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: lane-wise Float32 reduction differs from independent golden sum"]) }
  let tail=try Array(repeating:Float(1),count:17).withUnsafeBufferPointer { try normIn16Lanes($0) }
  guard tail==sqrtf(Float(17)) else { throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: scalar tail omitted"]) }
  do { _=try [Float.infinity].withUnsafeBufferPointer { try normIn16Lanes($0) };throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: nonfinite input accepted"]) }
  catch let error as NSError { if error.localizedDescription.hasPrefix("FAIL:") { throw error } }
  print("PASS: explicit16-lane Float32 accumulation, scalar tail and nonfinite refusal")
 }
}
