import Foundation
import MLX

struct MapsAuditRequest:Decodable { let rLens:String;let jppLens:String;let expectedStats:String }
struct PublishedMap:Decodable { let dtype:String;let shape:[Int];let max_abs:Float;let frobenius_norm:Float }
struct PublishedReader:Decodable { let matrices:[String:PublishedMap] }
struct PublishedStats:Decodable { let lenses:[String:PublishedReader] }
struct MapAuditResult:Codable { let kind:String;let layer:Int;let maximumAbsolute:Float;let expectedMaximumAbsolute:Float;let frobenius:Float;let expectedFrobenius:Float;let frobeniusTolerance:Float }
@main struct MapsAudit {
 static func main() throws {
  Memory.cacheLimit=512 << 20
  let request=try JSONDecoder().decode(MapsAuditRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  let expected=try JSONDecoder().decode(PublishedStats.self,from:Data(contentsOf:URL(fileURLWithPath:request.expectedStats)))
  var results:[MapAuditResult]=[]
  for (kind,path) in [("r",request.rLens),("jpp",request.jppLens)] {
   let maps=try MLX.loadArrays(url:URL(fileURLWithPath:path))
   guard maps.count==31,let published=expected.lenses[kind] else { throw failure("FAIL: map count or expected stats missing") }
   for layer in 0..<31 {
    guard let map=maps["\(kind.uppercased()).\(layer)"],let reference=published.matrices[String(layer)],map.dtype == .float32,map.shape==[2560,2560],reference.dtype=="torch.float32",reference.shape==[2560,2560] else { throw failure("FAIL: map shape or dtype mismatch") }
    guard all(isFinite(map)).item(Bool.self) else { throw failure("FAIL: nonfinite map") }
    let maximum=max(abs(map)).item(Float.self)
    let frobenius=sqrt(sum(map*map)).item(Float.self)
    let tolerance=Swift.max(Float(0.0001),reference.frobenius_norm*Float(0.00001))
    var cpuSquared:Double=0
    for value in map.asArray(Float.self) { let d=Double(value);cpuSquared+=d*d }
    let cpuNorm=Foundation.sqrt(cpuSquared)
    guard maximum==reference.max_abs,Swift.abs(frobenius-reference.frobenius_norm)<=tolerance else { throw failure("FAIL: published map statistics mismatch kind=\(kind) layer=\(layer) max=\(maximum) expectedMax=\(reference.max_abs) frobenius=\(frobenius) expectedFrobenius=\(reference.frobenius_norm) tolerance=\(tolerance) cpu64Norm=\(cpuNorm)") }
    results.append(MapAuditResult(kind:kind,layer:layer,maximumAbsolute:maximum,expectedMaximumAbsolute:reference.max_abs,frobenius:frobenius,expectedFrobenius:reference.frobenius_norm,frobeniusTolerance:tolerance))
   }
  }
  FileHandle.standardOutput.write(try JSONEncoder().encode(results))
 }
}
