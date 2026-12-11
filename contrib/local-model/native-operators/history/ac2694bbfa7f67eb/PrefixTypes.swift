import Foundation
import MLX
import MLXLMCommon

enum PrefixMode:String,Codable { case full,shadow,active }
struct PrefixObservation:Codable {
 let featureSHA256:String
 let score:Float
 let threshold:Float
 let wouldRouteToNoop:Bool
}
final class NativePrefillContext {
 let attentionMask:MLXFast.ScaledDotProductAttentionMaskMode
 let ssmMask:MLXArray?
 let cache:[KVCache?]
 init(attentionMask:MLXFast.ScaledDotProductAttentionMaskMode,ssmMask:MLXArray?,cache:[KVCache?]) {
  self.attentionMask=attentionMask;self.ssmMask=ssmMask;self.cache=cache
 }
}
struct PrefixPrefill {
 let hidden:MLXArray?
 let observation:PrefixObservation?
 let layerInvocations:Int
 let stopped:Bool
}
