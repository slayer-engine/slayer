import Foundation
import MLX
func checkFullHead(_ value:Bool,_ message:String)throws { if !value { throw failure("FAIL: "+message) } }
@main struct FullHeadAudit {
 static func main()throws {
  try Stream.withNewDefaultStream(device:.cpu) {
   let raw:[Float]=[0.9989,-0.031,0.513,1.0001,0.127,-0.933,0.767,0.211,-0.999,0.501,0.017,0.623]
   let weight=MLXArray(raw).reshaped(3,4)
   let hidden=MLXArray([Float(0.7711),-0.513,0.199,0.917,0.61,0.103,-0.552,0.87]).reshaped(1,2,4)
   let projection=try FullHeadProjection(weight:weight)
   let output=try projection.apply(hidden,mode:.cached)
   try checkFullHead(output.shape==[1,2,3],"All vocabulary rows retained")
   let expected=(0..<2).flatMap { t in (0..<3).map { k in (0..<4).reduce(Float(0)) { sum,j in sum+hidden[0,t,j].item(Float.self)*raw[k*4+j] } } }
   let actual=output.asArray(Float.self)
   try checkFullHead(zip(actual,expected).allSatisfy { abs($0-$1)<=0.000001 },"Independent full-vocabulary linear product")
   let normal=try projection.apply(hidden,mode:.full)
   try checkFullHead(output.dtype==normal.dtype && max(abs(output-normal)).item(Float.self)==0,"Original versus cached full projection")
   try checkFullHead(weight.asArray(Float.self)==raw,"Input embedding unchanged")
   var refused=0
   do { _=try FullHeadProjection(weight:MLXArray.ones([2,3,4])) } catch { refused += 1 }
   do { _=try projection.apply(MLXArray.ones([1,2,5]),mode:.cached) } catch { refused += 1 }
   try checkFullHead(refused==2,"Invalid matrix and hidden widths refused")
   print("PASS: independent full output, exact cached parity, embedding custody and shape refusals")
  }
 }
}
