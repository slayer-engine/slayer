import MLX
func operatorProjectionInput(_ hidden:MLXArray,routedToNoop:Bool,mode:FullHeadMode)throws->MLXArray? {
 guard hidden.ndim==3,hidden.dim(0)==1,hidden.dim(1)>0,hidden.dim(2)>0,
  mode == .original || mode == .cached else { throw failure("Invalid operator projection mode or shape") }
 if routedToNoop { return nil }
 if mode == .original { return hidden }
 return hidden[0..., (hidden.dim(1)-1)..<hidden.dim(1), 0...]
}
