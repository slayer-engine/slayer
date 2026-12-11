import Foundation
import Accelerate
struct RidgeFit { let weights:[Double];let bias:Double;let normalEquationResidual:Double }
func fitRidge(features:[Double],labels:[Double],rows:Int,columns:Int,lambda:Double)throws->RidgeFit {
 guard (2...1024).contains(rows),(1...4096).contains(columns),features.count==rows*columns,labels.count==rows,
 lambda.isFinite,lambda>0,features.allSatisfy({ $0.isFinite }),labels.allSatisfy({ $0.isFinite }) else { throw NSError(domain:"slayer-ridge",code:1,userInfo:[NSLocalizedDescriptionKey:"Invalid ridge dimensions, data or regularization"]) }
 let n=Int32(rows);let d=Int32(columns)
 let meanY=labels.reduce(0,+)/Double(rows)
 var means=Array(repeating:Double(0),count:columns)
 for row in 0..<rows { for col in 0..<columns { means[col]+=features[row*columns+col]/Double(rows) } }
 var centered=features
 for row in 0..<rows { for col in 0..<columns { centered[row*columns+col]-=means[col] } }
 var gram=Array(repeating:Double(0),count:rows*rows)
 centered.withUnsafeBufferPointer { x in
  gram.withUnsafeMutableBufferPointer { k in
   cblas_dgemm(CblasRowMajor,CblasNoTrans,CblasTrans,n,n,d,1,x.baseAddress!,d,x.baseAddress!,d,0,k.baseAddress!,n)
  }
 }
 for i in 0..<rows { gram[i*rows+i]+=lambda }
 guard gram.allSatisfy({ $0.isFinite }) else { throw NSError(domain:"slayer-ridge",code:1,userInfo:[NSLocalizedDescriptionKey:"Nonfinite ridge Gram matrix"]) }
 var alpha=labels.map { $0-meanY }
 var triangle:Int8=76;var dimension=__CLPK_integer(rows);var rightSides=__CLPK_integer(1);var leadingA=dimension;var leadingB=dimension;var info=__CLPK_integer(0)
 gram.withUnsafeMutableBufferPointer { k in
  alpha.withUnsafeMutableBufferPointer { a in
   dposv_(&triangle,&dimension,&rightSides,k.baseAddress!,&leadingA,a.baseAddress!,&leadingB,&info)
  }
 }
 guard info==0 else { throw NSError(domain:"slayer-ridge",code:Int(info),userInfo:[NSLocalizedDescriptionKey:"Ridge Cholesky solve failed"]) }
 var weights=Array(repeating:Double(0),count:columns)
 centered.withUnsafeBufferPointer { x in
  alpha.withUnsafeBufferPointer { a in
   weights.withUnsafeMutableBufferPointer { w in cblas_dgemv(CblasRowMajor,CblasTrans,n,d,1,x.baseAddress!,d,a.baseAddress!,1,0,w.baseAddress!,1) }
  }
 }
 let bias=meanY-zip(means,weights).reduce(0) { $0+$1.0*$1.1 }
 var residual=labels.map { meanY-$0 }
 centered.withUnsafeBufferPointer { x in
  weights.withUnsafeBufferPointer { w in
   residual.withUnsafeMutableBufferPointer { e in cblas_dgemv(CblasRowMajor,CblasNoTrans,n,d,1,x.baseAddress!,d,w.baseAddress!,1,1,e.baseAddress!,1) }
  }
 }
 var gradient=weights.map { lambda*$0 }
 centered.withUnsafeBufferPointer { x in
  residual.withUnsafeBufferPointer { e in
   gradient.withUnsafeMutableBufferPointer { g in cblas_dgemv(CblasRowMajor,CblasTrans,n,d,1,x.baseAddress!,d,e.baseAddress!,1,1,g.baseAddress!,1) }
  }
 }
 guard weights.allSatisfy({ $0.isFinite }),bias.isFinite,gradient.allSatisfy({ $0.isFinite }) else { throw NSError(domain:"slayer-ridge",code:1,userInfo:[NSLocalizedDescriptionKey:"Nonfinite ridge solution"]) }
 return RidgeFit(weights:weights,bias:bias,normalEquationResidual:gradient.map { Swift.abs($0) }.max()!)
}
