require 'open3';require 'tmpdir';require 'fileutils';require 'json'
root=File.expand_path(__dir__);source=File.read(root+'/control-scene.rb')
variants={'good'=>source,'skip-bounds'=>source.sub("raise ArgumentError,'Invalid actual human controls' unless valid",'# removed guard'),'mutate-source'=>source.sub('result=Marshal.load(Marshal.dump(scene))','result=scene'),'wrong-field'=>source.sub("'hip_breadth_ratio'=>'hip-breadth'","'hip_breadth_ratio'=>'shoulder-breadth'")}
results=[]
variants.each do |name,code|
 Dir.mktmpdir('control-scene-audit') do |dir|
  File.write(dir+'/control-scene.rb',code);FileUtils.cp(root+'/control-scene-audit.rb',dir+'/control-scene-audit.rb')
  stdout,stderr,status=Open3.capture3('ruby',dir+'/control-scene-audit.rb')
  raise 'Mapping audit or mutation failed: '+name unless name=='good' ? status.success? : !status.success? && (stdout+stderr).include?('FAIL:')
  results<<{variant:name,passed:true}
 end
end
puts JSON.generate(passed:true,results:results)
