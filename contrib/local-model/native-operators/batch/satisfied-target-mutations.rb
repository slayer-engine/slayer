require 'json';require 'open3';require 'tmpdir';require 'fileutils'
root=File.expand_path(__dir__);state=File.read(root+'/../clients/actions/action-state.rb');audit=File.read(root+'/satisfied-target-audit.rb').sub("require_relative '../clients/actions/action-state'","require_relative 'action-state'")
needle="raise ArgumentError,'Empty action leaves requested target unsatisfied' unless target==BigDecimal(source.fetch(field).to_s)"
variants={'good'=>state,
 'always-empty'=>state.sub(needle,'# missing target check'),
 'set-only'=>state.sub('unless target==BigDecimal(source.fetch(field).to_s)',"unless contract.fetch('operation')=='set' && target==BigDecimal(source.fetch(field).to_s)"),
 'literal-instead-of-target'=>state.sub('unless target==BigDecimal(source.fetch(field).to_s)',"unless BigDecimal(contract.fetch('value').to_s)==BigDecimal(source.fetch(field).to_s)")}
results=[]
variants.each do |name,code|
 raise 'Mutation missing' if name!='good' && code==state
 Dir.mktmpdir('satisfied-target-audit') do |dir|
  File.write(dir+'/action-state.rb',code);File.write(dir+'/audit.rb',audit)
  stdout,stderr,status=Open3.capture3('ruby',dir+'/audit.rb')
  raise 'Satisfied-target fault survived or good audit failed: '+name unless name=='good' ? status.success? : !status.success? && (stdout+stderr).match?(/FAIL:|Empty action leaves requested target unsatisfied/)
  results<<{variant:name,passed:true}
 end
end
puts JSON.generate(passed:true,results:results)
