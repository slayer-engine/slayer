import Foundation
import MLX
import MLXNN
import MLXLMCommon
import Tokenizers

// This backend receives a typed request from the pzm command.
struct ProbeRequest: Decodable {
 let model: String
 let adapter: String?
 let lens: String
 let prompt: String
 let layers: [Int]
 let skipMLP: [Int]?
 let neurons: [NeuronAblation]?
}

struct TokenScore: Codable {
 let id: Int
 let text: String
 let logit: Float
}
struct LayerResult: Codable {
 let layer: Int
 let jacobian: [TokenScore]
 let direct: [TokenScore]
}
struct ProbeResponse: Codable {
 let tokenCount: Int
 let forwardDifference: Float
 let final: [TokenScore]
 let layers: [LayerResult]
 let skipMLP: [Int]
 let neurons: [NeuronAblation]
}

@main struct NativeLensBackend {
 static func main() async throws {
  let request = try JSONDecoder().decode(ProbeRequest.self, from: FileHandle.standardInput.readDataToEndOfFile())
  let directory = URL(fileURLWithPath: request.model)
  let model = try loadProbeModel(model: request.model, adapter: request.adapter)
  let bypass = request.skipMLP ?? []
  guard Set(bypass).count == bypass.count else { throw failure("Duplicate bypass layer") }
  try model.languageModel.model.setMLPBypasses(Set(bypass))
  let units = request.neurons ?? []
  guard units.allSatisfy({ !bypass.contains($0.layer) }) else { throw failure("Shadowed neuron bypass") }
  try model.languageModel.model.setNeuronBypasses(units)
  let tokenizer = try await AutoTokenizer.from(modelFolder: directory)
  let ids = tokenizer.encode(text: request.prompt)
  guard !ids.isEmpty && ids.count <= 1024 else { throw failure("Prompt must contain 1 to 1024 tokens") }
  let input = MLXArray(ids).reshaped(1, ids.count)
  let states = model.languageModel.model.capture(input, cache: model.newCache(parameters: nil).map { Optional($0) })
  let full = model(input, cache: model.newCache(parameters: nil))
  func unembed(_ hidden: MLXArray) -> MLXArray {
   let normalized = model.languageModel.model.norm(hidden)
   if let head = model.languageModel.lmHead { return head(normalized) }
   return model.languageModel.model.embedTokens.asLinear(normalized)
  }
  let reconstructed = unembed(states[31])
  let difference = max(abs(full.asType(.float32) - reconstructed.asType(.float32))).item(Float.self)
  guard difference == 0 else { throw failure("Captured forward differs from ordinary forward by \(difference)") }
  let lens = try MLX.loadArrays(url: URL(fileURLWithPath: request.lens))
  func scores(_ logits: MLXArray) -> [TokenScore] {
   let flat = logits.reshaped(-1).asType(.float32)
   let indices = argSort(-flat)[0..<10].asArray(Int32.self)
   return indices.map { index in
    TokenScore(id: Int(index), text: tokenizer.decode(tokens: [Int(index)]), logit: flat[Int(index)].item(Float.self))
   }
  }
  var results: [LayerResult] = []
  for layer in request.layers {
   guard layer >= 0 && layer < 31, let transport = lens["J.\(layer)"], transport.shape == [2560,2560] else { throw failure("Missing or incompatible lens layer") }
   let residual = states[layer][0, ids.count-1, 0...].asType(.float32)
   let transported = matmul(residual, transport.asType(.float32).T).asType(states[layer].dtype)
   results.append(LayerResult(layer: layer, jacobian: scores(unembed(transported)), direct: scores(unembed(residual.asType(states[layer].dtype)))))
  }
  let response = ProbeResponse(tokenCount: ids.count, forwardDifference: difference, final: scores(full[0,ids.count-1,0...]), layers: results, skipMLP: bypass, neurons: units)
  FileHandle.standardOutput.write(try JSONEncoder().encode(response))
 }
}
