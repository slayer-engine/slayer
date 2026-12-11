import MLX
import MLXNN
func assistantObjective(logits:MLXArray,targets:MLXArray,mask:MLXArray,normalizer:Float?)->(MLXArray,MLXArray) {
 let retained=mask
 let count=mask.sum()
 let denominator=normalizer.map { MLXArray($0) } ?? count
 return ((crossEntropy(logits:logits,targets:targets)*retained).sum()/denominator,count)
}
