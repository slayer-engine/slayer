import Foundation
import MLX
import MLXNN
import MLXLMCommon
import Tokenizers

struct RJPPRequest:Decodable {
 let model:String
 let adapter:String?
 let rLens:String
 let jppLens:String
 let rawGain:String
 let prompt:String
 let layers:[Int]
 let continuationTokens:[Int]
 let excludedTokenIDs:[Int]
 let targetTokenIDs:[Int]
}
struct ReaderToken:Codable { let id:Int;let text:String;let logit:Float }
struct ReaderScores:Codable { let rawNextToken:Int;let raw:[ReaderToken];let semanticFiltered:[ReaderToken];let targets:[ReaderToken] }
struct ReaderLayer:Codable { let layer:Int;let residualDType:String;let direct:ReaderScores;let r:ReaderScores;let jpp:ReaderScores }
struct RJPPResponse:Codable {
 let tokenCount:Int
 let nativeCapturedForwardDifference:Float
 let nativeNextToken:Int
 let rePrefillNextToken:Int
 let nativeFinal:[ReaderToken]
 let rePrefillNativeFinal:[ReaderToken]
 let cachedVsRePrefillMaximumDifference:Float
 let cachedVsRePrefillNextTokenSame:Bool
 let continuationTokens:[Int]
 let captureMode:String
 let fp32Final:ReaderScores
 let layers:[ReaderLayer]
 let readoutPrecision:String
 let epsilon:Float
 let rawGainDType:String
 let headDType:String
 let adapter:String?
 let semanticExcludedCount:Int
}
@main struct NativeRJPPBackend {
 static func main() async throws {
  let request=try JSONDecoder().decode(RJPPRequest.self,from:FileHandle.standardInput.readDataToEndOfFile())
  guard request.continuationTokens.count<=192,request.continuationTokens.allSatisfy({ (0..<248320).contains($0) }), !request.layers.isEmpty,Set(request.layers).count==request.layers.count,request.layers.allSatisfy({ (0..<31).contains($0) }),
   Set(request.excludedTokenIDs).count==request.excludedTokenIDs.count,request.excludedTokenIDs.allSatisfy({ (0..<248320).contains($0) }),
   Set(request.targetTokenIDs).count==request.targetTokenIDs.count,request.targetTokenIDs.count<=32,request.targetTokenIDs.allSatisfy({ (0..<248320).contains($0) }) else { throw failure("Invalid R/J++ request") }
  Memory.cacheLimit=512 << 20
  let model=try loadProbeModel(model:request.model,adapter:request.adapter)
  guard model.languageModel.lmHead == nil else { throw failure("Expected tied embedding head") }
  let gainFile=try MLX.loadArrays(url:URL(fileURLWithPath:request.rawGain))
  guard let rawGain=gainFile["raw_gain"],rawGain.shape==[2560],rawGain.dtype == .bfloat16 else { throw failure("Expected original BF16 raw gain") }
  let head=model.languageModel.model.embedTokens.weight.asType(.float32)
  let epsilon=model.languageModel.configuration.rmsNormEps
  eval(head)
  let r=try MLX.loadArrays(url:URL(fileURLWithPath:request.rLens))
  let jpp=try MLX.loadArrays(url:URL(fileURLWithPath:request.jppLens))
  guard r.count==31,jpp.count==31 else { throw failure("Expected31mapsperreader") }
  let tokenizer=try await AutoTokenizer.from(modelFolder:URL(fileURLWithPath:request.model))
  let baseIDs=tokenizer.encode(text:request.prompt)
  let ids=baseIDs+request.continuationTokens
  guard !baseIDs.isEmpty,(1...1024).contains(ids.count) else { throw failure("Prompt plus prefix must contain1to1024tokens") }
  let captureCache=model.newCache(parameters:nil)
  let ordinaryCache=model.newCache(parameters:nil)
  let initial=MLXArray(baseIDs).reshaped(1,baseIDs.count)
  var states=model.languageModel.model.capture(initial,cache:captureCache.map { Optional($0) })
  var ordinary=model(initial,cache:ordinaryCache)
  for token in request.continuationTokens {
   let input=MLXArray([token]).reshaped(1,1)
   states=model.languageModel.model.capture(input,cache:captureCache.map { Optional($0) })
   ordinary=model(input,cache:ordinaryCache)
  }
  let reconstructed=model.languageModel.model.embedTokens.asLinear(model.languageModel.model.norm(states[31]))
  let difference=max(abs(ordinary.asType(.float32)-reconstructed.asType(.float32))).item(Float.self)
  guard difference==0 else { throw failure("Cached captured forward differs from matched ordinary cached forward") }
  let cachedFinal=ordinary[0,ordinary.dim(1)-1,0...]
  let rePrefill=model(MLXArray(ids).reshaped(1,ids.count),cache:model.newCache(parameters:nil))
  let rePrefillFinal=rePrefill[0,ids.count-1,0...]
  let executionDifference=max(abs(cachedFinal.asType(.float32)-rePrefillFinal.asType(.float32))).item(Float.self)
  let executionNextSame=argMax(cachedFinal).item(Int32.self)==argMax(rePrefillFinal).item(Int32.self)
  let excluded=Set(request.excludedTokenIDs)
  let semanticMask=MLXArray((0..<248320).map { excluded.contains($0) ? -Float.infinity : Float(0) })
  func top(_ values:MLXArray)->[ReaderToken] {
   let v=values.reshaped(-1).asType(.float32)
   return argSort(-v)[0..<10].asArray(Int32.self).map { n in ReaderToken(id:Int(n),text:tokenizer.decode(tokens:[Int(n)]),logit:v[Int(n)].item(Float.self)) }
  }
  func scores(_ logits:MLXArray)throws->ReaderScores {
   guard logits.shape==[248320],logits.dtype == .float32,all(isFinite(logits)).item(Bool.self) else { throw failure("Nonfinite or incompatible FP32 readout") }
   let targets=request.targetTokenIDs.map { n in ReaderToken(id:n,text:tokenizer.decode(tokens:[n]),logit:logits[n].item(Float.self)) }
   return ReaderScores(rawNextToken:Int(argMax(logits).item(Int32.self)),raw:top(logits),semanticFiltered:top(logits+semanticMask),targets:targets)
  }
  let finalResidual=states[31][0,states[31].dim(1)-1,0...]
  let final=try scores(readoutFP32(residual:finalResidual,transport:nil,rawGain:rawGain,head:head,epsilon:epsilon))
  var results:[ReaderLayer]=[]
  for layer in request.layers {
   guard let rMap=r["R.\(layer)"],let jppMap=jpp["JPP.\(layer)"] else { throw failure("Missing map layer") }
   let residual=states[layer][0,states[layer].dim(1)-1,0...]
   results.append(ReaderLayer(layer:layer,residualDType:String(describing:residual.dtype),
    direct:try scores(readoutFP32(residual:residual,transport:nil,rawGain:rawGain,head:head,epsilon:epsilon)),
    r:try scores(readoutFP32(residual:residual,transport:rMap,rawGain:rawGain,head:head,epsilon:epsilon)),
    jpp:try scores(readoutFP32(residual:residual,transport:jppMap,rawGain:rawGain,head:head,epsilon:epsilon))))
  }
  let response=RJPPResponse(tokenCount:ids.count,nativeCapturedForwardDifference:difference,nativeNextToken:Int(argMax(cachedFinal).item(Int32.self)),rePrefillNextToken:Int(argMax(rePrefillFinal).item(Int32.self)),nativeFinal:top(cachedFinal),rePrefillNativeFinal:top(rePrefillFinal),cachedVsRePrefillMaximumDifference:executionDifference,cachedVsRePrefillNextTokenSame:executionNextSame,continuationTokens:request.continuationTokens,captureMode:"Prompt prefill then teacher-forced token prefix, captured and ordinary caches independently replayed in lockstep; lens inputs are the matched cached raw block states",fp32Final:final,layers:results,readoutPrecision:"FP32 transport, raw offset-one RMS gain, normalization and tied head; distinct from native mixed/BF16 generation",epsilon:epsilon,rawGainDType:String(describing:rawGain.dtype),headDType:String(describing:head.dtype),adapter:request.adapter,semanticExcludedCount:excluded.count)
  FileHandle.standardOutput.write(try JSONEncoder().encode(response))
 }
}
