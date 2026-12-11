require 'json';require 'digest'
module ReadyHumanAction
 def self.check(root,verify_base:)
  sha=->(f){Digest::SHA256.file(f).hexdigest};lock=JSON.parse(File.read(root+'/client/input-lock.json'))
  lock.fetch('files').each{|file,hash|raise ArgumentError,'Human action client input changed: '+file unless sha.call(root+'/'+file)==hash}
  source=JSON.parse(File.read(root+'/source.json'));freeze=JSON.parse(File.read(root+'/operator-freeze.json'))
  rebuild=JSON.parse(File.read(source.fetch('rebuild_proof')))
  raise ArgumentError,'Rebuilt runtime has not passed execution comparison' unless rebuild.fetch('passed') && rebuild.fetch('fresh_gates_replayed')==false
  source.fetch('proof_files').each{|file,hash|raise ArgumentError,'Upstream operator proof changed' unless sha.call(file)==hash}
  evalproof=JSON.parse(File.read(source.fetch('evaluation')+'/decision.json'))
  raise ArgumentError,'Source-state operator is not qualified' unless evalproof.values_at('passed','open_final_actions','old_definition_matches','open_complete','fresh_complete','fresh_accepted_turns','operation_corrections')==[true,96,16,10,24,72,false]
  stream=JSON.parse(File.read(source.fetch('stream_root')+'/decision.json'))
  raise ArgumentError,'Bounded session is not qualified' unless stream.values_at('passed','reference_records','all_actual_outputs_tokens_features_scores_exact','real_watchdog_and_case_cap_passed')==[true,126,true,true]
  raise ArgumentError,'Native operator or trained head changed' unless sha.call(source.fetch('backend'))==source.fetch('backend_sha256') && sha.call(freeze.fetch('head'))==freeze.fetch('head_sha256')
  raise ArgumentError,'Parent adapter changed' unless sha.call(freeze.fetch('adapter')+'/adapters.safetensors')==freeze.fetch('adapter_sha256')
  if verify_base
   freeze.fetch('base_pins').each{|pin|raise ArgumentError,'Base model changed' unless sha.call(pin.fetch('path'))==pin.fetch('sha256')}
  end
  audit=JSON.parse(File.read(root+'/client/mutation-summary.json'))
  raise ArgumentError,'Client verification incomplete' unless audit.fetch('passed')==true && audit.fetch('results')==[{'variant'=>'good','passed'=>true},{'variant'=>'original-copy-bug','caught'=>true},{'variant'=>'duplicate-wire-guard','caught'=>true},{'variant'=>'wrong-relative-math','caught'=>true}]
  [source,freeze]
 end
end
