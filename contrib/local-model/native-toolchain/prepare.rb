require 'json';require 'digest';require 'open3';require 'fileutils'
r=File.expand_path(__dir__);root=ENV.fetch('MLX_TOOLCHAIN_ROOT');raise 'Use an absolute shared toolchain root outside agent homes' unless root.start_with?('/') && !root.include?('/homes/');FileUtils.mkdir_p(root);lock=JSON.parse(File.read(r+'/toolchain.lock.json'));examples=root+'/examples';packages=root+'/packages';build=root+'/build'
def run(*args,chdir:nil)
 out,err,status=Open3.capture3(*args,**(chdir ? {chdir:chdir} : {}));raise "Toolchain command failed: #{args.first}: #{err}" unless status.success?;out
end
unless File.directory?(examples)
 run('git','clone','--no-checkout',lock.fetch('examples').fetch('url'),examples);run('git','-C',examples,'checkout','--detach',lock.fetch('examples').fetch('revision'))
end
raise 'Examples revision differs; refusing to reset an existing checkout' unless run('git','-C',examples,'rev-parse','HEAD').strip==lock.fetch('examples').fetch('revision')
apply=->(folder,label,entry) do
 files=entry.fetch('patched_files');same=files.all?{|f,h|Digest::SHA256.file(folder+'/'+f).hexdigest==h};unless same
  files.each_key{|f|raise 'Existing source differs from pinned upstream; refusing overwrite' unless File.binread(folder+'/'+f)==File.binread(r+'/upstream-base/'+label+'/'+f);File.chmod(File.stat(folder+'/'+f).mode|0200,folder+'/'+f)}
  run('git','apply','--check',r+'/'+entry.fetch('patch'),chdir:folder);run('git','apply',r+'/'+entry.fetch('patch'),chdir:folder)
 end
 files.each{|f,h|raise 'Patched toolchain source hash differs' unless Digest::SHA256.file(folder+'/'+f).hexdigest==h}
end
apply.call(examples,'examples',lock.fetch('examples'));resolved=examples+'/mlx-swift-examples.xcodeproj/project.xcworkspace/xcshareddata/swiftpm/Package.resolved';FileUtils.mkdir_p(File.dirname(resolved));expected=JSON.parse(File.read(r+'/Package.resolved')).fetch('pins').sort_by{|x|x.fetch('identity')}
if File.exist?(resolved)
 raise 'Existing Xcode package pins differ; refusing overwrite' unless JSON.parse(File.read(resolved)).fetch('pins').sort_by{|x|x.fetch('identity')}==expected
else
 FileUtils.cp(r+'/Package.resolved',resolved)
end
unless lock.fetch('dependencies').all?{|x|File.directory?(packages+'/checkouts/'+x.fetch('subpath'))}
 log=run('xcodebuild','-resolvePackageDependencies','-scheme','llm-tool','-derivedDataPath',build,'-clonedSourcePackagesDirPath',packages,'-onlyUsePackageVersionsFromResolvedFile','-skipPackageUpdates','-skipMacroValidation',chdir:examples);File.write(root+'/resolve.log',log)
end
lock.fetch('dependencies').each{|x|raise 'Resolved package revision differs' unless run('git','-C',packages+'/checkouts/'+x.fetch('subpath'),'rev-parse','HEAD').strip==x.fetch('revision')}
lock.fetch('dependency_patches').each{|x|apply.call(packages+'/checkouts/'+x.fetch('identity'),x.fetch('identity'),x)};FileUtils.mkdir_p(build);link=build+'/SourcePackages';File.symlink('../packages',link) unless File.exist?(link);raise 'Package link must resolve to shared cache' unless File.realpath(link)==File.realpath(packages)
Dir[packages+'/checkouts/*/.git/objects/info/alternates'].each{|f|raise 'Git object store still depends on an agent home' if File.read(f).include?('/homes/')}
puts JSON.generate(prepared:true,root:root,package_revisions:lock.fetch('dependencies').size)
