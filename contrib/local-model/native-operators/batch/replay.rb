require 'json';require 'digest';require 'open3';require 'time';require 'timeout'
require_relative '../clients/actions/human_action_request'
require_relative 'fixture-request'
require_relative 'adoption-state'
out=nil
begin
 input=JSON.parse(STDIN.read(8193))
 raise 'Expected adoption,dataset,output' unless input.is_a?(Hash) && input.keys.sort==%w[adoption dataset output]
 raise 'Use absolute adoption/output paths' unless %w[adoption output].all?{|k|input.fetch(k).start_with?('/')}
 out=input.fetch('output');raise 'Choose a new replay directory' if File.exist?(out)
 repo=File.expand_path('../../../..',__dir__)
 dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit evaluator before model calls' unless status.success? && dirty.empty?
 commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
 sha=->(p){Digest::SHA256.file(p).hexdigest}
 adoption=JSON.parse(File.read(input.fetch('adoption')))
 raise 'Unsupported operator profile' unless adoption.fetch('kind')=='slayer-two-control-batch-evaluation-v1' && adoption.fetch('capacity')==8
 SlayerBatchAdoptionState.ensure_available!(sha.call(adoption.fetch('binary')),adoption.fetch('capacity'))
 adoption.fetch('frozen_inputs').each{|p,h|raise 'Qualified proof/model input changed' unless sha.call(p)==h}
 dataset=adoption.fetch('datasets').fetch(input.fetch('dataset'))
 raise 'Registered fixture changed' unless sha.call(dataset.fetch('path'))==dataset.fetch('sha256')
 cases=JSON.parse(File.read(dataset.fetch('path')))
 raise 'Invalid registered case corpus' unless cases.is_a?(Array) && !cases.empty? && cases.map{|c|c.fetch('id')}.uniq.size==cases.size
 instruction=File.read(adoption.fetch('instruction'));template=adoption.fetch('template')
 Dir.mkdir(out)
 File.write(out+'/input-lock.json',JSON.pretty_generate(source_commit:commit.strip,adoption:input.fetch('adoption'),adoption_sha256:sha.call(input.fetch('adoption')),dataset:dataset))
 File.write(out+'/started.json',JSON.pretty_generate(time:Time.now.utc.iso8601,capacity:8,cases:cases.size,dataset_role:dataset.fetch('role'),fresh_gate:false,training:false))
 all=[]
 cases.each_slice(96).with_index do |group,index|
  request=template.merge('capacities'=>[8],'cases'=>group.map{|c|{id:c.fetch('id'),prompt:HumanActionRequest.build(JSON.generate(source:c.fetch('source'),request:SlayerFixtureRequest.text(c)),instruction).fetch(:prompt),maxTokens:96}})
  chunk=out+'/chunk-'+index.to_s;Dir.mkdir(chunk);File.write(chunk+'/request.json',JSON.pretty_generate(request));events=[]
  Open3.popen3(adoption.fetch('binary')) do |writer,reader,error,wait|
   errors=Thread.new{File.write(chunk+'/stderr.log',error.read)}
   begin
    Timeout.timeout(320) do
     writer.write(JSON.generate(request));writer.close
     File.open(chunk+'/raw.jsonl','w') do |raw|
      reader.each_line do |line|
       raw.write(line);raw.flush;event=JSON.parse(line);events<<event
       if event['event']=='record'
        done=all.size+events.count{|e|e['event']=='record'}
        File.write(adoption.fetch('data_root')+'/training.json',JSON.pretty_generate(name:'Slayer adopted batch evaluation',phase:'eval',done:done,total:cases.size,updated_at:Time.now.to_i))
       end
      end
     end
     errors.join;terminal=wait.value;File.write(chunk+'/terminal.json',JSON.pretty_generate(exitstatus:terminal.exitstatus,termsig:terminal.termsig));raise 'Native replay failed' unless terminal.success?
    end
   rescue Timeout::Error
    Process.kill('TERM',wait.pid) rescue nil
    raise 'Independent replay watchdog exceeded'
   ensure
    writer.close unless writer.closed?
   end
  end
  records=events.select{|e|e['event']=='record'}.map{|e|e.fetch('record')}
  raise 'Replay lost or duplicated a case' unless records.map{|r|r.fetch('caseID')}.sort==group.map{|c|c.fetch('id')}.sort && events.count{|e|e['event']=='arm-finished'}==1
  by_id=records.to_h{|r|[r.fetch('caseID'),r]}
  group.each do |c|
   record=by_id.fetch(c.fetch('id'));row={id:c.fetch('id'),source:c.fetch('source'),actual_text:record.fetch('text'),completion_kind:record.fetch('completionKind')}
   begin
    reply=HumanActionRequest.reply(record,c.fetch('source'))
    after=SequentialActionState.apply(c.fetch('source'),JSON.generate(reply.fetch(:action)),c.fetch('contract'))
    raise 'Independent contract and caller state differ' unless after==reply.fetch(:proposed_controls)
    row.merge!(passed:true,actual_after:after)
   rescue StandardError=>e
    row.merge!(passed:false,error:e.message)
   end
   all<<row
  end
  File.write(out+'/scored.json',JSON.pretty_generate(all))
 end
 adoption.fetch('frozen_inputs').each{|p,h|raise 'Input changed during replay' unless sha.call(p)==h}
 raise 'Fixture changed during replay' unless sha.call(dataset.fetch('path'))==dataset.fetch('sha256')
 result={time:Time.now.utc.iso8601,passed:all.all?{|x|x.fetch(:passed)},cases:all.size,accepted_scalar_responses:all.count{|x|x.fetch(:passed)},dataset_role:dataset.fetch('role'),source_commit:commit.strip,capacity:8,fresh_gate:false,model_or_alias_changed:false,slayer_assessed:false,visual_reviewed:false,training_accepted:false}
 File.write(out+'/completed.json',JSON.pretty_generate(result));puts JSON.generate(result)
rescue StandardError=>e
 File.write(out+'/failure.json',JSON.pretty_generate(time:Time.now.utc.iso8601,error:e.message,accepted:false)) if out && File.directory?(out)
 warn e.message;exit 2
end
