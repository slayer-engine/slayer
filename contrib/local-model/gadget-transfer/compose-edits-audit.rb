require_relative 'compose-edits'

input = JSON.parse(STDIN.read(8193))
unless input.keys.sort == %w[data_root run validator] && input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  raise ArgumentError, 'Expected absolute data_root, run and validator'
end
root, run, validator = input.values_at('data_root', 'run', 'validator')
lock, scored, complete = %w[input-lock turns completed].map { |name| GadgetTransfer.json(File.join(run, "#{name}.json")) }
gate = lock['gate']
profiles, pins, config = CompositionEdits.inputs(root, validator, gate: gate)
planned = (gate ? 6 : 4) * 3
unless lock.fetch('files') == pins && lock.fetch('planned') == planned && lock.fetch('training_eligible') == false
  raise 'Stateful run inputs differ from the pinned authoring pilot'
end
pins.each { |file, hash| raise "Changed archive input: #{file}" unless GadgetTransfer.hash(file) == hash }
current = profiles.transform_values { |profile| profile.fetch(:initial) }
count = 0
statuses = Hash.new(0)
3.times do |index|
  folder = File.join(run, "turn-#{index + 1}")
  allowed = current.keys.select { |id| current[id] }
  requests = {}
  responses = {}
  unless allowed.empty?
    request = GadgetTransfer.json(File.join(folder, 'request.json'))
    terminal = GadgetTransfer.json(File.join(folder, 'terminal.json'))
    cases = request.fetch('cases')
    replies = File.readlines(File.join(folder, 'raw.jsonl')).map { |line| JSON.parse(line) }
    requests = cases.to_h { |row| [row.fetch('id'), row] }
    responses = replies.to_h { |row| [row.fetch('caseID'), row] }
    unless request.reject { |key, _| key == 'cases' } == config && allowed == requests.keys &&
           allowed == responses.keys && cases.size == allowed.size && replies.size == allowed.size &&
           terminal.values_at('exitstatus', 'termsig') == [0, nil]
      raise 'Raw reply, native request, or terminal does not match reached cases'
    end
  end
  current.each_key do |id|
    row = scored.fetch(index * profiles.size + profiles.keys.index(id))
    turn = profiles.fetch(id).fetch(:turns).fetch(index)
    query = turn.fetch('request')
    raise 'Misidentified sequential turn' unless row.values_at('id', 'turn', 'request') == [id, index + 1, query]
    source = current[id]
    status = row.fetch('status')
    statuses[status] += 1
    unless source
      raise 'Blocked turn has native work or an accepted snapshot' unless status == 'blocked' && !responses.key?(id) && !row.key?('scene')
      next
    end
    count += 1
    view = CompositionEdits.state(source)
    native = responses.fetch(id)
    expected = CompositionEdits.apply(source, turn.fetch('target'))
    unless requests.fetch(id).values_at('prompt','maxTokens') == [CompositionEdits.prompt(view, query),96] &&
           row.values_at('source','target','raw') == [view, CompositionEdits.state(expected), native.fetch('text')] &&
           native.fetch('variant') == 'disabled'
      raise 'The next request did not use the actual prior accepted state'
    end
    proposed = begin
      CompositionEdits.apply(source, CompositionEdits.parse(native))
    rescue ArgumentError, KeyError, JSON::ParserError
      nil
    end
    matches = proposed && proposed.values_at(:scene, :assembly) == expected.values_at(:scene, :assembly)
    unless matches
      raise 'A non-matching proposal advanced the scene' unless status == 'failed' && !row.key?('scene')
      current[id] = nil
      next
    end
    scene = File.join(folder, id, source.fetch(:scene_name))
    physical = CompositionEdits.snapshot(scene, templates: source.fetch(:templates))
    unchanged_libraries = physical.fetch(:files).drop(2).map { |file| GadgetTransfer.hash(file) } ==
      source.fetch(:files).drop(2).map { |file| GadgetTransfer.hash(file) }
    model_state = GadgetScene.load_scene(validator, scene, physical.fetch(:scene))
    unless status == 'accepted' && [scene, physical.fetch(:files)[1]] == row.values_at('scene', 'assembly') &&
           physical.values_at(:scene, :assembly) == expected.values_at(:scene, :assembly) &&
           row.fetch('no_change') == expected.equal?(source) &&
           unchanged_libraries && model_state == {'display' => {'recipe' => 'composition', 'east' => 0, 'north' => 0}}
      raise 'Accepted artifacts do not reproduce the exact preserved scene'
    end
    current[id] = physical
  end
end
complete_sequences = current.values.compact.size
unless scored.size == planned && complete.values_at('planned', 'replies', 'statuses', 'complete_sequences') == [planned, count, statuses, complete_sequences]
  raise 'Terminal totals disagree with raw replay'
end
report = {time: Time.now.utc.iso8601, source: lock.fetch('source'), replies: count, statuses: statuses,
          complete_sequences: complete_sequences, verified_inputs: pins.size, training_eligible: false}
File.open(File.join(run, 'independent-replay.json'), File::WRONLY | File::CREAT | File::EXCL) do |file|
  file.write(JSON.pretty_generate(report))
end
puts JSON.generate(report)
