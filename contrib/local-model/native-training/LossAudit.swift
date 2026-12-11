import Foundation
import MLX
import MLXNN

@main struct LossAudit {
    static func main() {
        let logits = MLXArray.zeros([1, 22, 2], type: Float.self)
        let targets = MLXArray.zeros([1, 22], type: Int32.self)
        func mask(_ count: Int) -> MLXArray {
            MLXArray((0..<22).map { $0 >= 22 - count ? Float(1) : Float(0) })
                .reshaped([1, 22])
        }
        func gradient(_ count: Int, _ normalizer: Float?) -> [Float] {
            grad { (values: MLXArray) -> MLXArray in
                assistantObjective(
                    logits: values, targets: targets, mask: mask(count),
                    normalizer: normalizer
                ).0
            }(logits).asArray(Float.self)
        }
        func check(_ condition: Bool, _ reason: String) {
            guard condition else {
                fputs("FAIL: \(reason)\n", stderr)
                exit(1)
            }
        }
        let short = gradient(2, 11)
        let long = gradient(20, 11)
        check(abs(short[40] + 1 / 22) < 0.000001, "short-token gradient")
        check(abs(long[40] + 1 / 22) < 0.000001, "long-token gradient")
        check(abs(short[40] - long[40]) < 0.000001, "equal token weights")
        check(short.prefix(40).allSatisfy { $0 == 0 }, "short prompt protected")
        check(long.prefix(4).allSatisfy { $0 == 0 }, "long prompt protected")
        let sequenceShort = gradient(2, nil)
        let sequenceLong = gradient(20, nil)
        check(abs(sequenceShort[40] + 0.25) < 0.000001, "sequence short control")
        check(abs(sequenceLong[40] + 0.025) < 0.000001, "sequence long control")
        let a = assistantObjective(
            logits: logits, targets: targets, mask: mask(2), normalizer: 11
        )
        let b = assistantObjective(
            logits: logits, targets: targets, mask: mask(20), normalizer: 11
        )
        let average = (a.0.item(Float.self) + b.0.item(Float.self)) / 2
        check(abs(average - log(2)) < 0.000001, "average uniform loss scale")
        check(a.1.item(Float.self) == 2, "actual token-count telemetry")
        print("PASS: loss gradients, protected prompt, scale and token count")
    }
}
