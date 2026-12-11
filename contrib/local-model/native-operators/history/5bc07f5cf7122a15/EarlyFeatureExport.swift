import Foundation
import CryptoKit
import MLX
import MLXLMCommon
import Tokenizers

struct EarlyCase:Decodable { let id:String;let prompt:String }
struct EarlyRequest:Decodable {
 let model:String;let adapter:String;let cases:[EarlyCase];let cacheBytes:Int;let output:String
 let layers:[Int];let permutations:[[Int]];let expectedFinalFeatures:[String];let lens:String;let lensSHA256:String
}
struct EarlyRecord:Encodable { let index:Int;let caseID:String;let finalFeatureSHA256:String;let featureSHA256:[String:String];let featureNorms:[String:Float];let milliseconds:Double }
func earlyHash(_ data:Data)->String { SHA256.hash(data:data).map { String(format:"%02x",$0) }.joined() }
func earlyFeatureHash(_ vector:MLXArray)->String { vector.asArray(Float.self).withUnsafeBytes { earlyHash(Data($0)) } }
func validateEarlyRequest(_ request:EarlyRequest)throws {
 guard request.model.hasPrefix("/"),request.adapter.hasPrefix("/"),request.output.hasPrefix("/"),request.lens.hasPrefix("/"),
  request.layers==[7,15,23],request.cases.count==784,request.expectedFinalFeatures.count==784,
  request.expectedFinalFeatures.allSatisfy({ $0.count==64 && $0.allSatisfy({ $0.isHexDigit }) }),
  Set(request.cases.map(\.id)).count==784,request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty }),
  request.permutations.count==3,request.permutations.allSatisfy({ $0.sorted()==Array(0..<2560) }),
  (0...(2<<30)).contains(request.cacheBytes) else { throw failure("Invalid earlier-feature request") }
 guard !FileManager.default.fileExists(atPath:request.output) else { throw failure("Earlier-feature output already exists") }
 guard earlyHash(try Data(contentsOf:URL(fileURLWithPath:request.lens)))==request.lensSHA256 else { throw failure("Earlier-feature lens hash mismatch") }
}
@main struct EarlyFeatureExport {
 static func main()async throws {
  let request=try JSONDecoder().decode(EarlyRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  try validateEarlyRequest(request);Memory.cacheLimit=request.cacheBytes
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  let lens=try MLX.loadArrays(url:URL(fileURLWithPath:request.lens))
  let matrices=try request.layers.map { layer->MLXArray in
   guard let matrix=lens["J.\(layer)"],matrix.dtype == .float16,matrix.shape==[2560,2560],all(isFinite(matrix)).item(Bool.self) else { throw failure("Invalid earlier original-J matrix") }
   return matrix
  }
  let keys=request.layers.flatMap { layer in ["direct","jacobian","permutedJacobian"].map { "layer-\(layer)-\($0)" } }
  var features=Dictionary(uniqueKeysWithValues:keys.map { ($0,[MLXArray]()) })
  Memory.clearCache()
  for (index,item) in request.cases.enumerated() {
   let result=try autoreleasepool { ()throws->([String:MLXArray],EarlyRecord) in
    let started=DispatchTime.now().uptimeNanoseconds
    let ids=tokenizer.encode(text:item.prompt);guard (1...1024).contains(ids.count) else { throw failure("Earlier-feature token scope exceeded") }
    let cache=model.newCache(parameters:nil)
    let captured=model.languageModel.model.capture(MLXArray(ids).reshaped(1,ids.count),cache:cache.map { Optional($0) })
    guard captured.count==32 else { throw failure("Wrong captured layer count") }
    let final=try noopFeature(model.languageModel.model.norm(captured[31]))
    let finalHash=earlyFeatureHash(final)
    guard finalHash==request.expectedFinalFeatures[index] else { throw failure("Captured final feature differs at row \(index)") }
    var vectors:[String:MLXArray]=[:];var norms:[String:Float]=[:];var hashes:[String:String]=[:]
    for (offset,layer) in request.layers.enumerated() {
     let raw=captured[layer][0,captured[layer].dim(1)-1,0...].asType(.float32)
     let transported=try transportTaskResidual(raw,matrix:matrices[offset],permutation:nil)
     let permuted=try transportTaskResidual(raw,matrix:matrices[offset],permutation:request.permutations[offset])
     for (mode,state) in [("direct",raw),("jacobian",transported),("permutedJacobian",permuted)] {
      let key="layer-\(layer)-\(mode)"
      let vector=try noopFeature(model.languageModel.model.norm(state.reshaped(1,1,2560)))
      let norm=sqrt(sum(vector*vector)).item(Float.self)
      guard abs(norm-1)<=0.000002 else { throw failure("Earlier feature is not unit length") }
      vectors[key]=vector;norms[key]=norm;hashes[key]=earlyFeatureHash(vector)
     }
    }
    let record=EarlyRecord(index:index,caseID:item.id,finalFeatureSHA256:finalHash,featureSHA256:hashes,featureNorms:norms,milliseconds:Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000)
    return (vectors,record)
   }
   for key in keys { features[key]!.append(result.0[key]!) }
   var data=try JSONEncoder().encode(result.1);data.append(0x0a);FileHandle.standardOutput.write(data)
  }
  try FileManager.default.createDirectory(atPath:request.output,withIntermediateDirectories:false)
  let rows=String(decoding:try JSONEncoder().encode(request.cases.map(\.id)),as:UTF8.self)
  for key in keys {
   let url=URL(fileURLWithPath:request.output).appendingPathComponent(key+".safetensors")
   try MLX.save(arrays:["features":stacked(features[key]!)],metadata:["row_ids":rows,"feature":"source_layer_"+key+"_native_finalNorm_then_unit_L2","backbone_adapter":request.adapter],url:url)
  }
 }
}
