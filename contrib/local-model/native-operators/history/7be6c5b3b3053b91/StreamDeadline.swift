import Foundation
import Darwin
func startStreamDeadline(seconds:Double)throws->DispatchSourceTimer {
 guard seconds.isFinite,seconds>0,seconds<=300 else {
  throw NSError(domain:"stream-deadline",code:1,userInfo:[NSLocalizedDescriptionKey:"Invalid stream deadline"])
 }
 let timer=DispatchSource.makeTimerSource(queue:.global())
 timer.schedule(deadline:.now()+seconds)
 timer.setEventHandler {
  FileHandle.standardError.write(Data("Stream deadline exceeded\n".utf8))
  exit(124)
 }
 timer.resume()
 return timer
}
