require 'json';require 'digest';require 'open3';require 'timeout';require 'time'
require_relative '../clients/actions/human_action_request'
require_relative 'fixture-request'
input=JSON.parse(STDIN.read(8193))
raise 'Expected adoption,review,output' unless input.is_a?(Hash) && input.keys.sort==%w[adoption output review] && input.values.all?{|v|v.is_a?(String) && v.start_with?('/')}
out=input.fetch('output');raise 'Choose a new diagnostic directory' if File.exist?(out)
repo=File.expand_path('../../../..',__dir__);dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit diagnostic before model calls' unless status.success? && dirty.empty?
commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
sha=->(p){Digest::SHA256.file(p).hexdigest};adoption=JSON.parse(File.read(input.fetch('adoption')))
adoption.fetch('frozen_inputs').each{|p,h|raise 'Frozen operator input changed' unless sha.call(p)==h}
review=input.fetch('review');summary=JSON.parse(File.read(review+'/completed.json'));raise 'Wrong scoring contract' unless summary.fetch('contract_version')==SequentialActionState::CONTRACT_VERSION
selected=JSON.parse(File.read(review+'/scored.json')).reject{|r|r.fetch('passed')}
original=summary.fetch('source_replay')
old_records=Dir[original+'/chunk-*/raw.jsonl'].flat_map{|p|File.readlines(p).map{|line|JSON.parse(line)}}.select{|r|r['event']=='record'}.map{|r|r.fetch('record')}.to_h{|r|[r.fetch('caseID'),r]}
old_prompts=Dir[original+'/chunk-*/request.json'].flat_map{|p|JSON.parse(File.read(p)).fetch('cases')}.to_h{|c|[c.fetch('id'),c.fetch('prompt')]}
Dir.mkdir(out);File.write(out+'/input-lock.json',JSON.pretty_generate(source_commit:commit.strip,review:review,review_summary_sha256:sha.call(review+'/completed.json'),review_scores_sha256:sha.call(review+'/scored.json'),adoption_sha256:sha.call(input.fetch('adoption'))))
File.write(out+'/started.json',JSON.pretty_generate(time:Time.now.utc.iso8601,selected_failures:selected.size,scope:'Failure-only serial controls, not a full serial baseline or benchmark',original_batch_context_reused:true))
results=[];instruction=File.read(adoption.fetch('instruction'))
selected.each_slice(32).with_index do |group,index|
 cases=group.map do |c|
  prompt=HumanActionRequest.build(JSON.generate(source:c.fetch('source'),request:c.fetch('request')),instruction).fetch(:prompt)
  raise 'Diagnostic prompt differs from original batch input' unless prompt==old_prompts.fetch(c.fetch('id'))
  {id:c.fetch('id'),prompt:prompt,maxTokens:96}
 end
 request=adoption.fetch('template').merge('cases'=>cases,'capacities'=>[1]);chunk=out+'/chunk-'+index.to_s;Dir.mkdir(chunk);File.write(chunk+'/request.json',JSON.pretty_generate(request));events=[]
 Open3.popen3(adoption.fetch('binary')) do |writer,reader,error,wait|
  errors=Thread.new{File.write(chunk+'/stderr.log',error.read)}
  begin
   Timeout.timeout(320) do
    writer.write(JSON.generate(request));writer.close
    File.open(chunk+'/raw.jsonl','w'){|raw|reader.each_line{|line|raw.write(line);raw.flush;events<<JSON.parse(line)}}
    errors.join;terminal=wait.value;File.write(chunk+'/terminal.json',JSON.pretty_generate(exitstatus:terminal.exitstatus,termsig:terminal.termsig));raise 'Serial diagnostic failed' unless terminal.success?
   end
  rescue Timeout::Error
   Process.kill('TERM',wait.pid) rescue nil
   raise 'Serial diagnostic watchdog exceeded'
  ensure
   writer.close unless writer.closed?
  end
 end
 records=events.select{|e|e['event']=='record'}.map{|e|e.fetch('record')}.to_h{|r|[r.fetch('caseID'),r]}
 raise 'Serial diagnostic incomplete' unless records.keys.sort==group.map{|c|c.fetch('id')}.sort
 group.each do |c|
  serial=records.fetch(c.fetch('id'));batch=old_records.fetch(c.fetch('id'));valid=true;error=nil
  begin
   reply=HumanActionRequest.reply(serial,c.fetch('source'));SequentialActionState.apply(c.fetch('source'),JSON.generate(reply.fetch(:action)),c.fetch('contract'))
  rescue StandardError=>e
   valid=false;error=e.message
  end
  results<<{id:c.fetch('id'),request:c.fetch('request'),source:c.fetch('source'),contract:c.fetch('contract'),batch_text:batch.fetch('text'),serial_text:serial.fetch('text'),serial_valid:valid,serial_error:error,batch_score:batch['score'],serial_score:serial['score'],threshold:serial['threshold'],routing_changed:batch.fetch('routedToNoop')!=serial.fetch('routedToNoop'),tokens_exact:batch.fetch('tokens')==serial.fetch('tokens'),feature_hash_exact:batch.fetch('featureSHA256')==serial.fetch('featureSHA256')}
 end
 File.write(out+'/comparisons.json',JSON.pretty_generate(results))
end
adoption.fetch('frozen_inputs').each{|p,h|raise 'Input changed during diagnostic' unless sha.call(p)==h}
record={time:Time.now.utc.iso8601,source_commit:commit.strip,compared_failures:results.size,serial_controls_succeed:results.count{|r|r.fetch(:serial_valid)},shared_semantic_failures:results.count{|r|!r.fetch(:serial_valid)},batch_regressions_observed:results.count{|r|r.fetch(:serial_valid)},scope:'Original batch-failure subset only; no full serial accuracy or speed estimate',model_or_alias_changed:false,contract_version:SequentialActionState::CONTRACT_VERSION}
File.write(out+'/completed.json',JSON.pretty_generate(record));puts JSON.generate(record)
