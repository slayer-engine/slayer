require 'json';require 'digest';require 'open3';require 'tmpdir';require 'fileutils'
root=File.expand_path(__dir__);lock=JSON.parse(File.read(root+'/toolchain.lock.json'));sha=->(f){Digest::SHA256.file(f).hexdigest};raise 'Resolved lock bytes changed' unless sha.call(root+'/Package.resolved')==lock.fetch('resolved_sha256');lock.fetch('patch_sha256').each{|f,h|raise 'Trainer patch changed' unless sha.call(root+'/'+f)==h}
entries=[['examples',lock.fetch('examples')]]+lock.fetch('dependency_patches').map{|x|[x.fetch('identity'),x]};checks=[]
entries.each do |label,entry|
 entry.fetch('patched_files').each{|f,h|raise 'Canonical trainer overlay differs from lock' unless sha.call(root+'/overlays/'+label+'/'+f)==h}
 Dir.mktmpdir('slayer-trainer-patch') do |temp|
  FileUtils.cp_r(root+'/upstream-base/'+label+'/.',temp);out,err,status=Open3.capture3('git','apply','--check',root+'/'+entry.fetch('patch'),chdir:temp);raise 'Pinned trainer patch does not apply: '+err unless status.success?;out,err,status=Open3.capture3('git','apply',root+'/'+entry.fetch('patch'),chdir:temp);raise err unless status.success?;entry.fetch('patched_files').each{|f,h|raise 'Reconstructed trainer differs' unless sha.call(temp+'/'+f)==h};checks<<{package:label,exact_patch_reconstruction:true}
 end
 Dir.mktmpdir('slayer-wrong-trainer') do |temp|
  FileUtils.cp_r(root+'/upstream-base/'+label+'/.',temp);name=entry.fetch('patched_files').keys.first;file=temp+'/'+name;original=File.read(file);needle=label=='examples' ? 'let (modelContainer, modelAdapter) = try await args.load()' : 'mask: MLXArray? = nil';raise 'Mutation target absent' unless original.include?(needle);File.write(file,original.gsub(needle,'deliberately incompatible upstream context'));out,err,status=Open3.capture3('git','apply','--check',root+'/'+entry.fetch('patch'),chdir:temp);raise 'Wrong upstream trainer context accepted' if status.success?;checks<<{package:label,wrong_upstream_context_refused:true}
 end
end
if (data=ENV['MLX_TOOLCHAIN_ROOT']) && !data.empty?
 lock.fetch('examples').fetch('patched_files').each{|f,h|raise 'Live shared trainer CLI differs' unless sha.call(data+'/examples/'+f)==h};lock.fetch('dependency_patches').each{|x|x.fetch('patched_files').each{|f,h|raise 'Live shared MLX dependency differs' unless sha.call(data+'/packages/checkouts/'+x.fetch('identity')+'/'+f)==h}};lock.fetch('dependencies').each{|x|out,status=Open3.capture2('git','-C',data+'/packages/checkouts/'+x.fetch('subpath'),'rev-parse','HEAD');raise 'Shared package revision differs' unless status.success? && out.strip==x.fetch('revision')};checks<<{shared_source_matches:true,package_revisions:lock.fetch('dependencies').size}
end
puts JSON.generate(passed:true,cli_patch_lines:File.readlines(root+'/patches/trainer-cli.patch').size,dependency_patch_lines:File.readlines(root+'/patches/qwen35-gradient.patch').size,checks:checks)
