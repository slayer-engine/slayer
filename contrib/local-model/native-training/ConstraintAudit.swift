import Foundation
import MLX
import MLXNN

@main struct ConstraintAudit {
    static func main() {
        let selected = "layers.30.mlp.down_proj.lora_a"
        let protected = "layers.24.linear_attn.out_proj.lora_b"
        let input = ModuleParameters.unflattened([
            (selected, MLXArray([Float(3.5), -7])),
            (protected, MLXArray([Float(-2.25), 9])),
        ])
        let constrained = constrainAdapterGradient(input, frozenKeys: [selected])
        let result = Dictionary(uniqueKeysWithValues: constrained.flattened())
        guard result.count == 2,
            result[selected]!.asArray(Float.self) == [0, 0]
        else {
            fputs("FAIL: selected gradient not zero\n", stderr)
            exit(1)
        }
        guard result[protected]!.asArray(Float.self) == [-2.25, 9] else {
            fputs("FAIL: protected gradient changed\n", stderr)
            exit(1)
        }
        print("PASS: selected gradient zero; protected gradient unchanged")
    }
}
