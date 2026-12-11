require 'json';require 'digest';require 'open3';require 'time'
require_relative '../clients/actions/human_action_request'
require_relative 'fixture-request'
input=JSON.parse(STDIN.read(8193))
raise 'Expected replay,output' unless input.is_a?(Hash) && input.keys.sort==%w[output replay] && input.values.all?{|v|v.is_a?(String) && v.start_with?('/')}
old=input.fetch('replay');out=input.fetch('output');raise 'Choose a new review directory' if File.exist?(out)
repo=File.expand_path('../../../..',__dir__);dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit scoring revision first' unless status.success? && dirty.empty?
commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
original=JSON.parse(File.read(old+'/completed.json'));lock=JSON.parse(File.read(old+'/input-lock.json'));dataset=lock.fetch('dataset');sha=->(p){Digest::SHA256.file(p).hexdigest}
raise 'Original dataset changed' unless sha.call(dataset.fetch('path'))==dataset.fetch('sha256')
cases=JSON.parse(File.read(dataset.fetch('path')));prior=JSON.parse(File.read(old+'/scored.json')).to_h{|r|[r.fetch('id'),r]}
raw_files=Dir[old+'/chunk-*/raw.jsonl'].sort
records=raw_files.flat_map{|p|File.readlines(p).map{|l|JSON.parse(l)}}.select{|e|e['event']=='record'}.map{|e|e.fetch('record')}
raise 'Original replay incomplete or duplicated' unless original.fetch('cases')==cases.size && records.map{|r|r.fetch('caseID')}.sort==cases.map{|c|c.fetch('id')}.sort
by_id=records.to_h{|r|[r.fetch('caseID'),r]};scores=[]
cases.each do |c|
 record=by_id.fetch(c.fetch('id'));row={id:c.fetch('id'),source:c.fetch('source'),request:SlayerFixtureRequest.text(c),contract:c.fetch('contract'),actual_text:record.fetch('text'),old_passed:prior.fetch(c.fetch('id')).fetch('passed'),score:record['score'],threshold:record['threshold'],completion_kind:record.fetch('completionKind')}
 begin
  reply=HumanActionRequest.reply(record,c.fetch('source'));after=SequentialActionState.apply(c.fetch('source'),JSON.generate(reply.fetch(:action)),c.fetch('contract'))
  raise 'Independent contract disagrees with caller' unless after==reply.fetch(:proposed_controls)
  row.merge!(passed:true,actual_after:after)
 rescue StandardError=>e
  row.merge!(passed:false,error:e.message)
 end
 scores<<row
end
Dir.mkdir(out)
files=[old+'/completed.json',old+'/input-lock.json',old+'/scored.json',dataset.fetch('path')]+raw_files
File.write(out+'/input-lock.json',JSON.pretty_generate(source_commit:commit.strip,files:files.to_h{|p|[p,sha.call(p)]}))
File.write(out+'/scored.json',JSON.pretty_generate(scores))
newly_valid=scores.select{|r|r.fetch(:passed) && !r.fetch(:old_passed)}
record={time:Time.now.utc.iso8601,source_commit:commit.strip,contract_version:SequentialActionState::CONTRACT_VERSION,cases:cases.size,old_accepted:scores.count{|r|r.fetch(:old_passed)},approved_contract_accepted:scores.count{|r|r.fetch(:passed)},newly_valid_ids:newly_valid.map{|r|r.fetch(:id)},remaining_failures:scores.count{|r|!r.fetch(:passed)},new_inference:false,model_accuracy_gain_claimed:false,reason:'User-approved exact already-satisfied target semantics; original scoring and all raw output remain unchanged',source_replay:old}
File.write(out+'/completed.json',JSON.pretty_generate(record));puts JSON.generate(record)
