require 'json';require 'digest';require 'open3';require 'fileutils';require 'time';require_relative 'control-scene'
input=JSON.parse(STDIN.read(16385))
keys=%w[agent folder_name gate_result gate_profiles scene_template job_template renderer_receipt renders_root slayer_shelf slayer_data output]
raise 'Expected explicit render preparation paths and agent' unless input.is_a?(Hash) && input.keys.sort==keys.sort
raise 'Render inputs must be absolute' unless (keys-%w[agent folder_name]).all?{|k|input.fetch(k).start_with?('/')}
repo=File.expand_path('../../../..',__dir__)
dirty,status=Open3.capture2('git','-C',repo,'status','--porcelain');raise 'Commit render recipe before assessment' unless status.success? && dirty.empty?
commit,status=Open3.capture2('git','-C',repo,'rev-parse','HEAD');raise unless status.success?
sha=->(p){Digest::SHA256.file(p).hexdigest}
run=input.fetch('gate_result');decision=JSON.parse(File.read(run+'/completed.json'))
raise 'Fresh stateful gate did not pass' unless decision.fetch('passed') && decision.values_at('observed_paired_turns','parent_semantic_passes','batch_semantic_passes')==[48,48,48]
profiles=JSON.parse(File.read(input.fetch('gate_profiles')))
profile=profiles.find{|p|p.fetch('question_family')=='rose-fruit'};raise 'Expected saved rose-fruit profile' unless profile
id=profile.fetch('id');states=[profile.fetch('source')];rows=[]
3.times do |wave|
 before=JSON.parse(File.read(run+'/wave-'+wave.to_s+'/actual-before.json')).fetch('8').fetch(id)
 raise 'Saved source chain differs from actual accepted state' unless before==states.last
 row=JSON.parse(File.read(run+'/wave-'+wave.to_s+'/verified.json')).find{|r|r.fetch('profile')==id}
 raise 'Saved turn not independently verified' unless row && row.fetch('passed') && row.fetch('exact_output_parity') && row.fetch('semantics').fetch('8').fetch('passed')
 states<<row.fetch('semantics').fetch('8').fetch('actual_after');rows<<row
end
raise 'Unrelated rose-hips question changed state' unless states[1]==states[2]
proof=JSON.parse(File.read(input.fetch('renderer_receipt')));renderer=proof.fetch('renderer')
raise 'Pinned renderer changed' unless sha.call(renderer)==proof.fetch('renderer_sha256')
output=input.fetch('output');raise 'Preparation output exists' if File.exist?(output)
raise 'Invalid folder name' unless input.fetch('folder_name').match?(/\A[a-z0-9][a-z0-9-]{0,127}\z/)
folder=input.fetch('renders_root')+'/frames/'+input.fetch('folder_name')
raise 'Render folder already exists' if File.exist?(folder)
Dir.mkdir(output);Dir.mkdir(output+'/intake');Dir.mkdir(folder)
base=JSON.parse(File.read(input.fetch('scene_template')))
locate=->(scene){scene.fetch('scene').fetch('recipes').fetch('specimen').fetch('human').fetch('proportions')}
initial=SlayerControlScene.from_controls(base,states.first)
environment={'SLAYER_SHELF'=>input.fetch('slayer_shelf'),'SLAYER_CACHE'=>input.fetch('renders_root')+'/cache','SLAYER_DATA'=>input.fetch('slayer_data'),'SLAYER_CPU_WORKERS'=>'2'}
requests=[];scene_hashes=[]
states.each_with_index do |controls,index|
 scene=SlayerControlScene.from_controls(initial,controls)
 guard=Marshal.load(Marshal.dump(scene));SlayerControlScene::FIELDS.each_value{|target|locate.call(guard)[target]=locate.call(initial).fetch(target)}
 raise 'Protected scene state changed' unless guard==initial
 stem='step-'+index.to_s;scene_file=folder+'/'+stem+'.set.yaml';File.write(scene_file,JSON.pretty_generate(scene)+"\n")
 job=JSON.parse(File.read(input.fetch('job_template')));raise 'Expected CPU reference job' unless job.fetch('renderer')=='cpu'
 job.fetch('scene')['set']=scene_file
 job_file=folder+'/'+stem+'.yaml';File.write(job_file,JSON.pretty_generate(job)+"\n")
 stdout,stderr,status=Open3.capture3(environment,renderer,'assess',job_file)
 File.write(output+'/intake/'+stem+'.assess.log',stdout+stderr)
 raise 'Slayer assessment failed: '+stem unless status.success?
 request={agent:input.fetch('agent'),key:'qwen-batch-profile-'+sha.call(run+'/completed.json')[0,12]+'-'+stem,command:renderer,args:['draw',job_file,'--fresh','--out',folder+'/'+stem+'.png'],directory:folder,inputs:[job_file,scene_file],lane:'tests',timeout_seconds:300,environment:environment}
 request_file=output+'/intake/'+stem+'.queue.json';File.write(request_file,JSON.pretty_generate(request));requests<<request_file
 scene_hashes<<{stage:index,scene_sha256:sha.call(scene_file),job_sha256:sha.call(job_file)}
end
record={time:Time.now.utc.iso8601,source_commit:commit.strip,folder:folder,requests:requests,renderer:renderer,renderer_sha256:sha.call(renderer),renderer_age:proof.fetch('renderer_age'),renderer_source:proof.fetch('renderer_source'),gate_result:run,gate_result_sha256:sha.call(run+'/completed.json'),profile:id,question:profile.fetch('turns')[1].fetch('request'),actual_states:states,actual_turns:rows,scene_hashes:scene_hashes,protected_scene_state_exact:true,all_four_assessments_passed:true,rendered:false,training_eligible:false,base_pose_camera_lighting_authored:true}
File.write(output+'/prepared.json',JSON.pretty_generate(record));File.write(folder+'/provenance.json',JSON.pretty_generate(record))
File.write(folder+'/recipe.txt',"Actual saved batch-capacity-8 Qwen profile, three verified turns: hip set, rose-hips question with no edit, shoulder +2 percent. States: "+JSON.generate(states)+". Base adult, pose, front camera, film and lighting are authored and fixed. Gate profiles remain quarantined and are not training data. Renderer built-by-go warning is retained.\n")
puts JSON.generate(prepared_shots:4,folder:folder,actual_saved_state_used:true)
