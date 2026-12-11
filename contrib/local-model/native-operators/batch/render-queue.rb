require 'json';require 'digest';require 'open3';require 'time'
input=JSON.parse(STDIN.read(8193))
raise 'Expected action,prepared,client,queue,renders_root' unless input.is_a?(Hash) && input.keys.sort==%w[action client prepared queue renders_root]
raise 'Use absolute paths' unless %w[prepared client queue renders_root].all?{|k|input.fetch(k).start_with?('/')}
client=input.fetch('client');queue=input.fetch('queue');out=File.dirname(input.fetch('prepared'));prepared=JSON.parse(File.read(input.fetch('prepared')))
sha=->(p){Digest::SHA256.file(p).hexdigest}
raise 'Wrong deployed ledger client' unless sha.call(client)=='dbf31dfaba4e145f32a9a192da147e1147fc84905749d56c978222b07c945e64'
raise 'Preparation incomplete' unless prepared.fetch('all_four_assessments_passed') && prepared.fetch('requests').size==4 && prepared.fetch('protected_scene_state_exact')
raise 'Pinned renderer changed' unless sha.call(prepared.fetch('renderer'))==prepared.fetch('renderer_sha256')
prepared.fetch('scene_hashes').each do |row|
 stem='step-'+row.fetch('stage').to_s
 raise 'Scene/job changed' unless sha.call(prepared.fetch('folder')+'/'+stem+'.set.yaml')==row.fetch('scene_sha256') && sha.call(prepared.fetch('folder')+'/'+stem+'.yaml')==row.fetch('job_sha256')
end
case input.fetch('action')
when 'submit'
 File.open(out+'/intake-started.json',File::WRONLY|File::CREAT|File::EXCL){|f|f.write(JSON.pretty_generate(time:Time.now.utc.iso8601,client_sha256:sha.call(client),requests:prepared.fetch('requests').to_h{|p|[p,sha.call(p)]}))}
 acknowledgements=[]
 prepared.fetch('requests').each do |file|
  request=JSON.parse(File.read(file));raise 'Unexpected render command' unless request.fetch('command')==prepared.fetch('renderer') && request.fetch('lane')=='tests' && request.fetch('directory')==prepared.fetch('folder')
  stdout,stderr,status=Open3.capture3(client,'submit','--queue',queue,file)
  File.write(file+'.ack.json',stdout);File.write(file+'.stderr.log',stderr)
  raise 'Submission failed; inspect same-key acknowledgement before retry' unless status.success?
  acknowledgements<<JSON.parse(stdout)
  File.write(out+'/intake-receipts.json',JSON.pretty_generate(acknowledgements))
 end
 puts JSON.generate(submitted:acknowledgements.size)
when 'work'
 tag=Time.now.utc.strftime('%Y%m%dT%H%M%S')
 File.open(out+'/worker-'+tag+'.started.json',File::WRONLY|File::CREAT|File::EXCL){|f|f.write(JSON.pretty_generate(time:Time.now.utc.iso8601,user_standing_authorization:true,serve:false,cap_changed:false))}
 Open3.popen3(client,'work','--queue',queue,'--renders',input.fetch('renders_root')) do |writer,reader,error,wait|
  writer.close
  threads=[[reader,'stdout'],[error,'stderr']].map{|io,name|Thread.new{File.open(out+'/worker-'+tag+'.'+name+'.log','w'){|log|io.each_line{|line|log.write(line);log.flush}}}}
  threads.each(&:join);terminal=wait.value
  File.write(out+'/worker-'+tag+'.completed.json',JSON.pretty_generate(time:Time.now.utc.iso8601,success:!!terminal.success?,exitstatus:terminal.exitstatus,termsig:terminal.termsig))
  raise 'Worker stopped nonzero; inspect queue and preserved log' unless terminal.success?
 end
 puts 'Shared worker drained its queue'
when 'status'
 stdout,stderr,status=Open3.capture3(client,'status','--queue',queue)
 raise stderr unless status.success?
 File.write(out+'/queue-status.json',stdout);puts stdout
when 'publish'
 review=JSON.parse(File.read(out+'/visual-review.json'));raise 'Actual images have not been reviewed' unless review.fetch('all_four_images_reviewed')
 stdout,stderr,status=Open3.capture3(client,'status','--queue',queue);raise stderr unless status.success?
 jobs=JSON.parse(stdout).fetch('jobs');sequences=[];images=[]
 prepared.fetch('requests').each_with_index do |file,index|
  request=JSON.parse(File.read(file));job=jobs.find{|j|j.fetch('request').fetch('key')==request.fetch('key')}
  raise 'CPU shot not succeeded or request changed' unless job && job.fetch('state')=='succeeded' && job.fetch('result').fetch('exit_code')==0 && job.fetch('request')==request
  image=prepared.fetch('folder')+'/step-'+index.to_s+'.png';raise 'Image missing' unless File.file?(image) && File.size(image)>1000
  sequences<<job.fetch('sequence');images<<{path:image,sha256:sha.call(image),bytes:File.size(image)}
 end
 folder='frames/'+File.basename(prepared.fetch('folder'))
 stdout,stderr,status=Open3.capture3(client,'publish','--renders',input.fetch('renders_root'),'--folder',folder,'--pictures','4')
 File.write(out+'/publish.stdout.log',stdout);File.write(out+'/publish.stderr.log',stderr);raise 'Publish failed' unless status.success?
 latest=input.fetch('renders_root')+'/latest.html';raise 'Gallery missing from latest' unless File.read(latest).include?(File.basename(prepared.fetch('folder')))
 receipt={time:Time.now.utc.iso8601,published:true,gallery:prepared.fetch('folder')+'/index.html',latest:latest,sequences:sequences,images:images,actual_states:prepared.fetch('actual_states'),visual_review:review,training_eligible:false}
 File.write(out+'/published.json',JSON.pretty_generate(receipt));File.write(prepared.fetch('folder')+'/render-verification.json',JSON.pretty_generate(receipt));puts JSON.generate(receipt)
else
 raise 'Unknown render action'
end
