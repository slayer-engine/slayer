import Foundation
struct IntentChoice { let label:String;let gap:Float;let confident:Bool }
func chooseIntent(_ scores:[Float])throws->IntentChoice {
 guard scores.count==4,scores.allSatisfy({ $0.isFinite }) else {
  throw NSError(domain:"intent-choice",code:1,userInfo:[NSLocalizedDescriptionKey:"Four finite intent scores required"])
 }
 let labels=["set","add","multiply","none"]
 let order=scores.indices.sorted { scores[$0]==scores[$1] ? $0<$1 : scores[$0]>scores[$1] }
 let gap=scores[order[0]]-scores[order[1]]
 guard gap.isFinite else { throw NSError(domain:"intent-choice",code:2,userInfo:[NSLocalizedDescriptionKey:"Nonfinite intent margin"]) }
 return IntentChoice(label:labels[order[0]],gap:gap,confident:gap>0.1)
}
