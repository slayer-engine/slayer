require 'json'
require 'digest'
require 'open3'
require 'fileutils'
require 'time'
require_relative 'serial-gate-quarantine'
input=JSON.parse(STDIN.read(8193))
raise 'Expected data_root,runtime_dir,questions,output' unless input.is_a?(Hash) && input.keys.sort==%w[data_root output questions runtime_dir]
raise 'Use absolute paths' unless input.values.all?{|x|x.is_a?(String) && x.start_with?('/')}
data=input.fetch('data_root');runtime=input.fetch('runtime_dir');out=input.fetch('output')
raise 'Gate directory exists' if File.exist?(out)
repo=File.expand_path('../../../..',__dir__)
dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit fixture recipe before freezing data' unless status.success? && dirty.empty?
commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
sha=->(p){Digest::SHA256.file(p).hexdigest}
questions=JSON.parse(File.read(input.fetch('questions')))
raise 'Expected sixteen distinct question entries' unless questions.size==16 && questions.map{|q|q.fetch('request')}.uniq.size==16 && questions.map{|q|q.fetch('family')}.uniq.size==16
first='Please assign the hip breadth ratio an absolute value of 1.04; retain the present shoulder breadth.'
last='Increase shoulder breadth by two percent of its current value; preserve the accepted hip ratio.'
profiles=questions.each_with_index.map do |q,i|
 {id:'fresh-batch-profile-'+i.to_s,question_family:q.fetch('family'),source:{hip_breadth_ratio:(951+2*i)/1000.0,shoulder_breadth_ratio:(1011+2*i)/1000.0},
  turns:[{request:first,contract:{kind:'edit',field:'hip_breadth_ratio',operation:'set',value:1.04}},
         {request:q.fetch('request'),contract:{kind:'no-op'}},
         {request:last,contract:{kind:'edit',field:'shoulder_breadth_ratio',operation:'multiply',value:1.02}}]}
end
reference=data+'/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5'
quarantine=JSON.parse(File.read(data+'/profile-quarantine-20261130T123653Z.json'))
new_quarantines=Dir[data+'/profile-quarantine-batch-*.json'].map{|p|JSON.parse(File.read(p))}
new_quarantines.each{|q|raise 'Consumed profile manifest changed' unless File.exist?(q.fetch('latch')) && sha.call(q.fetch('consumed_manifest'))==q.fetch('manifest_sha256')}
references=[data+'/runs/qwen35-definition-noop-fit.20261130-122620-365193/training-cases.json',reference+'/open-cases.json',reference+'/open-profiles.json']+quarantine.fetch('copied_manifests')+new_quarantines.map{|q|q.fetch('consumed_manifest')}
references=(references+SerialGateQuarantine.manifests(data).keys).uniq
old_requests=[];old_sources=[]
collect=nil
collect=->(node) do
 if node.is_a?(Array)
  node.each{|item|collect.call(item)}
 elsif node.is_a?(Hash)
  old_requests<<node['request'] if node['request'].is_a?(String)
  old_requests<<node['prompt'][/Request: (.*?)<\|im_end\|>/m,1] if node['prompt'].is_a?(String)
  source=node['source'];old_sources<<JSON.generate(source.sort.to_h) if source.is_a?(Hash) && source.keys.sort==%w[hip_breadth_ratio shoulder_breadth_ratio]
  node.each_value{|value|collect.call(value)}
 end
end
references.each{|p|collect.call(JSON.parse(File.read(p)))}
normalize=->(s){s.downcase.gsub(/\s+/,' ').strip}
known=old_requests.compact.map{|s|normalize.call(s)}.uniq
requests=[first,last]+questions.map{|q|q.fetch('request')}
raise 'A new request duplicates recorded training/open/consumed text' if requests.any?{|s|known.include?(normalize.call(s))}
raise 'A source pair duplicates recorded training/open/consumed controls' if profiles.any?{|p|old_sources.include?(JSON.generate(p.fetch(:source).transform_keys(&:to_s).sort.to_h))}
bench=data+'/runs/qwen35-batch-abba.20261130-a'
raise 'Passing benchmark missing' unless JSON.parse(File.read(bench+'/completed.json')).fetch('passed')
frozen_inputs=JSON.parse(File.read(bench+'/input-lock.json')).fetch('files')
frozen_inputs.each{|p,h|raise 'Selected candidate input changed before gate design' unless sha.call(p)==h}
raise 'Wrong selected executable' unless frozen_inputs.fetch(runtime+'/batched-operator')==sha.call(runtime+'/batched-operator')
template=JSON.parse(File.read(reference+'/open-final-actions.request.json'))
FileUtils.mkdir_p(File.dirname(out));Dir.mkdir(out)
File.write(out+'/profiles.json',JSON.pretty_generate(profiles))
File.write(out+'/dedupe.json',JSON.pretty_generate(passed:true,normalized_new_requests:requests.size,known_requests:known.size,known_source_pairs:old_sources.uniq.size,scanned_files:references.to_h{|p|[p,sha.call(p)]},unopened_gates_inspected:false,scope:'Exact requests/source pairs against recorded training, open fixtures and explicitly consumed profile manifests; no unseen-scene-family claim'))
File.write(out+'/policy.json',JSON.pretty_generate(time:Time.now.utc.iso8601,authoring_source_commit:commit.strip,capacity:8,baseline_capacity:1,profiles:16,turns_per_profile:3,profiles_sha256:sha.call(out+'/profiles.json'),binary_sha256:sha.call(runtime+'/batched-operator'),instruction_sha256:sha.call(reference+'/definition-instruction.txt'),head_sha256:sha.call(template.fetch('head')),adapter_sha256:sha.call(template.fetch('adapter')+'/adapters.safetensors'),frozen_inputs:frozen_inputs,questions_source:input.fetch('questions'),questions_sha256:sha.call(input.fetch('questions')),require_all:true,require_exact_outputs_and_semantics:true,require_full_eight_row_group:true,retries:0,repairs:0,gold_state_substitution:false,authoring:'Researcher-authored confirmation, not model-selected supervision'))
puts JSON.generate(frozen:out,profiles:16,new_request_strings:requests.size,source_commit:commit.strip)
