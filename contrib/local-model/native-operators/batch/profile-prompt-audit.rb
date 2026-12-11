require 'json'
require_relative '../clients/actions/human_action_request'
root=ENV.fetch('MLX_DATA_ROOT')+'/runs/qwen35-definition-noop-eval.20261130-122857-7b04f5'
instruction=File.read(root+'/definition-instruction.txt')
profiles=JSON.parse(File.read(root+'/open-profiles.json'))
reference=JSON.parse(File.read(root+'/open-turn-0.request.json')).fetch('cases')
profiles.each do |profile|
  built=HumanActionRequest.build(JSON.generate(source:profile.fetch('source'),request:profile.fetch('turns').first.fetch('request')),instruction)
  raise 'Prompt builder differs from prior actual-state protocol' unless reference.any?{|x|x.fetch('prompt')==built.fetch(:prompt)}
end
puts JSON.generate(passed:true,exact_first_turn_prompts:profiles.size)
