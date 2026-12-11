require 'json';require 'digest';require 'open3';require 'time';require 'timeout'
require_relative '../clients/actions/human_action_request'
require_relative 'fixture-request'
require_relative 'adoption-state'
input=JSON.parse(STDIN.read(8193))
raise 'Expected reference,output and optional profile' unless input.is_a?(Hash) && [%w[output reference],%w[output profile reference]].include?(input.keys.sort) && %w[reference output].all?{|k|input[k].is_a?(String) && input[k].start_with?('/')}
profile=input.fetch('profile','candidate')
raise 'Profile must be candidate or parent' unless %w[candidate parent].include?(profile)
out=input.fetch('output');raise 'Choose a new candidate run' if File.exist?(out)
repo=File.expand_path('../../../..',__dir__);dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit candidate recipe before inference' unless status.success? && dirty.empty?
commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
sha=->(p){Digest::SHA256.file(p).hexdigest};reference=JSON.parse(File.read(input.fetch('reference')))
reference.fetch('frozen_inputs').each{|p,h|raise 'Historical identity changed' unless sha.call(p)==h}
SlayerBatchAdoptionState.ensure_available!(sha.call(reference.fetch('binary')),1)
data=reference.fetch('data_root');fit=data+'/runs/qwen35-definition-noop-fit.20261130-122620-365193'
head_id,head_sha,threshold=profile=='candidate' ? ['ridge-0p01','f51786cd29595e311f518cd8252f4dbe9513ac3115cde0f4bcb1d8a483e535ad',-0.7739277482032776] : ['ridge-10p0','7ff88786a1d31f1a287206277b7320914cc855b00a5bd26f9f2943d7e78f1aa0',-0.6491963863372803]
head=fit+'/heads/'+head_id+'.safetensors'
raise 'Previously fitted candidate head changed' unless sha.call(head)==head_sha
fitted=JSON.parse(File.read(fit+'/fit-completed.json')).fetch('heads').find{|h|h.fetch('id')==head_id}
raise 'Profile is not original open-retaining fit' unless fitted.values_at('head_sha256','threshold','open_noops','false_noops')==[head_sha,threshold,30,0]
sets=%w[training-replay open-actions].map do |key|
 dataset=reference.fetch('datasets').fetch(key);raise 'Fixture changed' unless sha.call(dataset.fetch('path'))==dataset.fetch('sha256')
 [key,dataset,JSON.parse(File.read(dataset.fetch('path')))]
end
rows=sets.flat_map{|key,dataset,cases|cases.map{|c|c.merge('dataset'=>key)}}
raise 'Wrong candidate diagnostic population' unless rows.size==696 && rows.map{|c|c.fetch('id')}.uniq.size==696
template=reference.fetch('template').merge('head'=>head,'headSHA256'=>head_sha,'capacities'=>[1])
instruction=File.read(reference.fetch('instruction'));Dir.mkdir(out)
policy={source_commit:commit.strip,capacity:1,profile:profile,head_id:head_id,threshold_unchanged:true,selection:profile=='candidate' ? 'Zero saved training-label routing errors; old 96 open routing retained' : 'Frozen original head for full paired serial control',scope:'600 training and 96 reused open rows; no validation or promotion',contract_version:SequentialActionState::CONTRACT_VERSION,repairs:0,retries:0,base_adapter_or_alias_changed:false,task_head_changed:profile=='candidate',fresh_gate_opened:false}
files=[input.fetch('reference'),head,fit+'/fit-completed.json']+sets.map{|key,dataset,cases|dataset.fetch('path')}
File.write(out+'/input-lock.json',JSON.pretty_generate(policy:policy,files:files.to_h{|p|[p,sha.call(p)]}))
File.write(out+'/started.json',JSON.pretty_generate(time:Time.now.utc.iso8601,cases:rows.size,policy:policy))
all=[]
rows.each_slice(32).with_index do |group,index|
 request=template.merge('cases'=>group.map{|c|{id:c.fetch('id'),prompt:HumanActionRequest.build(JSON.generate(source:c.fetch('source'),request:SlayerFixtureRequest.text(c)),instruction).fetch(:prompt),maxTokens:96}})
 chunk=out+'/chunk-'+index.to_s;Dir.mkdir(chunk);File.write(chunk+'/request.json',JSON.pretty_generate(request));events=[]
 Open3.popen3(reference.fetch('binary')) do |writer,reader,error,wait|
  errors=Thread.new{File.write(chunk+'/stderr.log',error.read)}
  begin
   Timeout.timeout(320) do
    writer.write(JSON.generate(request));writer.close
    File.open(chunk+'/raw.jsonl','w') do |raw|
     reader.each_line do |line|
      raw.write(line);raw.flush;event=JSON.parse(line);events<<event
      if event['event']=='record'
       done=all.size+events.count{|e|e['event']=='record'}
       File.write(data+'/training.json',JSON.pretty_generate(name:'Slayer serial '+head_id+' '+profile,phase:'eval',done:done,total:rows.size,updated_at:Time.now.to_i))
      end
     end
    end
    errors.join;terminal=wait.value;File.write(chunk+'/terminal.json',JSON.pretty_generate(exitstatus:terminal.exitstatus,termsig:terminal.termsig));raise 'Candidate native execution failed' unless terminal.success?
   end
  rescue Timeout::Error
   Process.kill('TERM',wait.pid) rescue nil
   raise 'Serial candidate watchdog exceeded'
  ensure
   writer.close unless writer.closed?
  end
 end
 records=events.select{|e|e['event']=='record'}.map{|e|e.fetch('record')}
 raise 'Missing or duplicate candidate output' unless records.map{|r|r.fetch('caseID')}.sort==group.map{|c|c.fetch('id')}.sort && events.count{|e|e['event']=='arm-finished'}==1
 by_id=records.to_h{|r|[r.fetch('caseID'),r]}
 group.each do |c|
  record=by_id.fetch(c.fetch('id'));row={id:c.fetch('id'),dataset:c.fetch('dataset'),source:c.fetch('source'),request:SlayerFixtureRequest.text(c),contract:c.fetch('contract'),actual_text:record.fetch('text'),completion_kind:record.fetch('completionKind')}
  begin
   reply=HumanActionRequest.reply(record,c.fetch('source'));after=SequentialActionState.apply(c.fetch('source'),JSON.generate(reply.fetch(:action)),c.fetch('contract'))
   raise 'Caller and independent target disagree' unless after==reply.fetch(:proposed_controls)
   row.merge!(passed:true,actual_after:after)
  rescue StandardError=>e
   row.merge!(passed:false,error:e.message)
  end
  all<<row
 end
 File.write(out+'/scored.json',JSON.pretty_generate(all))
end
reference.fetch('frozen_inputs').each{|p,h|raise 'Historical input changed during candidate run' unless sha.call(p)==h}
files.each{|p|raise 'Candidate input changed during execution' unless sha.call(p)==JSON.parse(File.read(out+'/input-lock.json')).fetch('files').fetch(p)}
summary=sets.to_h{|key,dataset,cases|selected=all.select{|r|r.fetch(:dataset)==key};[key,{role:dataset.fetch('role'),cases:selected.size,accepted:selected.count{|r|r.fetch(:passed)}}]}
record={time:Time.now.utc.iso8601,passed:all.all?{|r|r.fetch(:passed)},cases:all.size,by_dataset:summary,policy:policy,head_sha256:head_sha,source_commit:commit.strip,promoted:false}
File.write(out+'/completed.json',JSON.pretty_generate(record));puts JSON.generate(record)
