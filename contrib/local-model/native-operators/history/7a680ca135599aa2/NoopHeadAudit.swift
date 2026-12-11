import Foundation
import MLX

func requireHead(_ value:Bool,_ message:String) { if !value { fatalError("FAIL: "+message) } }
@main struct NoopHeadAudit {
 static func main()throws {
  var raw=Array(repeating:Float(0),count:2560);raw[0]=3;raw[1]=4
  var weights=Array(repeating:Float(0),count:2560);weights[0]=2;weights[1] = -1
  let feature=try noopFeature(MLXArray(raw).reshaped(1,1,2560))
  let score=try linearNoopScore(feature:feature,weight:MLXArray(weights),bias:MLXArray([Float(0.25)]))
  requireHead(abs(score-0.65)<0.000001,"Independent normalized 3-4-vector linear readout")
  let yes=try routeToNoop(score:score,threshold:score-0.05)
  let equal=try routeToNoop(score:score,threshold:score)
  let no=try routeToNoop(score:score,threshold:score+0.05)
  requireHead(yes && !equal && !no,"Strict threshold boundary")
  var refused=0
  do { _=try routeToNoop(score:.nan,threshold:0) } catch { refused += 1 }
  do { _=try routeToNoop(score:0,threshold:.infinity) } catch { refused += 1 }
  do { _=try noopFeature(MLXArray.zeros([1,1,2560])) } catch { refused += 1 }
  do { _=try noopFeature(MLXArray.ones([1,1,2559])) } catch { refused += 1 }
  do { _=try linearNoopScore(feature:feature,weight:MLXArray.ones([2559]),bias:MLXArray([Float(0)])) } catch { refused += 1 }
  do { _=try linearNoopScore(feature:feature,weight:MLXArray(weights),bias:MLXArray([Float.nan])) } catch { refused += 1 }
  requireHead(refused==6,"Nonfinite and shape refusals")
  print("PASS: independent no-op feature, score, strict decision and six anti-tests")
 }
}
