require 'json'
require 'digest'
require 'open3'
require 'timeout'
require 'time'
require_relative '../clients/actions/human_action_request'

out=nil
data=nil
begin
  input=JSON.parse(STDIN.read(8193))
  raise 'Expected data_root,runtime_dir,gate_dir,output' unless input.is_a?(Hash) && input.keys.sort==%w[data_root gate_dir output runtime_dir]
  raise 'Use absolute paths' unless input.values.all?{|x|x.is_a?(String) && x.start_with?('/')}
  data=input.fetch('data_root');runtime=input.fetch('runtime_dir');gate=input.fetch('gate_dir');out=input.fetch('output')
  raise 'Choose a new output directory' if File.exist?(out)
  repo=File.expand_path('../../../..',__dir__)
  dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit verifier first' unless status.success? && dirty.empty?
  commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
  sha=->(p){Digest::SHA256.file(p).hexdigest}
  policy=JSON.parse(File.read(gate+'/policy.json'))
  raise 'Wrong frozen candidate' unless policy.fetch('capacity')==8 && policy.fetch('profiles')==16 && policy.fetch('turns_per_profile')==3 && policy.fetch('profiles_sha256')==sha.call(gate+'/profiles.json')
  policy.fetch('frozen_inputs').each{|p,h|raise 'Preselected operator input changed' unless sha.call(p)==h}
  raise 'Dedupe preflight did not pass' unless JSON.parse(File.read(gate+'/dedupe.json')).fetch('passed')
  profiles=JSON.parse(File.read(gate+'/profiles.json'))
  raise 'Incomplete or duplicated profile set' unless profiles.size==16 && profiles.map{|p|p.fetch('id')}.uniq.size==16 && profiles.all?{|p|p.fetch('turns').size==3}
  frozen=JSON.parse(File.read(runtime+'/source-freeze-batched-operator.json'));binary=runtime+'/batched-operator'
  raise 'Candidate bytes changed' unless sha.call(binary)==policy.fetch('binary_sha256') && sha.call(binary)==frozen.fetch('program_sha256')
  _,status=Open3.capture2('git','-C',repo,'merge-base','--is-ancestor',frozen.fetch('source_commit'),commit.strip);raise 'Unknown native component history' unless status.success?
  source_root=File.expand_path('..',__dir__)
  manifest=JSON.parse(File.read(source_root+'/programs.json')).fetch('programs').fetch('batched-operator').fetch('sources')
  raise 'Maintained native source differs from frozen component' unless manifest==frozen.fetch('sources')
  manifest.each{|entry|raise 'Native source bytes changed' unless sha.call(source_root+'/'+entry.fetch('path'))==entry.fetch('sha256')}
  reference=data+'/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5'
  instruction_path=reference+'/definition-instruction.txt'
  instruction=File.read(instruction_path)
  template=JSON.parse(File.read(reference+'/open-final-actions.request.json'));template.delete('cacheOutput');template.delete('cases')
  raise 'Wrong instruction or trained operator' unless sha.call(instruction_path)==policy.fetch('instruction_sha256') && sha.call(template.fetch('head'))==policy.fetch('head_sha256') && sha.call(template.fetch('adapter')+'/adapters.safetensors')==policy.fetch('adapter_sha256')
  profiles.each do |profile|
    label_state=HumanActionRequest.checked_source(profile.fetch('source'))
    profile.fetch('turns').each do |turn|
      HumanActionRequest.build(JSON.generate(source:label_state,request:turn.fetch('request')),instruction)
      contract=turn.fetch('contract')
      expected=contract.fetch('kind')=='no-op' ? {} : {field:contract.fetch('field'),op:contract.fetch('operation'),value:contract.fetch('value')}
      label_state=SequentialActionState.apply(label_state,JSON.generate(expected),contract)
    end
  end
  paths=[gate+'/profiles.json',gate+'/policy.json',gate+'/dedupe.json',binary,runtime+'/source-freeze-batched-operator.json',runtime+'/build-provenance.json',instruction_path,template.fetch('head'),template.fetch('adapter')+'/adapters.safetensors',template.fetch('adapter')+'/adapter_config.json']
  paths+=Dir[template.fetch('model')+'/*'].select{|p|File.file?(p) && %w[.json .txt .safetensors].include?(File.extname(p))}
  locks=paths.uniq.to_h{|p|[p,sha.call(p)]}
  Dir.mkdir(out)
  File.write(out+'/input-lock.json',JSON.pretty_generate(verifier_source_commit:commit.strip,component_source_commit:frozen.fetch('source_commit'),files:locks))
  File.open(gate+'/CONSUMED.json',File::WRONLY|File::CREAT|File::EXCL){|f|f.write(JSON.pretty_generate(time:Time.now.utc.iso8601,verifier_source_commit:commit.strip,attempt:out,profiles_sha256:policy.fetch('profiles_sha256'),rule:'Entire one-use profile set consumed. Never train, tune, retest or rename to evade this latch.'))}
  File.write(out+'/started.json',JSON.pretty_generate(time:Time.now.utc.iso8601,profiles:16,planned_turns_per_mode:48,capacities:[1,8],retries:0,repairs:0,gold_state_substitution:false))
  states={1=>profiles.to_h{|p|[p.fetch('id'),p.fetch('source').dup]},8=>profiles.to_h{|p|[p.fetch('id'),p.fetch('source').dup]}}
  results=[];full_batch_seen=false;passed=true
  progress={name:'Slayer fresh stateful batch gate',phase:'eval',done:0,total:96,updated_at:Time.now.to_i}
  File.write(data+'/training.json',JSON.pretty_generate(progress))
  exact=%w[inputTokens tokens modelGeneratedTokens text completed completionKind routedToNoop headSHA256 threshold projectionMode]
  3.times do |wave|
    raise 'Prior actual accepted states diverged' unless states.fetch(1)==states.fetch(8)
    cases=profiles.map do |profile|
      request=HumanActionRequest.build(JSON.generate(source:states.fetch(1).fetch(profile.fetch('id')),request:profile.fetch('turns')[wave].fetch('request')),instruction)
      {id:profile.fetch('id'),prompt:request.fetch(:prompt),maxTokens:96}
    end
    request=template.merge('cases'=>cases,'capacities'=>[1,8])
    stage=out+'/wave-'+wave.to_s;Dir.mkdir(stage)
    File.write(stage+'/request.json',JSON.pretty_generate(request))
    File.write(stage+'/actual-before.json',JSON.pretty_generate(states))
    locks.each{|p,h|raise 'Locked gate input changed' unless sha.call(p)==h}
    events=[]
    Open3.popen3(binary) do |writer,reader,error,wait|
      errors=Thread.new{File.write(stage+'/stderr.log',error.read)}
      begin
        Timeout.timeout(320) do
          writer.write(JSON.generate(request));writer.close
          File.open(stage+'/raw.jsonl','w') do |raw|
            reader.each_line do |line|
              raw.write(line);raw.flush;event=JSON.parse(line);events<<event
              if event['event']=='record'
                progress[:done]+=1;progress[:updated_at]=Time.now.to_i
                File.write(data+'/training.json',JSON.pretty_generate(progress))
              end
            end
          end
          errors.join;terminal=wait.value
          File.write(stage+'/terminal.json',JSON.pretty_generate(exitstatus:terminal.exitstatus,termsig:terminal.termsig))
          raise 'Native gate wave failed' unless terminal.success?
        end
      rescue Timeout::Error
        Process.kill('TERM',wait.pid) rescue nil
        raise 'Independent gate watchdog exceeded'
      ensure
        writer.close unless writer.closed?
      end
    end
    arms={}
    [1,8].each_with_index do |capacity,arm|
      rows=events.select{|e|e['event']=='record' && e['arm']==arm}.map{|e|e.fetch('record')}
      finish=events.select{|e|e['event']=='arm-finished' && e['arm']==arm}
      raise 'Missing, duplicated or incomplete gate arm' unless rows.size==16 && rows.map{|r|r.fetch('caseID')}.sort==profiles.map{|p|p.fetch('id')}.sort && finish.size==1
      counts=rows.group_by{|r|r.fetch('inputTokens')}.transform_values(&:size)
      expected_groups=counts.values.sum{|n|(n+capacity-1)/capacity}
      raise 'Native grouping differs from frozen plan' unless finish.first.fetch('groups')==expected_groups
      full_batch_seen ||= capacity==8 && counts.values.any?{|n|n>=8}
      arms[capacity]=rows.to_h{|r|[r.fetch('caseID'),r]}
    end
    next_states={1=>{},8=>{}};wave_rows=[]
    profiles.each do |profile|
      id=profile.fetch('id');a=arms.fetch(1).fetch(id);b=arms.fetch(8).fetch(id)
      differences=exact.select{|field|a[field]!=b[field]}
      row={profile:id,wave:wave,exact_output_parity:differences.empty?,parity_fields:differences,parent_text:a.fetch('text'),batch_text:b.fetch('text'),semantics:{}}
      [1,8].each do |capacity|
        begin
          source=states.fetch(capacity).fetch(id)
          reply=HumanActionRequest.reply(arms.fetch(capacity).fetch(id),source)
          actual=SequentialActionState.apply(source,JSON.generate(reply.fetch(:action)),profile.fetch('turns')[wave].fetch('contract'))
          raise 'Caller and independent contract disagree' unless reply.fetch(:proposed_controls)==actual
          next_states.fetch(capacity)[id]=actual
          row[:semantics][capacity]={passed:true,actual_after:actual}
        rescue StandardError=>e
          row[:semantics][capacity]={passed:false,error:e.message}
        end
      end
      row[:passed]=row[:exact_output_parity] && row[:semantics].values.all?{|x|x.fetch(:passed)}
      wave_rows<<row
    end
    File.write(stage+'/verified.json',JSON.pretty_generate(wave_rows))
    results+=wave_rows
    unless wave_rows.all?{|r|r.fetch(:passed)}
      passed=false
      break
    end
    states=next_states
    File.write(stage+'/actual-accepted-after.json',JSON.pretty_generate(states))
  end
  passed &&= results.size==48 && full_batch_seen
  locks.each{|p,h|raise 'Locked input changed during gate' unless sha.call(p)==h}
  record={time:Time.now.utc.iso8601,passed:passed,profiles_requested:16,planned_turns_per_mode:48,observed_paired_turns:results.size,
    paired_turns_passed:results.count{|r|r.fetch(:passed)},exact_output_pairs:results.count{|r|r.fetch(:exact_output_parity)},
    parent_semantic_passes:results.count{|r|r.fetch(:semantics).fetch(1).fetch(:passed)},batch_semantic_passes:results.count{|r|r.fetch(:semantics).fetch(8).fetch(:passed)},
    full_eight_row_group_exercised:full_batch_seen,retries:0,repairs:0,gold_state_substitution:false,model_or_alias_changed:false,gate_consumed:true,
    scope:'Fresh source/request profiles within the same two-control human fixture; not unseen scene families or new model accuracy'}
  File.write(out+'/completed.json',JSON.pretty_generate(record));puts JSON.generate(record)
rescue StandardError=>e
  File.write(out+'/failure.json',JSON.pretty_generate(time:Time.now.utc.iso8601,error:e.message,accepted:false,gate_consumed:defined?(gate) && File.exist?(gate+'/CONSUMED.json'))) if out && File.directory?(out)
  warn e.message
  exit 2
end
