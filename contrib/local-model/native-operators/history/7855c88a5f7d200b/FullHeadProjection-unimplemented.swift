import Foundation
import MLX

enum FullHeadMode:String,Codable { case original,full,cached }
final class FullHeadProjection {
 let weight:MLXArray
 init(weight:MLXArray)throws {
  self.weight=weight
 }
 func apply(_ hidden:MLXArray,mode:FullHeadMode)throws->MLXArray {
  throw failure("Full-head cache not implemented")
 }
}
