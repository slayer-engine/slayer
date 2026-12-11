import MLX
import MLXNN
func constrainAdapterGradient(_ input:ModuleParameters)->ModuleParameters {
 ModuleParameters.unflattened(input.flattened().map { key,value in
  (key,frozenAdapterKeys.contains(key) ? MLXArray.zeros(like:value) : value)
 })
}
let frozenAdapterKeys:Set<String>=["language_model.model.layers.30.mlp.down_proj.lora_a","language_model.model.layers.30.mlp.down_proj.lora_b","language_model.model.layers.30.mlp.gate_proj.lora_a","language_model.model.layers.30.mlp.gate_proj.lora_b","language_model.model.layers.30.mlp.up_proj.lora_a","language_model.model.layers.30.mlp.up_proj.lora_b","language_model.model.layers.31.mlp.down_proj.lora_a","language_model.model.layers.31.mlp.down_proj.lora_b","language_model.model.layers.31.mlp.gate_proj.lora_a","language_model.model.layers.31.mlp.gate_proj.lora_b","language_model.model.layers.31.mlp.up_proj.lora_a","language_model.model.layers.31.mlp.up_proj.lora_b"]
