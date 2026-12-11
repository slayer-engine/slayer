require 'json';require 'digest';require 'open3';require 'time'
require_relative 'adoption-state'
input=JSON.parse(STDIN.read(8193))
raise 'Expected data_root,runtime_dir,gate_result,output' unless input.is_a?(Hash) && input.keys.sort==%w[data_root gate_result output runtime_dir]
raise 'Use absolute paths' unless input.values.all?{|v|v.is_a?(String) && v.start_with?('/')}
repo=File.expand_path('../../../..',__dir__)
dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit adoption recipe first' unless status.success? && dirty.empty?
commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
data=input.fetch('data_root');runtime=input.fetch('runtime_dir');gate=input.fetch('gate_result');sha=->(p){Digest::SHA256.file(p).hexdigest}
SlayerBatchAdoptionState.ensure_available!(sha.call(runtime+'/batched-operator'),8)
result=JSON.parse(File.read(gate+'/completed.json'))
raise 'Fresh profile gate has not passed' unless result.values_at('passed','profiles_requested','planned_turns_per_mode','observed_paired_turns','paired_turns_passed','exact_output_pairs','parent_semantic_passes','batch_semantic_passes','full_eight_row_group_exercised','retries','repairs','gold_state_substitution','gate_consumed')==[true,16,48,48,48,48,48,48,true,0,0,false,true]
benchmark=data+'/runs/qwen35-batch-abba.20261130-a'
bench=JSON.parse(File.read(benchmark+'/completed.json'))
raise 'Benchmark comparison incomplete' unless bench.values_at('passed','measured_records','warmup_records','all_actual_outputs_exact')==[true,384,36,true]
locks=JSON.parse(File.read(gate+'/input-lock.json')).fetch('files')
locks.each{|p,h|raise 'Qualified operator input changed' unless sha.call(p)==h}
raise 'Native executable differs from qualified profile' unless locks.fetch(runtime+'/batched-operator')==sha.call(runtime+'/batched-operator')
reference=data+'/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5'
template=JSON.parse(File.read(reference+'/open-final-actions.request.json'));template.delete('cacheOutput');template.delete('cases')
datasets={'open-actions'=>{path:reference+'/open-cases.json',role:'Open regression; not fresh accuracy'},'training-replay'=>{path:data+'/runs/qwen35-definition-noop-fit.20261130-122620-365193/training-cases.json',role:'Training replay; not validation'}}
datasets.each_value{|x|x[:sha256]=sha.call(x.fetch(:path))}
[gate+'/completed.json',gate+'/input-lock.json',benchmark+'/completed.json'].each{|p|locks[p]=sha.call(p)}
record={time:Time.now.utc.iso8601,kind:'slayer-two-control-batch-evaluation-v1',source_commit:commit.strip,capacity:8,
 data_root:data,binary:runtime+'/batched-operator',template:template,instruction:reference+'/definition-instruction.txt',frozen_inputs:locks,datasets:datasets,
 scope:'Only registered two-control fixtures; no general YAML, automatic scene application, training acceptance or serial feature-fitting replacement',model_or_alias_changed:false}
File.open(input.fetch('output'),File::WRONLY|File::CREAT|File::EXCL){|f|f.write(JSON.pretty_generate(record))}
puts JSON.generate(adopted_for_scoped_evaluation:input.fetch('output'),capacity:8,source_commit:commit.strip)
