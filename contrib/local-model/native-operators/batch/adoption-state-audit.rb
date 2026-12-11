require_relative 'adoption-state'
def check(value,message);raise 'FAIL: '+message unless value;end
known='582a1a8fe9895155042b4e0fe0ded48224634b26e48a7fcefe8bd0656faef530'
[2,4,8].each do |capacity|
 refused=false
 begin;SlayerBatchAdoptionState.ensure_available!(known,capacity);rescue ArgumentError=>e;refused=e.message.include?('withdrawn');end
 check(refused,'withdrawn runtime cannot be adopted for batching')
end
check(SlayerBatchAdoptionState.ensure_available!(known,1),'serial diagnostics remain available')
check(SlayerBatchAdoptionState.ensure_available!('a'*64,8),'unlisted identity still needs independent qualification')
[['short',8],[known,0],[known,16],[nil,1]].each do |sha,capacity|
 refused=false;begin;SlayerBatchAdoptionState.ensure_available!(sha,capacity);rescue ArgumentError;refused=true;end
 check(refused,'malformed availability request refused')
end
puts 'PASS: withdrawn batches, serial availability and identity validation'
