import Foundation
struct OrderRequest:Decodable { let rLens:String;let jppLens:String;let expectedStats:String }
struct OrderTensor:Decodable {
 let dtype:String;let shape:[Int];let data_offsets:[Int]
}
struct OrderPublishedMap:Decodable { let frobenius_norm:Float }
struct OrderPublishedReader:Decodable { let matrices:[String:OrderPublishedMap] }
struct OrderPublished:Decodable { let lenses:[String:OrderPublishedReader] }
struct OrderRow:Codable { let kind:String;let layer:Int;let lane16Norm:Float;let publishedNorm:Float;let originalTolerance:Float;let matches:Bool;let bitExact:Bool }
@main struct NormOrderCheck {
 static func main()throws {
  let req=try JSONDecoder().decode(OrderRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  let expected=try JSONDecoder().decode(OrderPublished.self,from:Data(contentsOf:URL(fileURLWithPath:req.expectedStats)))
  var rows:[OrderRow]=[]
  for (kind,path) in [("r",req.rLens),("jpp",req.jppLens)] {
   let data=try Data(contentsOf:URL(fileURLWithPath:path),options:.mappedIfSafe)
   let length=data.withUnsafeBytes { Int($0.loadUnaligned(as:UInt64.self).littleEndian) }
   let header=try JSONDecoder().decode([String:OrderTensor].self,from:data.subdata(in:8..<(8+length)))
   guard header.count==31 else { throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"Wrong map count"]) }
   for layer in 0..<31 {
    guard let tensor=header["\(kind.uppercased()).\(layer)"],tensor.dtype=="F32",tensor.shape==[2560,2560],tensor.data_offsets.count==2,tensor.data_offsets[1]-tensor.data_offsets[0]==26_214_400,let reference=expected.lenses[kind]?.matrices[String(layer)] else { throw NSError(domain:"norm-order",code:1,userInfo:[NSLocalizedDescriptionKey:"Wrong map layout"]) }
    let start=8+length+tensor.data_offsets[0];let end=8+length+tensor.data_offsets[1]
    guard start>=8+length && end<=data.count else { throw NSError(domain:"norm-order",code:1) }
    let values=data.subdata(in:start..<end)
    let norm=try values.withUnsafeBytes { try normIn16Lanes($0.bindMemory(to:Float.self)) }
    let tolerance=Swift.max(Float(0.0001),reference.frobenius_norm*Float(0.00001))
    rows.append(OrderRow(kind:kind,layer:layer,lane16Norm:norm,publishedNorm:reference.frobenius_norm,originalTolerance:tolerance,matches:Swift.abs(norm-reference.frobenius_norm)<=tolerance,bitExact:norm.bitPattern==reference.frobenius_norm.bitPattern))
   }
  }
  FileHandle.standardOutput.write(try JSONEncoder().encode(rows))
 }
}
