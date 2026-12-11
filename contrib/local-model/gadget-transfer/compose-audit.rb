require_relative 'compose'

input = JSON.parse(STDIN.read(8193))
raise ArgumentError, 'Expected absolute run and validator paths' unless input.keys.sort == %w[run validator] &&
  input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
run, validator = input.values_at('run', 'validator')
lock, done, scored, request, terminal = %w[input-lock.json completed.json scored.json request.json terminal.json].map do |file|
  GadgetTransfer.json(File.join(run, file))
end
pins = lock.fetch('files')
raise 'Validator missing from the lock' unless pins.key?(validator)
pins.each { |path, digest| raise "Changed composition input: #{path}" unless GadgetTransfer.hash(path) == digest }
protocol = lock.fetch('protocol', 'baseline')
fixture_path = lock.fetch('fixture', GadgetComposition::FIXTURE)
raise 'Fixture missing from input lock' unless pins.key?(fixture_path)
fixture = GadgetTransfer.json(fixture_path)
catalogues = {'family-confirmation' => GadgetComposition::CONFIRMATION_TEMPLATES,
              'efficiency-confirmation' => GadgetComposition::EFFICIENCY_TEMPLATES}
confirmation = catalogues.key?(lock['dataset'])
templates = catalogues.fetch(lock['dataset'], GadgetComposition::TEMPLATES)
raise 'Confirmation scope disagrees' unless done.fetch('fresh_gate_used') == confirmation
actual = File.readlines(File.join(run, 'raw.jsonl')).map { |line| JSON.parse(line) }
requests = request.fetch('cases')
total = fixture.size
unless [actual.size, scored.size, requests.size, done.fetch('planned')].all? { |size| size == total } &&
       terminal.values_at('exitstatus', 'termsig') == [0, nil] &&
       request.fetch('variants') == [{'name' => 'disabled'}]
  raise 'Raw cases, mode or process terminal differ'
end
success = 0
assemblies = 0
fixture.zip(scored, actual, requests).each do |case_data, verdict, reply, request_case|
  id = case_data.fetch('id')
  unless [verdict.fetch('id'), reply.fetch('caseID'), request_case.fetch('id')].all? { |value| value == id } &&
         verdict.fetch('actual') == reply.fetch('text') &&
         request_case.fetch('prompt') == GadgetComposition.prompt(case_data.fetch('request'), protocol, templates: templates)
    raise 'Request, reply or verdict identity differs'
  end
  reference = GadgetComposition.canonical(case_data.fetch('target'), templates: templates)
  verified = begin
    action = GadgetComposition.evaluate(reply, templates: templates, protocol: protocol, request: case_data.fetch('request'))
    if verdict.key?('effective_action') && action != verdict.fetch('effective_action')
      raise 'Saved grounded action differs from replay'
    end
    action == reference
  rescue ArgumentError, KeyError, JSON::ParserError
    false
  end
  raise "Verdict differs from replay: #{id}" unless verified == verdict.fetch('accepted')
  next unless verified
  success += 1
  next if reference.empty?

  scene, assembly = verdict.fetch('artifact').values_at('scene','assembly')
  expected_path = File.join(run, 'scenes', "reference-#{id}.assembly.yaml")
  raise 'Compiled parts differ from the independent target' unless File.binread(expected_path) == File.binread(assembly)
  state = GadgetScene.load_scene(validator, scene, File.binread(scene))
  raise 'Composed scene lost its exhibit' unless state == {'display'=>{'recipe'=>'composition','east'=>0,'north'=>0}}
  assemblies += 1
end
raise 'Terminal composition totals disagree' unless done.values_at('accepted', 'assemblies') == [success, assemblies]
report = {time: Time.now.utc.iso8601, protocol: protocol, verified_inputs: pins.size, replies: total, accepted: success, assemblies: assemblies}
File.open(File.join(run, 'independent-replay.json'), File::WRONLY | File::CREAT | File::EXCL) { |file| file.write(JSON.pretty_generate(report)) }
puts JSON.generate(report)
