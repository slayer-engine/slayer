import Foundation
struct RidgeFit { let weights:[Double];let bias:Double;let normalEquationResidual:Double }
func fitRidge(features:[Double],labels:[Double],rows:Int,columns:Int,lambda:Double)throws->RidgeFit {
 throw NSError(domain:"slayer-ridge",code:1,userInfo:[NSLocalizedDescriptionKey:"unimplemented-ridge"])
}
