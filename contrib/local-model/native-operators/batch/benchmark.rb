require 'json'
require 'digest'
require 'open3'
require 'timeout'
require 'time'

out=nil
begin
  config=JSON.parse(STDIN.read(8193))
  raise 'Expected data_root,runtime_dir,qualification,output,deadline_utc' unless config.keys.sort==%w[data_root deadline_utc output qualification runtime_dir]
  %w[data_root runtime_dir qualification output].each{|k|raise 'Absolute paths required' unless config.fetch(k).start_with?('/')}
  data=config.fetch('data_root');runtime=config.fetch('runtime_dir');out=config.fetch('output')
  raise 'Use a new benchmark directory' if File.exist?(out)
  deadline=Time.iso8601(config.fetch('deadline_utc'))
  raise 'Benchmark deadline already passed' unless deadline>Time.now
  repo=File.expand_path('../../../..',__dir__)
  dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit benchmark source first' unless status.success? && dirty.empty?
  commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
  sha=->(p){Digest::SHA256.file(p).hexdigest}
  freeze_path=runtime+'/source-freeze-batched-operator.json'
  frozen=JSON.parse(File.read(freeze_path));binary=runtime+'/batched-operator'
  raise 'Benchmark build identity differs' unless frozen.fetch('source_commit')==commit.strip && frozen.fetch('program_sha256')==sha.call(binary)
  qualification=config.fetch('qualification')
  q=JSON.parse(File.read(qualification+'/completed.json'))
  raise 'Capacity 8 has not passed all open outputs' unless q.fetch('canonical_exact') && q.fetch('parity_qualified_capacities').include?(8) && q.fetch('records')==96
  refroot=data+'/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5'
  original=JSON.parse(File.read(refroot+'/open-final-actions.request.json'));original.delete('cacheOutput')
  references=File.readlines(refroot+'/open-final-actions.raw.jsonl').map{|l|JSON.parse(l)}.to_h{|r|[r.fetch('caseID'),r]}
  raise 'Expected complete original corpus' unless original.fetch('cases').size==96 && references.size==96
  warm=original.fetch('cases').find{|c|!references.fetch(c.fetch('id')).fetch('routedToNoop')}
  raise 'No decoder warmup case' unless warm
  schedule=[0,1].flat_map{|half|[1,8,8,1].map{|capacity|{half:half,capacity:capacity}}}
  requests=schedule.map do |item|
    request=original.merge('cases'=>original.fetch('cases').slice(item.fetch(:half)*48,48),'capacities'=>[item.fetch(:capacity)])
    request['warmup']=(0...item.fetch(:capacity)).map{|i|warm.merge('id'=>'warmup-'+i.to_s)}
    request
  end
  pins=[binary,freeze_path,runtime+'/build-provenance.json',qualification+'/completed.json',qualification+'/input-lock.json',refroot+'/open-final-actions.request.json',refroot+'/open-final-actions.raw.jsonl',original.fetch('head'),original.fetch('adapter')+'/adapters.safetensors',original.fetch('adapter')+'/adapter_config.json']
  pins+=Dir[original.fetch('model')+'/*'].select{|p|File.file?(p) && %w[.json .txt .safetensors].include?(File.extname(p))}
  locks=pins.uniq.to_h{|p|[p,sha.call(p)]}
  Dir.mkdir(out)
  File.write(out+'/input-lock.json',JSON.pretty_generate(source_commit:commit.strip,files:locks))
  File.write(out+'/policy.json',JSON.pretty_generate(schedule:schedule,requests:requests,selection:'Capacity 8 chosen as largest passing capacity before timing; two fixed halves cover all 96 cases',metric:'Native 48-case arm wall after one full positive tensor warmup; excludes loading, projection setup, lane wait and hash verification',deadline_utc:deadline.utc.iso8601))
  progress={name:'Slayer tensor batch ABBA',phase:'eval',done:0,total:420,updated_at:Time.now.to_i}
  File.write(data+'/training.json',JSON.pretty_generate(progress))
  exact=%w[variant inputTokens tokens modelGeneratedTokens text completed completionKind routedToNoop headSHA256 threshold projectionMode]
  results=[]
  requests.each_with_index do |request,index|
    raise 'Campaign cutoff reached before next sample' unless Time.now<deadline
    locks.each{|p,h|raise 'Locked benchmark input changed' unless sha.call(p)==h}
    sample=out+'/sample-'+index.to_s;Dir.mkdir(sample)
    File.write(sample+'/request.json',JSON.pretty_generate(request))
    events=[]
    remaining=deadline-Time.now
    raise 'Campaign cutoff reached during verification' unless remaining>0
    Open3.popen3(binary) do |writer,reader,error,wait|
      error_reader=Thread.new{File.write(sample+'/stderr.log',error.read)}
      begin
        Timeout.timeout([320,remaining].min) do
          writer.write(JSON.generate(request));writer.close
          File.open(sample+'/raw.jsonl','w') do |raw|
            reader.each_line do |line|
              raw.write(line);raw.flush;event=JSON.parse(line);events<<event
              if %w[record warmup-record].include?(event['event'])
                progress[:done]+=1;progress[:updated_at]=Time.now.to_i
                File.write(data+'/training.json',JSON.pretty_generate(progress))
              end
            end
          end
          error_reader.join
          terminal=wait.value
          File.write(sample+'/terminal.json',JSON.pretty_generate(exitstatus:terminal.exitstatus,termsig:terminal.termsig))
          raise 'Native benchmark sample failed' unless terminal.success?
        end
      rescue Timeout::Error
        Process.kill('TERM',wait.pid) rescue nil
        raise 'Benchmark sample exceeded watchdog or campaign cutoff'
      ensure
        writer.close unless writer.closed?
      end
    end
    rows=events.select{|e|e['event']=='record'}.map{|e|e.fetch('record')}
    warmrows=events.select{|e|e['event']=='warmup-record'}.map{|e|e.fetch('record')}
    finish=events.select{|e|e['event']=='arm-finished'}
    raise 'Warmup missing or sample incomplete' unless rows.size==48 && warmrows.size==schedule[index].fetch(:capacity) && finish.size==1 && events.count{|e|e['event']=='warmup-finished'}==1
    expected_ids=request.fetch('cases').map{|c|c.fetch('id')}.sort
    raise 'Sample lost/duplicated a case' unless rows.map{|r|r.fetch('caseID')}.sort==expected_ids
    mismatches=rows.select{|r|ref=references.fetch(r.fetch('caseID'));fields=exact+(schedule[index].fetch(:capacity)==1 ? %w[score featureSHA256] : []);fields.any?{|field|r[field]!=ref[field]}}
    mismatches+=warmrows.select{|r|ref=references.fetch(warm.fetch('id'));exact.any?{|field|r[field]!=ref[field]}}
    File.write(sample+'/mismatches.json',JSON.pretty_generate(mismatches))
    raise 'Benchmark output parity failed; no timing acceptance' unless mismatches.empty?
    results<<schedule[index].merge(sample:index,records:48,warmup_records:warmrows.size,exact_output_parity:true,
      elapsed_milliseconds:finish.first.fetch('elapsedMilliseconds'),groups:finish.first.fetch('groups'),peak_memory_bytes_cumulative:finish.first.fetch('peakMemoryBytes'))
    File.write(out+'/samples.json',JSON.pretty_generate(results))
  end
  locks.each{|p,h|raise 'Input changed during benchmark' unless sha.call(p)==h}
  parent=results.select{|r|r[:capacity]==1}.sum{|r|r[:elapsed_milliseconds]}
  batched=results.select{|r|r[:capacity]==8}.sum{|r|r[:elapsed_milliseconds]}
  record={time:Time.now.utc.iso8601,passed:true,source_commit:commit.strip,measured_records:384,warmup_records:36,all_actual_outputs_exact:true,
    parent_milliseconds_sum:parent,batch_milliseconds_sum:batched,reduction_percent:100*(1-batched/parent),native_samples_per_arm:4,full_corpus_passes_per_arm:2,
    model_or_alias_changed:false,fresh_gate_opened:false,scope:'Warm native execution of two fixed 48-case open-corpus jobs; no statistical-significance, memory-saving or interactive-latency claim'}
  File.write(out+'/completed.json',JSON.pretty_generate(record));puts JSON.generate(record)
rescue StandardError=>e
  File.write(out+'/failure.json',JSON.pretty_generate(time:Time.now.utc.iso8601,error:e.message,accepted:false)) if out && File.directory?(out)
  warn e.message
  exit 2
end
