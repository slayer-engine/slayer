require 'open3'
require 'tmpdir'
require 'json'
require 'fileutils'
root=File.expand_path(__dir__)
out=ENV.fetch('MLX_BATCH_AUDIT_OUTPUT')
raise 'Use a new absolute audit directory' unless out.start_with?('/') && !File.exist?(out)
FileUtils.mkdir_p(out)
source=File.read(root+'/BatchPlan.swift')
variants={
  'good'=>[source,nil],
  'reversed-buckets'=>[source.sub('buckets.keys.sorted()', 'buckets.keys.sorted(by: >)'), 'Stable complete grouping failed'],
  'lost-final-row'=>[source.sub('Array(indices[start..<end])','Array(indices[start..<end].dropLast())'), 'Stable complete grouping failed'],
  'unsupported-capacity'=>[source.sub('[1,2,4,8].contains(capacity)', 'true'), 'Invalid grouping accepted']
}
results=[]
variants.each do |name,(code,expected)|
  raise 'Mutation did not change source' if name!='good' && code==source
  Dir.mktmpdir('slayer-batch-audit') do |dir|
    File.write(dir+'/BatchPlan.swift',code)
    FileUtils.cp(root+'/BatchPlanAudit.swift',dir+'/Audit.swift')
    stdout,stderr,status=Open3.capture3('xcrun','swiftc','-parse-as-library','-j','2',dir+'/BatchPlan.swift',dir+'/Audit.swift','-o',dir+'/audit')
    raise 'Audit build failed: '+stderr unless status.success?
    stdout,stderr,status=Open3.capture3({'SWIFT_BACKTRACE'=>'enable=no'},dir+'/audit')
    File.write(out+'/'+name+'.log',stdout+stderr)
    passed=expected ? !status.success? && (stdout+stderr).include?(expected) : status.success? && stdout.include?('PASS:')
    raise 'Audit/fault check failed: '+name unless passed
    results<<{variant:name,passed:true,expected_failure:!expected.nil?}
  end
end
File.write(out+'/completed.json',JSON.pretty_generate(passed:true,results:results))
puts JSON.generate(passed:true,checks:results.size)
