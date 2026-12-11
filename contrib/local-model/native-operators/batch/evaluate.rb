require 'json'
require 'digest'
require 'open3'
require 'time'
require 'timeout'
require 'fileutils'

input=JSON.parse(STDIN.read(8193))
raise 'Expected data_root,runtime_dir,output,capacities' unless input.is_a?(Hash) && input.keys.sort==%w[capacities data_root output runtime_dir]
raise 'Use absolute paths' unless %w[data_root runtime_dir output].all?{|k|input[k].is_a?(String) && input[k].start_with?('/')}
raise 'Invalid capacity schedule' unless input['capacities'].is_a?(Array) && input['capacities'].size.between?(1,12) && input['capacities'].all?{|n|[1,2,4,8].include?(n)}
repo=File.expand_path('../../../..',__dir__)
dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain')
raise 'Commit experiment source before model calls' unless status.success? && dirty.empty?
head,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
data=input.fetch('data_root');runtime=input.fetch('runtime_dir');out=input.fetch('output')
raise 'Choose a new named run' if File.exist?(out)
sha=->(p){Digest::SHA256.file(p).hexdigest}
freeze_path=runtime+'/source-freeze-batched-operator.json'
freeze=JSON.parse(File.read(freeze_path));binary=runtime+'/batched-operator'
raise 'Wrong binary freeze' unless freeze.fetch('program_sha256')==sha.call(binary)
source_root=File.expand_path('..',__dir__)
current_manifest=JSON.parse(File.read(source_root+'/programs.json'))
raise 'Frozen native sources differ from maintained target' unless freeze.fetch('sources')==current_manifest.fetch('programs').fetch('batched-operator').fetch('sources')
freeze.fetch('sources').each{|entry|raise 'Frozen source bytes changed' unless sha.call(source_root+'/'+entry.fetch('path'))==entry.fetch('sha256')}
_,status=Open3.capture2('git','-C',repo,'merge-base','--is-ancestor',freeze.fetch('source_commit'),head.strip)
raise 'Frozen component commit is not in verifier history' unless status.success?

reference_root=data+'/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5'
request_path=reference_root+'/open-final-actions.request.json'
reference_path=reference_root+'/open-final-actions.raw.jsonl'
request=JSON.parse(File.read(request_path));request.delete('cacheOutput');request['capacities']=input.fetch('capacities')
raise 'Expected original 96 open requests' unless request.fetch('cases').size==96
control_root=data+'/runs/qwen35-batch-equal.20261130-a'
control_events=File.readlines(control_root+'/raw.jsonl').map{|line|JSON.parse(line)}
control=control_events.select{|e|e['event']=='record' && e['arm']==0}.map{|e|e.fetch('record')}
control_finish=control_events.select{|e|e['event']=='arm-finished' && e['arm']==0}
raise 'Original canonical arm incomplete' unless control.size==96 && control.map{|r|r.fetch('caseID')}.uniq.size==96 && control_finish.size==1
old_request=JSON.parse(File.read(control_root+'/request.json'))
raise 'Reused control has different protocol' unless old_request.reject{|k,v|k=='capacities'}==request.reject{|k,v|k=='capacities'}
old_lock=JSON.parse(File.read(control_root+'/input-lock.json')).fetch('files')
old_freeze_path=old_lock.keys.find{|p|p.end_with?('/source-freeze-batched-operator.json')}
raise 'Old control freeze changed' unless sha.call(old_freeze_path)==old_lock.fetch(old_freeze_path)
old_freeze=JSON.parse(File.read(old_freeze_path))
raise 'Reused control binary differs' unless old_freeze.fetch('program_sha256')==sha.call(binary)
original_reference=File.readlines(reference_path).map{|line|JSON.parse(line)}.to_h{|r|[r.fetch('caseID'),r]}
control_exact=%w[variant caseID inputTokens tokens modelGeneratedTokens text completed completionKind routedToNoop headSHA256 threshold projectionMode score featureSHA256]
raise 'Canonical arm does not match original reference' unless control.all?{|r|control_exact.all?{|field|r[field]==original_reference.fetch(r.fetch('caseID'))[field]}}
paths=[control_root+'/raw.jsonl',control_root+'/request.json',control_root+'/input-lock.json',old_freeze_path,request_path,reference_path,freeze_path,runtime+'/build-provenance.json',request.fetch('head'),request.fetch('adapter')+'/adapters.safetensors',request.fetch('adapter')+'/adapter_config.json']
paths+=Dir[request.fetch('model')+'/*'].select{|p|File.file?(p) && ['.json','.safetensors','.txt'].include?(File.extname(p))}
locks=paths.uniq.to_h{|p|[p,sha.call(p)]}
Dir.mkdir(out)
File.write(out+'/input-lock.json',JSON.pretty_generate(source_commit:head.strip,files:locks))
File.write(out+'/request.json',JSON.pretty_generate(request))
File.write(out+'/canonical-bridge.json',JSON.pretty_generate(canonical_records_exact:96,canonical_source_commit:old_freeze.fetch('source_commit'),verifier_source_commit:head.strip,same_binary:true,original_invocation_failed_deadline:true,other_capacity_partial_records_not_qualified:true))
File.write(out+'/started.json',JSON.pretty_generate(time:Time.now.utc.iso8601,source_commit:head.strip,new_accuracy_gate:false,training:false,selection:'All 96 existing open action requests; grouping by length only'))
progress={name:'Slayer equal-length tensor batching',phase:'eval',done:0,total:96*input.fetch('capacities').size,updated_at:Time.now.to_i}
File.write(data+'/training.json',JSON.pretty_generate(progress))
events=[]
Open3.popen3(binary) do |writer,reader,error,wait|
  errors=Thread.new{File.write(out+'/stderr.log',error.read)}
  begin
    Timeout.timeout(320) do
      writer.write(JSON.generate(request));writer.close
      File.open(out+'/raw.jsonl','w') do |raw|
        reader.each_line do |line|
          raw.write(line);raw.flush
          event=JSON.parse(line);events<<event
          if event['event']=='record'
            progress[:done]+=1;progress[:updated_at]=Time.now.to_i
            File.write(data+'/training.json',JSON.pretty_generate(progress))
          end
        end
      end
      errors.join
      raise 'Native batch execution failed; preserve partial output' unless wait.value.success?
    end
  rescue Timeout::Error
    Process.kill('TERM',wait.pid) rescue nil
    raise 'Independent batch watchdog exceeded'
  ensure
    writer.close unless writer.closed?
  end
