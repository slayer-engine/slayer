import Foundation
import MLX

enum ProjectionMode:String,Codable { case original,full,masked,rows }
final class StructuredOutputProjection {
 let weight:MLXArray
 let selectedWeight:MLXArray
 let ids:MLXArray
 let tokenIDs:[Int]
 init(weight:MLXArray,tokenIDs:[Int]) throws {
  guard weight.ndim==2, !tokenIDs.isEmpty, Set(tokenIDs).count==tokenIDs.count,
   tokenIDs.allSatisfy({ (0..<weight.dim(0)).contains($0) }) else { throw failure("Invalid structured-output token map") }
  self.weight=weight;self.tokenIDs=tokenIDs
  ids=MLXArray(tokenIDs.map(Int32.init))
  #if SHIFT_ROW
  selectedWeight=weight.take(MLXArray(tokenIDs.map { Int32(($0+1)%weight.dim(0)) }),axis:0)
  #else
  selectedWeight=weight.take(ids,axis:0)
  #endif
  eval(ids,selectedWeight)
 }
 func apply(_ hidden:MLXArray,mode:ProjectionMode)->MLXArray {
  if mode == .full || mode == .original { return matmul(hidden,weight.T) }
  let values=mode == .masked ? matmul(hidden,weight.T).take(ids,axis:-1) : matmul(hidden,selectedWeight.T)
  var shape=hidden.shape;shape[shape.count-1]=weight.dim(0)
  #if ALLOW_EXCLUDED
  let excluded=MLXArray.zeros(shape,dtype:values.dtype)
  #else
  let excluded=MLXArray.full(shape,values:MLXArray(-Float.infinity),dtype:values.dtype)
  #endif
  let indexShape=Array(repeating:1,count:values.ndim-1)+[tokenIDs.count]
  #if REVERSE_ROW
  return putAlong(excluded,broadcast(MLXArray(tokenIDs.reversed().map(Int32.init)).reshaped(indexShape),to:values.shape),values:values,axis:-1)
  #else
  return putAlong(excluded,broadcast(ids.reshaped(indexShape),to:values.shape),values:values,axis:-1)
  #endif
 }
}
