import Foundation
import MLX

@main struct ProjectionAudit {
 static func main() throws {
  Memory.cacheLimit = 32 << 20
  let weights=MLXArray((0..<28).map { Float($0-11) }).reshaped(7,4)
  let before=weights+MLXArray(Float(0))
  eval(before)
  let ids=[5,1,6]
  for weightType in [DType.float32,DType.bfloat16] {
  let projectionWeight=weights.asType(weightType)
  let projection=try StructuredOutputProjection(weight:projectionWeight,tokenIDs:ids)
  for dtype in [DType.float32,DType.bfloat16] {
   let hidden=MLXArray([Float(1),2,-1,0,2,0,1,-1,0,1,2,3]).reshaped(1,3,4).asType(dtype)
   let dense=matmul(hidden,projectionWeight.T)
   let masked=projection.apply(hidden,mode:.masked)
   let sparse=projection.apply(hidden,mode:.rows)
   for row in 0..<3 {
    for id in 0..<7 {
     let a=masked[0,row,id].item(Float.self);let b=sparse[0,row,id].item(Float.self)
     if ids.contains(id) {
      let expected=dense[0,row,id].item(Float.self)
      guard a==expected && b==expected else { throw failure("FAIL: row-map or selected projection mismatch") }
     } else {
      guard a == -.infinity && b == -.infinity else { throw failure("FAIL: excluded token was allowed") }
     }
    }
   }
  }
  }
  guard max(abs(weights-before)).item(Float.self)==0 else { throw failure("FAIL: input embedding modified") }
  for invalid in [[],[1,1],[-1,2],[0,7]] {
   do { _=try StructuredOutputProjection(weight:weights,tokenIDs:invalid);throw failure("FAIL: invalid token map accepted") }
   catch let error as NSError { if error.localizedDescription.hasPrefix("FAIL:") { throw error } }
  }
  print("PASS: selected rows preserve unsorted vocabulary IDs, excluded logits, input embeddings, float32/bfloat16 values, and reject invalid maps")
 }
}
