import Foundation
import MLX

func linearNoopScore(feature:MLXArray,weight:MLXArray,bias:MLXArray)throws->Float {
 guard feature.dtype == .float32,weight.dtype == .float32,bias.dtype == .float32,
 feature.shape==[2560],weight.shape==[2560],bias.shape==[1] else { throw failure("Invalid no-op readout shape or dtype") }
 let score=(sum(feature*weight)+bias[0]).item(Float.self)
 guard score.isFinite else { throw failure("Nonfinite no-op readout") }
 return score
}
func routeToNoop(score:Float,threshold:Float)throws->Bool {
 guard score.isFinite,threshold.isFinite else { throw failure("Nonfinite no-op decision") }
 return score>threshold
}
