import Foundation
import MLX
import MLXNN
import MLXLMCommon

struct NeuronAblation: Codable, Hashable { let layer: Int; let index: Int }
struct NeuronAudit: Encodable {
 let layer: Int
 let naturalMaximum: Float
 let zeroedMaximum: Float
 let protectedDifference: Float
}

final class ProbeNeuronMask {
 let keep: MLXArray
 var naturalMaximum = MLXArray(Float(0))
 var zeroedMaximum = MLXArray(Float(0))
 var protectedDifference = MLXArray(Float(0))
 init(indices: Set<Int>, width: Int) {
  keep = MLXArray((0..<width).map { indices.contains($0) ? Float(0) : Float(1) })
  eval(keep)
 }
 func apply(_ values: MLXArray) -> MLXArray {
  let retained = keep.asType(values.dtype)
  let selected = 1 - retained
  let result = values * retained
  naturalMaximum = max(abs(values) * selected)
  zeroedMaximum = max(abs(result) * selected)
  protectedDifference = max(abs(result - values) * retained)
  return result
 }
 func audit(layer: Int) -> NeuronAudit {
  NeuronAudit(layer: layer, naturalMaximum: naturalMaximum.item(Float.self), zeroedMaximum: zeroedMaximum.item(Float.self), protectedDifference: protectedDifference.item(Float.self))
 }
}

func failure(_ message: String) -> NSError {
 NSError(domain: "native-lens", code: 1, userInfo: [NSLocalizedDescriptionKey: message])
}

func loadProbeModel(model path: String, adapter: String?) throws -> ProbeQwen35Model {
 let directory = URL(fileURLWithPath: path)
 let config = try JSONDecoder().decode(ProbeQwen35Configuration.self, from: Data(contentsOf: directory.appendingPathComponent("config.json")))
 guard config.textConfig.hiddenSize == 2560 && config.textConfig.hiddenLayers == 32 && config.textConfig.numExperts == 0 else { throw failure("Unsupported model layout") }
 let model = ProbeQwen35Model(config)
 var weights: [String: MLXArray] = [:]
 for file in try FileManager.default.contentsOfDirectory(at: directory, includingPropertiesForKeys: nil) where file.pathExtension == "safetensors" {
  weights.merge(try MLX.loadArrays(url: file)) { _, new in new }
 }
 try model.update(parameters: ModuleParameters.unflattened(model.sanitize(weights: weights)), verify: .all)
 weights.removeAll()
 if let adapter {
  try LoRAContainer.from(directory: URL(fileURLWithPath: adapter)).load(into: model)
 }
 model.train(false)
 eval(model)
 return model
}
