import Foundation
import MLX
import MLXLMCommon
import Tokenizers

struct FeatureCase:Decodable { let id:String;let prompt:String }
struct FeatureRequest:Decodable { let model:String;let adapter:String;let cases:[FeatureCase];let output:String;let cacheBytes:Int }
struct FeatureRecord:Codable { let index:Int;let caseID:String;let inputTokens:Int;let sourceDType:String;let featureNorm:Float;let milliseconds:Double }
@main struct FeatureExport {
 static func main() async throws {
  let request=try JSONDecoder().decode(FeatureRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  guard (1...1024).contains(request.cases.count),Set(request.cases.map(\.id)).count==request.cases.count,request.cases.allSatisfy({ !$0.id.isEmpty && !$0.prompt.isEmpty }),request.output.hasPrefix("/"),request.output.hasSuffix(".safetensors"),(0...(2<<30)).contains(request.cacheBytes) else { throw failure("Invalid feature-export request") }
  guard !FileManager.default.fileExists(atPath:request.output) else { throw failure("Feature output already exists") }
  Memory.cacheLimit=request.cacheBytes
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  Memory.clearCache()
  var features:[MLXArray]=[]
  for (index,item) in request.cases.enumerated() {
   let pair=try autoreleasepool { ()throws->(MLXArray,FeatureRecord) in
    let ids=tokenizer.encode(text:item.prompt);guard (1...1024).contains(ids.count) else { throw failure("Feature input outside bounded token scope") }
    let started=DispatchTime.now().uptimeNanoseconds
    let cache=model.newCache(parameters:nil)
    let hidden=model.languageModel.model(MLXArray(ids).reshaped(1,ids.count),cache:cache.map { Optional($0) })
    let vector=try noopFeature(hidden)
    let elapsed=Double(DispatchTime.now().uptimeNanoseconds-started)/1_000_000
    return (vector,FeatureRecord(index:index,caseID:item.id,inputTokens:ids.count,sourceDType:String(describing:hidden.dtype),featureNorm:sqrt(sum(vector*vector)).item(Float.self),milliseconds:elapsed))
   }
   features.append(pair.0)
   var data=try JSONEncoder().encode(pair.1);data.append(0x0a);FileHandle.standardOutput.write(data)
  }
  let output=URL(fileURLWithPath:request.output)
  let temporary=output.deletingLastPathComponent().appendingPathComponent(".features-\(UUID().uuidString).safetensors")
  defer { try? FileManager.default.removeItem(at:temporary) }
  let rowData=try JSONEncoder().encode(request.cases.map(\.id))
  try MLX.save(arrays:["features":stacked(features)],metadata:["row_ids":String(decoding:rowData,as:UTF8.self),"feature":"native_final_RMSNorm_output_then_unit_L2","backbone_adapter":request.adapter],url:temporary)
  try FileManager.default.linkItem(at:temporary,to:output)
 }
}
