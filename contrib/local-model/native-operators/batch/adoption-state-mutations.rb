require 'open3';require 'tmpdir';require 'fileutils';require 'json'
root=File.expand_path(__dir__);source=File.read(root+'/adoption-state.rb')
variants={'good'=>source,
 'lost-withdrawal'=>source.sub('capacity>1 && WITHDRAWN.include?(binary_sha256)','false'),
 'serial-blocked'=>source.sub('capacity>1 &&','capacity>=1 &&'),
 'unknown-blocked'=>source.sub('WITHDRAWN.include?(binary_sha256)','!WITHDRAWN.include?(binary_sha256)')}
results=[]
variants.each do |name,code|
 raise 'Mutation missing' if name!='good' && code==source
 Dir.mktmpdir('adoption-state-audit') do |dir|
  File.write(dir+'/adoption-state.rb',code);FileUtils.cp(root+'/adoption-state-audit.rb',dir+'/adoption-state-audit.rb')
  stdout,stderr,status=Open3.capture3('ruby',dir+'/adoption-state-audit.rb')
  raise 'Availability audit failed or fault survived: '+name unless name=='good' ? status.success? : !status.success? && (stdout+stderr).match?(/FAIL:|adoption withdrawn/)
  results<<{variant:name,passed:true}
 end
end
puts JSON.generate(passed:true,results:results)
