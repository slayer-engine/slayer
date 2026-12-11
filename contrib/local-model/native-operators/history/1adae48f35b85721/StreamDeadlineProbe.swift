import Foundation
import Darwin
struct ProbeInput:Decodable { let mode:String }
@main struct StreamDeadlineProbe {
 static func main() {
  do {
   let input=try JSONDecoder().decode(ProbeInput.self,from:FileHandle.standardInput.readDataToEndOfFile())
   if input.mode=="invalid" {
    var refused=0
    for seconds in [Double(0),-1,301,Double.nan] { do { let timer=try startStreamDeadline(seconds:seconds);timer.cancel() } catch { refused+=1 } }
    guard refused==4 else { throw NSError(domain:"deadline-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL:invalid deadline accepted"]) }
    print("PASS:invalid deadlines refuse");return
   }
   let timer=try startStreamDeadline(seconds:0.04)
   if input.mode=="cancel" { timer.cancel();Thread.sleep(forTimeInterval:0.12);print("PASS:cancelled deadline does not fire");return }
   guard input.mode=="expire" else { throw NSError(domain:"deadline-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"Unknown probe mode"]) }
   Thread.sleep(forTimeInterval:0.2);timer.cancel()
   throw NSError(domain:"deadline-audit",code:1,userInfo:[NSLocalizedDescriptionKey:"FAIL:deadline did not fire"])
  } catch { FileHandle.standardError.write(Data("\(error)\n".utf8));exit(2) }
 }
}
