require_relative '../clients/actions/action-state'
def check(value,message);raise 'FAIL: '+message unless value;end
source={'hip_breadth_ratio'=>0.977,'shoulder_breadth_ratio'=>0.981}
original=source.dup
contract=->(op,value){{'kind'=>'edit','field'=>'hip_breadth_ratio','operation'=>op,'value'=>value}}
[['set',0.977],['add',0],['multiply',1]].each do |op,value|
 actual=SequentialActionState.apply(source,'{}',contract.call(op,value))
 check(actual==source,'already satisfied targets accept an empty patch')
 check(actual.object_id!=source.object_id,'returned state remains an independent copy')
end
[['set',0.978],['add',0.001],['multiply',1.02],['multiply',0.977]].each do |op,value|
 refused=false;begin;SequentialActionState.apply(source,'{}',contract.call(op,value));rescue ArgumentError;refused=true;end
 check(refused,'a real requested change still requires an action')
end
explicit='{"field":"hip_breadth_ratio","op":"set","value":0.977}'
check(SequentialActionState.apply(source,explicit,contract.call('set',0.977))==source,'explicit satisfied set remains valid')
check(source==original,'source was not mutated')
puts 'PASS: exact satisfied targets, real changes, neutral operations and protected state'