end
reference=File.readlines(reference_path).map{|line|JSON.parse(line)}.to_h{|r|[r.fetch('caseID'),r]}
exact=%w[variant caseID inputTokens tokens modelGeneratedTokens text completed completionKind routedToNoop headSHA256 threshold projectionMode]
results=input.fetch('capacities').each_with_index.map do |capacity,arm|
  rows=events.select{|e|e['event']=='record' && e['arm']==arm}.map{|e|e.fetch('record')}
  finish=events.select{|e|e['event']=='arm-finished' && e['arm']==arm}
  raise 'Incomplete or duplicated arm' unless rows.size==96 && rows.map{|r|r.fetch('caseID')}.uniq.size==96 && finish.size==1
  mismatches=rows.flat_map do |r|
    original=reference.fetch(r.fetch('caseID'))
    fields=exact.select{|field|r[field]!=original[field]}
    fields += %w[featureSHA256 score].select{|field|r[field]!=original[field]} if capacity==1
    fields.empty? ? [] : [{id:r.fetch('caseID'),fields:fields,expected:original['text'],actual:r['text']}]
  end
  feature_differences=rows.count{|r|r['featureSHA256']!=reference.fetch(r.fetch('caseID'))['featureSHA256']}
  score_delta=rows.map{|r|(r.fetch('score')-reference.fetch(r.fetch('caseID')).fetch('score')).abs}.max
  {arm:arm,capacity:capacity,records:rows.size,exact_output_parity:mismatches.empty?,mismatches:mismatches,
   feature_hash_differences:feature_differences,max_absolute_score_delta:score_delta,
   groups:finish.first.fetch('groups'),elapsed_milliseconds:finish.first.fetch('elapsedMilliseconds'),peak_memory_bytes_cumulative:finish.first.fetch('peakMemoryBytes')}
end
File.write(out+'/arm-results.json',JSON.pretty_generate(results))
canonical_ok=control.size==96 && results.select{|x|x[:capacity]==1}.all?{|x|x[:exact_output_parity]}
qualified=canonical_ok ? results.select{|x|x[:capacity]>1 && x[:exact_output_parity]}.map{|x|x[:capacity]}.uniq.sort : []
record={time:Time.now.utc.iso8601,canonical_exact:canonical_ok,parity_qualified_capacities:qualified,source_commit:head.strip,
 canonical_reused_from:control_root,original_control_invocation_failed_deadline:true,records:progress[:done],fresh_gate_opened:false,model_or_alias_changed:false,timing_promotion:false,
 note:'Parity screen only; timing in arms is descriptive until a separate alternated benchmark is frozen.'}
File.write(out+'/completed.json',JSON.pretty_generate(record))
puts JSON.generate(record)
