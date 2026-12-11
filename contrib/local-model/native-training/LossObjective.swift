import MLX
import MLXNN

// Callers supply a positive corpus mean or nil for the sequence control.
func assistantObjective(
    logits: MLXArray, targets: MLXArray, mask: MLXArray,
    normalizer: Float?
) -> (MLXArray, MLXArray) {
    let retained = mask
    let tokenCount = mask.sum()
    let denominator = normalizer.map { MLXArray($0) } ?? tokenCount
    let maskedLoss = crossEntropy(logits: logits, targets: targets) * retained
    return (maskedLoss.sum() / denominator, tokenCount)
}
