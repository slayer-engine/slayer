require 'open3';require 'tmpdir';require 'fileutils';require 'json'
root=File.expand_path(__dir__);source=File.read(root+'/training-eligibility.rb')
variants={'good'=>source,
 'ignore-deny'=>source.sub("return true if value['training_eligible']==false","return false if value['training_eligible']==false"),
 'child-override'=>source.sub("return true if value['training_eligible']==false","return false if value['training_eligible']==true\n    return true if value['training_eligible']==false"),
 'malformed-allows'=>source.sub("raise ArgumentError,'invalid_training_provenance'","return false")}
results=[]
variants.each do |name,code|
 raise 'Mutation target missing' if name!='good' && code==source
 Dir.mktmpdir('training-eligibility-mutant') do |dir|
  File.write(dir+'/training-eligibility.rb',code);FileUtils.cp(root+'/training-eligibility-check.rb',dir+'/training-eligibility-check.rb')
  stdout,stderr,status=Open3.capture3('ruby',dir+'/training-eligibility-check.rb')
  raise 'Eligibility test/mutant failed: '+name unless name=='good' ? status.success? : !status.success? && (stdout+stderr).include?('FAIL:')
  results<<{variant:name,passed:true}
 end
end
puts JSON.generate(passed:true,results:results)
