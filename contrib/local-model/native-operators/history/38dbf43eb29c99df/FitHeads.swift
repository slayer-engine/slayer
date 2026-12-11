import Foundation
import Accelerate
import MLX

struct FitHeadRequest:Decodable {
 let features:String;let trainingLabels:String;let expectedRowIDs:[String];let regularization:[Double];let controlOrder:[Int];let output:String
}
struct HeadTrainingLabel:Decodable { let id:String;let no_op:Bool }
struct FittedHead:Codable {
 let id:String;let kind:String;let regularization:Double;let modelFile:String;let trainMeanSquaredError:Double
 let normalEquationResidual:Double;let scoreRows:[Double];let learnedParameterCount:Int
}
func headFitError(_ message:String)->NSError { NSError(domain:"slayer-noop-fit",code:1,userInfo:[NSLocalizedDescriptionKey:message]) }
@main struct FitHeads {
 static func main()throws {
  let req=try JSONDecoder().decode(FitHeadRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  guard req.regularization==[0.01,0.1,1.0,10.0],req.output.hasPrefix("/"),!FileManager.default.fileExists(atPath:req.output) else { throw headFitError("Invalid or previously used fit output") }
  let training=try JSONDecoder().decode([HeadTrainingLabel].self,from:Data(contentsOf:URL(fileURLWithPath:req.trainingLabels)))
  let (arrays,metadata)=try MLX.loadArraysAndMetadata(url:URL(fileURLWithPath:req.features),stream:.cpu)
  guard arrays.count==1,let tensor=arrays["features"],tensor.dtype == .float32,tensor.ndim==2,tensor.dim(1)==2560,tensor.dim(0)==req.expectedRowIDs.count,training.count<tensor.dim(0),
   req.controlOrder.sorted()==Array(0..<training.count),let rowText=metadata["row_ids"],Array(req.expectedRowIDs.prefix(training.count))==training.map(\.id) else { throw headFitError("Feature or label shape/order mismatch") }
  let rowIDs=try JSONDecoder().decode([String].self,from:Data(rowText.utf8));guard rowIDs==req.expectedRowIDs else { throw headFitError("Feature row identities differ") }
  let rows=tensor.dim(0);let columns=2560;let trainRows=training.count
  let all=tensor.asArray(Float.self).map(Double.init);guard all.allSatisfy({ $0.isFinite }) else { throw headFitError("Nonfinite features") }
  let train=Array(all.prefix(trainRows*columns));let labels=training.map { $0.no_op ? Double(1) : Double(-1) }
  try FileManager.default.createDirectory(atPath:req.output,withIntermediateDirectories:false)
  var plans=req.regularization.map { ("ridge-"+String($0).replacingOccurrences(of:".",with:"p"),"correct-labels",$0,labels) }
  plans.append(("shuffled-label-control","shuffled-labels",Double(1),req.controlOrder.map { labels[$0] }))
  var results:[FittedHead]=[]
  for (id,kind,lambda,y) in plans {
   let fit=try fitRidge(features:train,labels:y,rows:trainRows,columns:columns,lambda:lambda)
   guard fit.normalEquationResidual<=0.00000001 else { throw headFitError("Ridge normal equation residual exceeds fixed tolerance") }
   let weights=fit.weights.map(Float.init);let bias=Float(fit.bias)
   guard weights.allSatisfy({ $0.isFinite }),bias.isFinite else { throw headFitError("Head cannot be represented in Float32") }
   var scores=Array(repeating:Double(bias),count:rows)
   let exported=weights.map(Double.init)
   all.withUnsafeBufferPointer { x in
    exported.withUnsafeBufferPointer { w in
     scores.withUnsafeMutableBufferPointer { s in cblas_dgemv(CblasRowMajor,CblasNoTrans,Int32(rows),Int32(columns),1,x.baseAddress!,Int32(columns),w.baseAddress!,1,1,s.baseAddress!,1) }
    }
   }
   guard scores.allSatisfy({ $0.isFinite }) else { throw headFitError("Nonfinite exported-head score") }
   var squaredError:Double=0
   for i in 0..<trainRows { let difference:Double=scores[i]-y[i];squaredError += difference*difference }
   let mse:Double=squaredError/Double(trainRows)
   let model=URL(fileURLWithPath:req.output).appendingPathComponent(id+".safetensors")
   guard !FileManager.default.fileExists(atPath:model.path) else { throw headFitError("Head output already exists") }
   let temporary=model.deletingLastPathComponent().appendingPathComponent(".fit-\(UUID().uuidString).safetensors")
   try MLX.save(arrays:["slayer_router.weight":MLXArray(weights),"slayer_router.bias":MLXArray([bias])],metadata:["architecture":"slayer_noop_linear_head_v1_uncalibrated","feature":"source_layer_native_finalNorm_then_unit_L2","regularization":String(lambda),"kind":kind],url:temporary,stream:.cpu)
   do { try FileManager.default.linkItem(at:temporary,to:model);try FileManager.default.removeItem(at:temporary) }
   catch { try? FileManager.default.removeItem(at:temporary);throw error }
   results.append(FittedHead(id:id,kind:kind,regularization:lambda,modelFile:model.path,trainMeanSquaredError:mse,normalEquationResidual:fit.normalEquationResidual,scoreRows:scores,learnedParameterCount:columns+1))
  }
  FileHandle.standardOutput.write(try JSONEncoder().encode(results))
 }
}
