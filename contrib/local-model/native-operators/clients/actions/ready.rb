require_relative 'ready_operator'
begin
 ReadyHumanAction.check(File.expand_path('..',__dir__),verify_base:false)
rescue StandardError=>e
 warn e.message
 exit 2
end
