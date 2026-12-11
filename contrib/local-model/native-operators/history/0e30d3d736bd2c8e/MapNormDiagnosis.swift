import Foundation
import MLX

struct MapNormRequest:Decodable { let rLens:String;let jppLens:String;let expectedStats:String }
struct PublishedMapNorm:Decodable { let max_abs:Float;let frobenius_norm:Float }
struct PublishedNormReader:Decodable { let matrices:[String:PublishedMapNorm] }
struct PublishedNormStats:Decodable { let lenses:[String:PublishedNormReader] }
struct MapNormResult:Codable {
 let kind:String;let layer:Int;let gpuMaximum:Float;let publishedMaximum:Float
 let gpuNorm:Float;let cpu64Norm:Double;let sequentialCPU32Norm:Float;let publishedNorm:Float;let originalTolerance:Float
}
@main struct MapNormDiagnosis {
 static func main() throws {
  Memory.cacheLimit=512 << 20
  let request=try JSONDecoder().decode(MapNormRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  let expected=try JSONDecoder().decode(PublishedNormStats.self,from:Data(contentsOf:URL(fileURLWithPath:request.expectedStats)))
  var results:[MapNormResult]=[]
  for (kind,path) in [("r",request.rLens),("jpp",request.jppLens)] {
   let maps=try MLX.loadArrays(url:URL(fileURLWithPath:path))
   guard maps.count==31,let published=expected.lenses[kind] else { throw failure("Missing map diagnostics data") }
   for layer in 0..<31 {
    guard let map=maps["\(kind.uppercased()).\(layer)"],let reference=published.matrices[String(layer)],map.dtype == .float32,map.shape==[2560,2560],all(isFinite(map)).item(Bool.self) else { throw failure("Invalid diagnostic map") }
    let gpuMaximum=max(abs(map)).item(Float.self)
    let gpuNorm=sqrt(sum(map*map)).item(Float.self)
    var cpu64:Double=0;var cpu32:Float=0
    for value in map.asArray(Float.self) {
     let d=Double(value);cpu64+=d*d
     let square:Float=value*value;cpu32=cpu32+square
    }
    results.append(MapNormResult(kind:kind,layer:layer,gpuMaximum:gpuMaximum,publishedMaximum:reference.max_abs,gpuNorm:gpuNorm,cpu64Norm:Foundation.sqrt(cpu64),sequentialCPU32Norm:sqrtf(cpu32),publishedNorm:reference.frobenius_norm,originalTolerance:Swift.max(Float(0.0001),reference.frobenius_norm*Float(0.00001))))
   }
  }
  FileHandle.standardOutput.write(try JSONEncoder().encode(results))
 }
}
