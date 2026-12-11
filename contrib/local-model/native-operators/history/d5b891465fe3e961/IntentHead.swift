import Foundation
import MLX
struct LoadedIntentHead { let weight:MLXArray;let bias:MLXArray;let sha256:String }
func loadIntentHead(path:String,sha256:String)throws->LoadedIntentHead {
 let url=URL(fileURLWithPath:path);let hash=noopHash(try Data(contentsOf:url))
 guard hash==sha256 else { throw failure("Intent head hash mismatch") }
 let (arrays,metadata)=try MLX.loadArraysAndMetadata(url:url)
 guard Set(arrays.keys)==Set(["intent.weight","intent.bias"]),
 metadata["architecture"]=="slayer_action_intent_ovr_v1",metadata["classes"]=="set,add,multiply,none",
 metadata["feature"]=="native_final_RMSNorm_output_then_unit_L2",metadata["correction_scope"]=="none,set",
 metadata["guard"]=="literal multiply-to-set v3",metadata["confidence_gap"]=="0.1",
 let weight=arrays["intent.weight"],let bias=arrays["intent.bias"],
 weight.dtype == .float32,bias.dtype == .float32,weight.shape==[4,2560],bias.shape==[4] else { throw failure("Invalid action intent head") }
 eval(weight,bias)
 guard all(isFinite(weight)).item(Bool.self),all(isFinite(bias)).item(Bool.self) else { throw failure("Nonfinite action intent head") }
 return LoadedIntentHead(weight:weight,bias:bias,sha256:hash)
}
func intentScores(feature:MLXArray,head:LoadedIntentHead)throws->[Float] {
 try (0..<4).map { try linearNoopScore(feature:feature,weight:head.weight[$0],bias:head.bias[$0].reshaped(1)) }
}
