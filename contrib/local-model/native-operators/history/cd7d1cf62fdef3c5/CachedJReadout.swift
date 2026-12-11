import Foundation
import CryptoKit
import MLX

struct JCase:Decodable { let id:String;let activation:String;let response:String;let opening:Bool;let expectedNoop:Bool? }
struct FeatureCalibration:Decodable { let id:String;let featureSHA256:String;let taskScore:Float }
struct CachedJRequest:Decodable {
 let model:String;let lens:String;let head:String;let cacheBytes:Int;let lensSHA256:String;let headSHA256:String
 let cases:[JCase];let permutations:[[Int]];let calibrations:[FeatureCalibration]
}
struct SavedTarget:Decodable { let id:Int;let cached:Float }
struct SavedLayer:Decodable { let layer:Int;let sourceDType:String }
struct SavedResponse:Decodable {
 let caseID:String;let cachedNextToken:Int;let continuationTokens:[Int];let targets:[SavedTarget];let states:[SavedLayer]
 let providedPrefixWasGreedy:Bool;let capturedCachedForwardDifference:Float;let stepForwardDifferences:[Float]
}
struct CachedTarget:Codable { let id:Int;let logit:Float }
struct TaskReadout:Codable { let targetLogitsOnly:[CachedTarget];let taskScore:Float?;let routeToNoop:Bool? }
struct FinalCalibration:Codable {
 let id:String;let cachedNextToken:Int;let offlineNextToken:Int;let maximumTargetError:Float;let selectedTargetMaximumError:Float
 let featureSHA256:String;let taskScore:Float?;let expectedNoop:Bool?
}
struct CalibrationHeader:Encodable { let recordType:String;let cases:[FinalCalibration];let lensSHA256:String;let headSHA256:String }
struct LayerReadout:Encodable { let recordType:String;let id:String;let layer:Int;let expectedNoop:Bool?;let direct:TaskReadout;let jacobian:TaskReadout;let permutedJacobian:TaskReadout }
struct PreparedJCase { let item:JCase;let saved:SavedResponse;let states:[MLXArray];let dtype:[DType];let rows:MLXArray }
func cachedJHash(_ data:Data)->String { SHA256.hash(data:data).map { String(format:"%02x",$0) }.joined() }
func emitCachedJ<T:Encodable>(_ value:T)throws { var d=try JSONEncoder().encode(value);d.append(0x0a);FileHandle.standardOutput.write(d) }
@main struct CachedJReadout {
 static func main()throws {
  let req=try JSONDecoder().decode(CachedJRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  guard req.model.hasPrefix("/"),req.lens.hasPrefix("/"),req.head.hasPrefix("/"),req.cases.count==13,
   Set(req.cases.map(\.id)).count==13,req.cases.filter(\.opening).count==11,req.cases.allSatisfy({ !$0.id.isEmpty && $0.activation.hasPrefix("/") && $0.response.hasPrefix("/") && $0.opening==($0.expectedNoop != nil) }),
   req.permutations.count==31,req.permutations.allSatisfy({ $0.sorted()==Array(0..<2560) }),req.calibrations.count==4,
   Set(req.calibrations.map(\.id)).count==4,(0...(2<<30)).contains(req.cacheBytes) else { throw failure("Invalid cached original-J diagnostic request") }
  guard cachedJHash(try Data(contentsOf:URL(fileURLWithPath:req.lens)))==req.lensSHA256,
   cachedJHash(try Data(contentsOf:URL(fileURLWithPath:req.head)))==req.headSHA256 else { throw failure("Cached original-J input hash changed") }
  Memory.cacheLimit=req.cacheBytes
  let model=try loadProbeModel(model:req.model,adapter:nil)
  guard model.languageModel.lmHead==nil else { throw failure("Cached J diagnostic requires tied original embeddings") }
  let head=try MLX.loadArrays(url:URL(fileURLWithPath:req.head))
  guard Set(head.keys)==Set(["slayer_router.weight","slayer_router.bias","slayer_router.threshold"]),let weight=head["slayer_router.weight"],let bias=head["slayer_router.bias"],let thresholdArray=head["slayer_router.threshold"],
   weight.dtype == .float32,bias.dtype == .float32,thresholdArray.dtype == .float32,weight.shape==[2560],bias.shape==[1],thresholdArray.shape==[1] else { throw failure("Invalid frozen task readout") }
  let threshold=thresholdArray.item(Float.self);guard threshold.isFinite else { throw failure("Nonfinite task threshold") }
  func inspect(_ raw:MLXArray,dtype:DType,item:JCase,targets:[SavedTarget],rows:MLXArray)throws->TaskReadout {
   let normalized=model.languageModel.model.norm(raw.asType(dtype).reshaped(1,1,2560))
   let values=matmul(normalized.reshaped(2560).asType(.float32),rows.T).asArray(Float.self)
   guard values.allSatisfy({ $0.isFinite }) else { throw failure("Nonfinite target diagnostic") }
   let score=item.opening ? try linearNoopScore(feature:noopFeature(normalized),weight:weight,bias:bias) : nil
   let route=try score.map { try routeToNoop(score:$0,threshold:threshold) }
   return TaskReadout(targetLogitsOnly:zip(targets,values).map { CachedTarget(id:$0.0.id,logit:$0.1) },taskScore:score,routeToNoop:route)
  }
  var prepared:[PreparedJCase]=[];var calibrations:[FinalCalibration]=[]
  for item in req.cases {
   let saved=try JSONDecoder().decode(SavedResponse.self,from:Data(contentsOf:URL(fileURLWithPath:item.response)))
   guard saved.caseID==item.id,saved.states.map(\.layer)==Array(0..<32),saved.providedPrefixWasGreedy,saved.capturedCachedForwardDifference==0,
    saved.stepForwardDifferences.allSatisfy({ $0==0 }),item.opening==saved.continuationTokens.isEmpty,saved.targets.count==5,
    Set(saved.targets.map(\.id)).count==5,saved.targets.allSatisfy({ (0..<248320).contains($0.id) && $0.cached.isFinite }) else { throw failure("Unverified cached activation source") }
   let (arrays,metadata)=try MLX.loadArraysAndMetadata(url:URL(fileURLWithPath:item.activation))
   guard arrays.count==32,metadata["case_id"]==item.id else { throw failure("Cached activation identity differs") }
   let states=try (0..<32).map { layer->MLXArray in
    guard let h=arrays["activation.\(layer)"],h.dtype == .float32,h.shape==[2560],all(isFinite(h)).item(Bool.self) else { throw failure("Invalid cached activation payload") }
    return h
   }
   let dtypes=try saved.states.map { x->DType in
    if x.sourceDType=="float32" { return .float32 };if x.sourceDType=="bfloat16" { return .bfloat16 };throw failure("Unsupported original cached dtype")
   }
   let normalized=model.languageModel.model.norm(states[31].asType(dtypes[31]).reshaped(1,1,2560))
   let logits=model.languageModel.model.embedTokens.asLinear(normalized)[0,0,0...]
   let next=Int(argMax(logits).item(Int32.self))
   let error=saved.targets.map { abs(logits[$0.id].item(Float.self)-$0.cached) }.max()!
   guard next==saved.cachedNextToken,error<=0.0001 else { throw failure("Offline final cached calibration failed for \(item.id): next \(next) expected \(saved.cachedNextToken), target error \(error)") }
   let unit=try noopFeature(normalized);let featureHash=unit.asArray(Float.self).withUnsafeBytes { cachedJHash(Data($0)) }
   let taskScore=item.opening ? try linearNoopScore(feature:unit,weight:weight,bias:bias) : nil
   if let expected=req.calibrations.first(where:{ $0.id==item.id }) {
    guard item.opening,featureHash==expected.featureSHA256,let taskScore,abs(taskScore-expected.taskScore)<=0.00001 else { throw failure("Final native task feature or score differs from frozen export") }
   }
   let rows=model.languageModel.model.embedTokens.weight.take(MLXArray(saved.targets.map { Int32($0.id) }),axis:0).asType(.float32)
   let selected=try inspect(states[31],dtype:dtypes[31],item:item,targets:saved.targets,rows:rows)
   let selectedError=zip(selected.targetLogitsOnly,saved.targets).map { abs($0.0.logit-$0.1.cached) }.max()!
   guard selectedError<=0.0001 else { throw failure("Selected-target diagnostic differs from saved final readout") }
   calibrations.append(FinalCalibration(id:item.id,cachedNextToken:saved.cachedNextToken,offlineNextToken:next,maximumTargetError:error,selectedTargetMaximumError:selectedError,featureSHA256:featureHash,taskScore:taskScore,expectedNoop:item.expectedNoop))
   prepared.append(PreparedJCase(item:item,saved:saved,states:states,dtype:dtypes,rows:rows))
  }
  guard req.calibrations.allSatisfy({ c in prepared.contains(where:{ $0.item.id==c.id && $0.item.opening }) }) else { throw failure("Unknown feature calibration case") }
  try emitCachedJ(CalibrationHeader(recordType:"final-calibration",cases:calibrations,lensSHA256:req.lensSHA256,headSHA256:req.headSHA256))
  let lens=try MLX.loadArrays(url:URL(fileURLWithPath:req.lens))
  guard Set(lens.keys)==Set((0..<31).map { "J.\($0)" }) else { throw failure("Unexpected original J matrix keys") }
  for layer in 0..<31 {
   guard let matrix=lens["J.\(layer)"],matrix.dtype == .float16,matrix.shape==[2560,2560],all(isFinite(matrix)).item(Bool.self) else { throw failure("Invalid original J matrix") }
   for c in prepared {
    let raw=c.states[layer]
    let j=try transportTaskResidual(raw,matrix:matrix,permutation:nil)
    let control=try transportTaskResidual(raw,matrix:matrix,permutation:req.permutations[layer])
    let direct=try inspect(raw,dtype:c.dtype[layer],item:c.item,targets:c.saved.targets,rows:c.rows)
    let jScore=try inspect(j,dtype:c.dtype[layer],item:c.item,targets:c.saved.targets,rows:c.rows)
    let controlScore=try inspect(control,dtype:c.dtype[layer],item:c.item,targets:c.saved.targets,rows:c.rows)
    try emitCachedJ(LayerReadout(recordType:"layer-readout",id:c.item.id,layer:layer,expectedNoop:c.item.expectedNoop,direct:direct,jacobian:jScore,permutedJacobian:controlScore))
   }
  }
 }
}
