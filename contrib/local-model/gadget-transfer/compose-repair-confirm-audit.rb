require_relative 'compose-repair-confirm'

input = JSON.parse(STDIN.read(8193))
unless input.keys.sort == %w[data_root run validator] && input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  raise ArgumentError, 'Expected absolute data_root, run and validator paths'
end
root, run, validator = input.values_at('data_root','run','validator')
lock, request, terminal, completed, scores = %w[input-lock request terminal completed scored].map do |name|
  GadgetTransfer.json(File.join(run,"#{name}.json"))
end
gate, manifest, pins = lock.values_at('gate','manifest','files')
raise 'Unpinned repair verifier' unless pins.key?(validator)
pins.each { |file, hash| raise "Changed one-use repair input: #{file}" unless GadgetTransfer.hash(file) == hash }
digest = pins.fetch(manifest)
consumed = File.join(gate,'CONSUMED.json')
claim = GadgetTransfer.json(consumed)
shared = File.join(root,'gates/.serial-confirmation-quarantine',"#{digest}.json")
unless File.binread(consumed) == File.binread(shared) &&
       claim.values_at('manifest_sha256','consumed_manifest','attempt','training_eligible') == [digest,manifest,run,false]
  raise 'The shared consumption record differs'
end
rows = GadgetTransfer.json(manifest).map { |row| row.transform_keys(&:to_sym) }
cases = request.fetch('cases')
raw = File.readlines(File.join(run,'raw.jsonl')).map { |line| JSON.parse(line) }
_, native, = CompositionRepair.inputs(root,validator)
unless terminal.values_at('exitstatus','termsig') == [0,nil] &&
       request.reject { |key,_| key == 'cases' } == native.transform_keys(&:to_s) &&
       [rows,cases,raw,scores].all? { |list| list.size == 10 }
  raise 'Missing raw replies or frozen model receipt'
end
templates = GadgetRepairConfirmation::TEMPLATES
results = rows.zip(cases,raw,scores).map do |row, query, reply, score|
  id = row.fetch(:id)
  unless [query.fetch('id'),reply.fetch('caseID'),score.fetch('id')].all? { |name| id == name } &&
         query.values_at('prompt','maxTokens') == [CompositionRepair.prompt(row,'recompose',templates:templates),128] &&
         reply.fetch('variant') == 'disabled' && reply.fetch('text') == score.fetch('raw')
    raise 'Repaired evidence has different input or output'
  end
  intended = begin
    GadgetComposition.evaluate(reply,templates:templates)
  rescue ArgumentError, JSON::ParserError, KeyError
    nil
  end
  verdict = GadgetRepairConfirmation.judge(row,intended)
  observed = verdict.fetch(:outcome)
  accepted = observed == row.fetch(:expected)
  unless score.values_at('outcome','patch','accepted') == [observed,verdict.fetch(:patch),accepted]
    raise 'Repair decision differs in independent replay'
  end
  if verdict.fetch(:action)
    scene, assembly = score.fetch('artifact').values_at('scene','assembly')
    gold = File.join(gate,'scenes',"reference-#{id}.assembly.yaml")
    unless File.binread(assembly) == File.binread(gold) &&
           GadgetScene.load_scene(validator,scene,File.binread(scene)) == {'display'=>{'recipe'=>'composition','east'=>0,'north'=>0}}
      raise 'Repaired artifact changed a protected field'
    end
  elsif score.fetch('artifact')
    raise 'Declined or failed proposal wrote an assembly'
  end
  {id:id,family:row.fetch(:family),outcome:observed,accepted:accepted}
end
accepted = results.count { |row| row.fetch(:accepted) }
unless completed.values_at('accepted','generated','consumed_manifest','training_eligible') == [accepted,raw.size,digest,false]
  raise 'Independent repair totals differ'
end
families = results.group_by { |row| row.fetch(:family) }.transform_values do |group|
  {accepted:group.count { |row| row.fetch(:accepted) },planned:group.size}
end
counts = results.group_by { |row| row.fetch(:outcome) }.transform_values(&:size)
report = {time:Time.now.utc.iso8601,manifest_sha256:digest,accepted:accepted,raw_replies:raw.size,
          by_family:families,outcomes:counts,verified_inputs:pins.size,passed:accepted==10,training_eligible:false}
File.open(File.join(run,'independent-replay.json'),File::WRONLY|File::CREAT|File::EXCL) { |file| file.write(JSON.pretty_generate(report)) }
puts JSON.generate(report)
