require 'tmpdir'
require_relative 'compose-repair'

input = JSON.parse(STDIN.read(8193))
unless input.keys.sort == %w[data_root run validator] && input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  raise ArgumentError, 'Expected absolute data_root, run and validator paths'
end
root, run, validator = input.values_at('data_root','run','validator')
lock, planned, report = %w[input-lock plans completed].map { |name| GadgetTransfer.json(File.join(run,"#{name}.json")) }
pins = lock.fetch('files')
raise 'Unpinned verifier' unless pins.key?(validator)
pins.each { |file, hash| raise "Changed repair input: #{file}" unless GadgetTransfer.hash(file) == hash }
_, runtime, assets = CompositionRepair.inputs(root,validator)
plans = Dir.mktmpdir('repair-audit-',run) do |proof|
  rows, = CompositionRepair.preflight(proof,validator,assets,pins.dup)
  raise 'Gold source or diagnostic changed' unless JSON.parse(JSON.generate(rows)) == planned
  rows
end
counts = CompositionRepair::ARMS.to_h do |arm|
  dir = File.join(run,arm)
  request, terminal, scores = %w[request terminal scored].map { |name| GadgetTransfer.json(File.join(dir,"#{name}.json")) }
  raw = File.readlines(File.join(dir,'raw.jsonl')).map { |line| JSON.parse(line) }
  requests = request.fetch('cases')
  unless [raw.size,scores.size,requests.size].all? { |size| size == plans.size } &&
         request.reject { |key,_| key == 'cases' } == runtime.transform_keys(&:to_s) &&
         terminal.values_at('exitstatus','termsig') == [0,nil]
    raise 'Changed native settings or incomplete evidence'
  end
  pairs = plans.zip(requests,raw,scores).map do |row, query, reply, score|
    id = row.fetch(:id)
    unless [query.fetch('id'),reply.fetch('caseID'),score.fetch('id')].all? { |value| value == id } &&
           query.values_at('prompt','maxTokens') == [CompositionRepair.prompt(row,arm),arm == 'patch' ? 72 : 128] &&
           reply.fetch('text') == score.fetch('raw') && reply.fetch('variant') == 'disabled'
      raise 'Raw repair or exact prompt differs from the recorded case'
    end
    action, patch = begin
      CompositionRepair.evaluate(reply,row,arm)
    rescue ArgumentError, KeyError, JSON::ParserError
      [nil,nil]
    end
    accepted = action == row.fetch(:target)
    raise 'Raw repair verdict changed' unless score.fetch('accepted') == accepted
    if accepted
      scene, assembly = score.fetch('artifact').values_at('scene','assembly')
      reference = File.join(run,'scenes',"reference-#{id}.assembly.yaml")
      unless patch == score.fetch('patch') && File.binread(assembly) == File.binread(reference) &&
             GadgetScene.load_scene(validator,scene,File.binread(scene)) == {'display'=>{'recipe'=>'composition','east'=>0,'north'=>0}}
        raise 'Verified repair changed the intended assembly or failed Slayer verification'
      end
    end
    [id,{accepted:accepted, tokens:reply.fetch('modelGeneratedTokens').size, decode_ms:reply.fetch('decodeMilliseconds'), patch:patch}]
  end
  [arm,pairs.to_h]
end
summary = counts.transform_values { |arm| arm.values.count { |row| row.fetch(:accepted) } }
unless report.values_at('tested','planned_per_arm','replies','training_eligible') ==
       [summary,plans.size,plans.size * counts.size,false]
  raise 'Repair total differs from independent native replay'
end
matched = plans.select do |row|
  row.fetch(:target) != row.fetch(:draft) && counts.values.all? { |arm| arm.fetch(row.fetch(:id)).fetch(:accepted) }
end.map { |row| row.fetch(:id) }
timing = counts.transform_values do |arm|
  {tokens:matched.sum { |id| arm.fetch(id).fetch(:tokens) },decode_ms:matched.sum { |id| arm.fetch(id).fetch(:decode_ms) }}
end
raw_outcomes = counts.values.first.keys.to_h do |id|
  [id,counts.transform_values { |arm| arm.fetch(id).fetch(:accepted) }]
end
controls = plans.select { |row| row.fetch(:target) == row.fetch(:draft) }.map { |row| row.fetch(:id) }
receipt = {time:Time.now.utc.iso8601,source:lock.fetch('source'),accepted:summary,replies:report.fetch('replies'),
           matched_correct_repairs:matched.size,native_over_matched_repairs:timing,raw_outcomes:raw_outcomes,
           empty_patch_controls:controls.count { |id| counts.fetch('patch').fetch(id).fetch(:patch) == {} },
           verified_inputs:pins.size,training_eligible:false}
File.open(File.join(run,'independent-comparison.json'),File::WRONLY|File::CREAT|File::EXCL) { |file| file.write(JSON.pretty_generate(receipt)) }
puts JSON.generate(receipt.reject { |key,_| key == :raw_outcomes })
