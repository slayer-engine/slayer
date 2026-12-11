require 'json';require 'open3';require 'time';require 'timeout';require 'securerandom';require 'fileutils'
require_relative 'ready_operator';require_relative 'human_action_request'
root=File.expand_path('..',__dir__)
begin
 built=HumanActionRequest.build(STDIN.read(8193),File.read(root+'/client/instruction.txt'))
 source,freeze=ReadyHumanAction.check(root,verify_base:true);modelroot=source.fetch('data_root')
 call=root+'/client/calls/'+Time.now.utc.strftime('%Y%m%d-%H%M%S')+'-'+SecureRandom.hex(4);FileUtils.mkdir_p(root+'/client/calls');Dir.mkdir(call)
 setup={model:source.fetch('base'),adapter:freeze.fetch('adapter'),head:freeze.fetch('head'),headSHA256:freeze.fetch('head_sha256'),cacheBytes:536870912,maxCases:1,deadlineSeconds:300}
 item={caseID:'human-action',prompt:built.fetch(:prompt),maxTokens:96};File.write(call+'/request.json',JSON.pretty_generate(setup:setup,case:item,user_source:built.fetch(:source),user_request:built.fetch(:request)))
 progress={name:'Slayer local source-state action',phase:'eval',done:0,total:1,updated_at:Time.now.to_i};File.write(modelroot+'/training.json',JSON.pretty_generate(progress))
 record=nil;events=[];native_started=Process.clock_gettime(Process::CLOCK_MONOTONIC)
 Open3.popen3(source.fetch('backend')) do |input,output,error,wait|
  reader=Thread.new{File.write(call+'/stderr.log',error.read)}
  begin
   Timeout.timeout(320) do
    input.puts(JSON.generate(setup));input.flush;line=output.gets;raise ArgumentError,'Missing native ready event' unless line;ready=JSON.parse(line);raise ArgumentError,'Unexpected native ready identity' unless ready.values_at('event','headSHA256','maxCases')==['ready',freeze.fetch('head_sha256'),1];events<<ready
    input.puts(JSON.generate(item));input.flush;line=output.gets;raise ArgumentError,'Native operator refused input; inspect receipt '+call unless line;File.write(call+'/native.jsonl',line);record=JSON.parse(line)
    raise ArgumentError,'Unexpected native response identity' unless record.values_at('caseID','variant','headSHA256')==['human-action','operator',freeze.fetch('head_sha256')]
    line=output.gets;raise ArgumentError,'Missing bounded session completion' unless line;finish=JSON.parse(line);raise ArgumentError,'Native session did not close at case limit' unless finish=={'event'=>'finished','records'=>1,'reason'=>'case-limit'};events<<finish;status=wait.value;raise ArgumentError,'Local inference failed; inspect receipt '+call unless status.success?;input.close;reader.join
   end
  rescue Timeout::Error
   Process.kill('TERM',wait.pid) rescue nil
   raise ArgumentError,'Owned native session exceeded independent timeout; receipt '+call
  ensure
   input.close unless input.closed?
  end
 end
 native_elapsed=Process.clock_gettime(Process::CLOCK_MONOTONIC)-native_started;response=HumanActionRequest.reply(record,built.fetch(:source));File.write(call+'/events.json',JSON.pretty_generate(events));File.write(call+'/action.json',JSON.pretty_generate(response.fetch(:action)));File.write(call+'/proposed-controls.json',JSON.pretty_generate(response.fetch(:proposed_controls)))
 receipt={time:Time.now.utc.iso8601,shape_and_bounds_validated:true,request_semantics_verified:false,slayer_assessed:false,accepted_training_example:false,source_unchanged_on_disk:true,head_sha256:freeze.fetch('head_sha256'),completion_kind:record.fetch('completionKind'),model_generated_token_count:record.fetch('modelGeneratedTokens').size,native_process_elapsed_seconds:native_elapsed,native_inference_milliseconds:record.fetch('prefillMilliseconds')+record.fetch('decodeMilliseconds'),scope:'Two-control action proposal only; source/candidate controls are receipt data, not an applied Slayer scene.'};File.write(call+'/receipt.json',JSON.pretty_generate(receipt));progress[:done]=1;progress[:updated_at]=Time.now.to_i;File.write(modelroot+'/training.json',JSON.pretty_generate(progress));puts JSON.generate(response.fetch(:action));warn 'Receipt: '+call
rescue StandardError=>e
 if defined?(call) && call && File.directory?(call)
  File.write(call+'/failure.json',JSON.pretty_generate(time:Time.now.utc.iso8601,error:e.message,accepted_training_example:false));File.write(modelroot+'/training.json',JSON.pretty_generate(name:'Slayer local source-state action failed',phase:'eval',done:1,total:1,error:e.message,updated_at:Time.now.to_i))
 end
 warn e.message
 exit 2
end
