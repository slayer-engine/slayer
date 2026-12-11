import Foundation
@main struct RidgeAudit {
 static func main()throws {
  let x:[Double]=[-1,0,1,0,0,1,0,-1];let y:[Double]=[-1,1,1,-1]
  let fit=try fitRidge(features:x,labels:y,rows:4,columns:2,lambda:2)
  guard fit.weights.count==2,fit.weights.allSatisfy({ Swift.abs($0-0.5)<1e-12 }),Swift.abs(fit.bias)<1e-12,fit.normalEquationResidual<1e-12 else { throw NSError(domain:"ridge-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: independent closed-form ridge solution or KKT residual differs"]) }
  let shifted=zip(x.indices,x).map { index,value in value+(index%2==0 ? 3 : -2) }
  let affine=try fitRidge(features:shifted,labels:y,rows:4,columns:2,lambda:2)
  guard affine.weights.allSatisfy({ Swift.abs($0-0.5)<1e-12 }),Swift.abs(affine.bias+0.5)<1e-12 else { throw NSError(domain:"ridge-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: training-only centering or unpenalized intercept differs"]) }
  let bad:[([Double],[Double],Int,Int,Double)]=[(x,y,4,2,0),(x,y,4,2,Double.nan),(x,y,3,2,2),(x,[1],4,2,2),([Double.infinity,0,1,0,0,1,0,-1],y,4,2,2)]
  for (features,labels,rows,columns,lambda) in bad {
   do { _=try fitRidge(features:features,labels:labels,rows:rows,columns:columns,lambda:lambda);throw NSError(domain:"ridge-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL: invalid ridge input accepted"]) }
   catch let error as NSError { if error.localizedDescription.hasPrefix("FAIL:") { throw error } }
  }
  print("PASS: independent closed form, affine shift/intercept, KKT equation and malformed/nonfinite input refusal")
 }
}
