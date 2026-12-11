import MLX
import MLXNN

// A fresh optimizer and zero gradients retain the selected adapter values.
func constrainAdapterGradient(
    _ input: ModuleParameters, frozenKeys: Set<String>
) -> ModuleParameters {
    ModuleParameters.unflattened(input.flattened().map { key, value in
        let frozen = frozenKeys.contains(key)
        return (key, frozen ? MLXArray.zeros(like: value) : value)
    })
}
