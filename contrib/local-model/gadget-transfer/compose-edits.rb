require 'bigdecimal'
require_relative 'compose'
require_relative 'rotary-gate'

module CompositionEdits
  module_function

  FIXTURE = File.join(__dir__, 'composition-edits.json').freeze
  PILOT = 'qwen35-gadget-composition-worked-parent.20261130-a'.freeze
  CONFIRMATION_TEMPLATES = GadgetComposition::TEMPLATES.merge(
    'external-gear-pump' => ['power-unit-hardware.yaml', true],
    'centrifugal-service-pump' => ['power-unit-hardware.yaml', true],
    'rotating-electrical-machine' => ['power-unit-hardware.yaml', true],
    'distributor-six' => ['power-unit-hardware.yaml', true]
  ).freeze
  SYSTEM = <<~TEXT.freeze
    Edit the current Slayer gadget display. Reply with one bare JSON object.
    Use {"op":"translate","part":"part-id","delta":[DX,DY,DZ]} to add the signed displacement in metres to one part. Use the part's exact existing ID.
    Use {"op":"view","view":"assembled"} to switch view. Views are assembled, cutaway, exploded.
    Unmentioned parts, axes and properties stay as they are. Reply {} if the requested state already holds or the user asks an informational question.
    Example: If spruce is at [0.12,0,0.03] and the request is "shift spruce by 0.04 m in the negative x direction", output {"op":"translate","part":"spruce","delta":[-0.04,0,0]}.
  TEXT

  def prompt(state, request)
    "<|im_start|>system\n#{SYSTEM}<|im_end|>\n<|im_start|>user\n" \
      "Current display: #{JSON.generate(state)}\nRequest: #{request}<|im_end|>\n" \
      "<|im_start|>assistant\n<think>\n\n</think>\n\n"
  end

  def recipe(document)
    document.fetch('scene').fetch('recipes').fetch('composition').fetch('gadget-assembly')
  end

  def snapshot(scene_path, templates: GadgetComposition::TEMPLATES)
    scene = File.binread(scene_path)
    name = recipe(GadgetScene.document(scene)).fetch('file')
    unless name.match?(/\A[a-z0-9-]+\.assembly\.yaml\z/)
      raise 'Expected an adjacent generated assembly sidecar'
    end
    assembly_path = File.join(File.dirname(scene_path), name)
    assembly = File.binread(assembly_path)
    unless [scene, assembly].all? { |bytes| Psych.dump(GadgetScene.document(bytes)) == bytes }
      raise 'Expected canonical generated source before re-serializing a changed field'
    end
    relative_libraries = GadgetScene.document(assembly).fetch('libraries')
    allowed = templates.values.map(&:first).uniq.map { |file| "libraries/#{file}" }
    unless relative_libraries.uniq == relative_libraries && (relative_libraries - allowed).empty?
      raise 'Generated assembly included a library outside the development catalogue'
    end
    files = [scene_path, assembly_path] + relative_libraries.map { |file| File.join(File.dirname(scene_path), file) }
    {scene: scene, assembly: assembly, files: files, scene_name: File.basename(scene_path), templates: templates}
  end

  def state(snapshot)
    spec = recipe(GadgetScene.document(snapshot.fetch(:scene)))
    assembly = GadgetScene.document(snapshot.fetch(:assembly))
    parts = assembly.fetch('parts').map do |part|
      {'id' => part.fetch('id'), 'template' => part.fetch('use'), 'at' => part.fetch('at')}
    end
    GadgetComposition.canonical({'name' => assembly.fetch('name'), 'view' => spec.fetch('component'), 'parts' => parts},
                                templates: snapshot.fetch(:templates))
  end

  def apply(current, action)
    return current if action.empty?
    case action.fetch('op')
    when 'view'
      view = action.fetch('view')
      unless action.keys.sort == %w[op view] && GadgetComposition::VIEWS.include?(view)
        raise ArgumentError, 'Expected one supported view'
      end
      document = GadgetScene.document(current.fetch(:scene))
      spec = recipe(document)
      return current if view == spec.fetch('component')
      spec['component'] = view
      current.merge(scene: Psych.dump(document))
    when 'translate'
      part, delta = action.values_at('part', 'delta')
      unless action.keys.sort == %w[delta op part] && delta.is_a?(Array) && delta.size == 3 &&
             delta.all? { |value| value.is_a?(Numeric) && value.finite? && value.abs <= 1 }
        raise ArgumentError, 'Expected one part and three finite displacements'
      end
      assembly = GadgetScene.document(current.fetch(:assembly))
      component = assembly.fetch('parts').find { |entry| entry.fetch('id') == part }
      raise ArgumentError, 'Part does not exist in the current display' unless component
      return current if delta.all?(&:zero?)
      component['at'] = component.fetch('at').zip(delta).map do |coordinate, displacement|
        (BigDecimal(coordinate.to_s) + BigDecimal(displacement.to_s)).to_f
      end
      candidate = current.merge(assembly: Psych.dump(assembly))
      state(candidate)
      candidate
    else
      raise ArgumentError, 'Unknown edit'
    end
  end

  def parse(reply)
    unless reply.values_at('completed', 'completionKind', 'routedToNoop') == [true, 'model-eos', false]
      raise ArgumentError, 'Expected a complete native edit proposal'
    end
    raw = reply.fetch('text')
    raise ArgumentError, 'Edit exceeds its byte budget' unless raw.bytesize.between?(2, 512)
    action = JSON.parse(raw, object_class: GadgetScene::UniqueKeys, max_nesting: 4)
    raise ArgumentError, 'Expected an edit object' unless action.is_a?(Hash)
    action
  end

  def stage(validator, current, directory)
    scene_path = File.join(directory, current.fetch(:scene_name))
    scene = current.fetch(:scene)
    assembly_path = File.join(directory, recipe(GadgetScene.document(scene)).fetch('file'))
    libraries = File.join(directory, 'libraries')
    FileUtils.mkdir_p(libraries)
    current.fetch(:files).drop(2).each { |file| FileUtils.cp(file, File.join(libraries, File.basename(file))) }
    File.binwrite(assembly_path, current.fetch(:assembly))
    File.binwrite(scene_path, scene)
    resolved = GadgetScene.load_scene(validator, scene_path, scene)
    unless resolved == {'display' => {'recipe' => 'composition', 'east' => 0, 'north' => 0}}
      raise 'Slayer returned a different display placement'
    end
    [scene_path, assembly_path]
  end

  def inputs(root, validator, gate: nil)
    parent = File.join(root, 'runs', PILOT)
    proof = %w[input-lock independent-replay request scored].to_h { |name| [name, File.join(parent, "#{name}.json")] }
    lock, audit, native, scored = proof.each_value.map { |file| GadgetTransfer.json(file) }
    unless audit.values_at('protocol', 'replies', 'accepted', 'assemblies') == ['worked-example', 12, 12, 10]
      raise 'Expected the independently audited authoring pilot'
    end
    pins = lock.fetch('files')
    raise 'Different validator from the authoring pilot' unless pins.key?(validator)
    profiles = if gate
                 gate_profiles(root, gate, pins)
               else
                 development_profiles(scored, pins)
               end
    proof.each_value { |file| pins[file] = GadgetTransfer.hash(file) }
    [profiles, pins, native.reject { |key, _| key == 'cases' }]
  end

  def development_profiles(scored, pins)
    scores = scored.to_h { |row| [row.fetch('id'), row] }
    pins[FIXTURE] = GadgetTransfer.hash(FIXTURE)
    GadgetTransfer.json(FIXTURE).to_h do |profile|
      id = profile.fetch('id')
      score = scores.fetch(id)
      scene_path, assembly_path = score.fetch('artifact').values_at('scene', 'assembly')
      current = snapshot(scene_path)
      unless score.fetch('accepted') && state(current) == score.fetch('target') && current.fetch(:files)[1] == assembly_path
        raise 'Accepted source assembly differs from the authored target'
      end
      current.fetch(:files).each { |file| pins[file] = GadgetTransfer.hash(file) }
      [id, {turns: profile.fetch('turns'), initial: current}]
    end
  end

  def gate_profiles(root, gate, pins)
    manifest = File.join(gate, 'sequences.json')
    policy_path = File.join(gate, 'policy.json')
    latch = File.join(gate, 'CONSUMED.json')
    identity = GadgetTransfer.hash(manifest)
    claim_path = File.join(root, 'gates/.serial-confirmation-quarantine', "#{identity}.json")
    unless File.binread(latch) == File.binread(claim_path)
      raise 'Local and shared one-use claims differ'
    end
    claim = GadgetTransfer.json(latch)
    policy = GadgetTransfer.json(policy_path)
    unless claim.values_at('consumed_manifest', 'manifest_sha256', 'training_eligible') == [manifest, identity, false] &&
           policy.values_at('planned', 'training_eligible') == [18, false] && policy.fetch('files').fetch(manifest) == identity
      raise 'Unexpected frozen stateful gate'
    end
    pins.merge!(policy.fetch('files'))
    [policy_path, latch, claim_path].each { |file| pins[file] = GadgetTransfer.hash(file) }
    GadgetTransfer.json(manifest).to_h do |profile|
      id = profile.fetch('id')
      scene = File.join(gate, 'sources', "#{id}.set.yaml")
      current = snapshot(scene, templates: CONFIRMATION_TEMPLATES)
      unless state(current) == GadgetComposition.canonical(profile.fetch('initial'), templates: CONFIRMATION_TEMPLATES) &&
             current.fetch(:files).all? { |file| pins.key?(file) }
        raise 'Sealed source assembly differs from its authored initial state'
      end
      [id, {turns: profile.fetch('turns'), initial: current}]
    end
  end

  def preflight(validator, profiles, output)
    profiles.sum do |id, profile|
      current = profile.fetch(:initial)
      stage(validator, current, File.join(output, id, 'source'))
      profile.fetch(:turns).each_with_index do |turn, index|
        current = apply(current, turn.fetch('target'))
        stage(validator, current, File.join(output, id, "gold-#{index + 1}"))
      end.size
    end
  end

  def record(validator, current, turn, reply, directory)
    return [{status: 'blocked'}, nil] unless current
    source = state(current)
    expected = apply(current, turn.fetch('target'))
    target = state(expected)
    fields = {source: source, target: target, raw: reply.fetch('text')}
    begin
      action = parse(reply)
      proposed = apply(current, action)
      actual = state(proposed)
      fields.merge!(action: action, actual: actual)
      unless actual == target && proposed.values_at(:scene, :assembly) == expected.values_at(:scene, :assembly)
        raise ArgumentError, 'The edit did not reach the exact requested state with unrelated fields preserved'
      end
      scene, assembly = stage(validator, proposed, directory)
      [fields.merge(status: 'accepted', scene: scene, assembly: assembly, no_change: proposed.equal?(current)), proposed]
    rescue KeyError, JSON::ParserError, ArgumentError => error
      [fields.merge(status: 'failed', error: error.message), nil]
    end
  end

  def run(input, gate: nil)
    root, output, validator = input.values_at('data_root', 'output', 'validator')
    commit = RotaryGate.checked_commit
    profiles, pins, native = inputs(root, validator, gate: gate)
    pins.each { |file, hash| raise "Source input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    counts = profiles.values.map { |profile| profile.fetch(:turns).size }.uniq
    unless profiles.size == (gate ? 6 : 4) && counts == [3]
      raise 'Unexpected sequence count or length'
    end
    Dir.mkdir(output)
    checked = preflight(validator, profiles, File.join(output, 'preflight'))
    File.write(File.join(output, 'input-lock.json'), JSON.pretty_generate(
      source: commit, files: pins, planned: checked, source_pilot: PILOT, gate: gate, training_eligible: false
    ))
    binary = pins.keys.find { |file| File.basename(file) == 'noop-generate' }
    active = profiles.transform_values { |profile| profile.fetch(:initial) }
    rows = []
    done = 0
    label = 'Slayer generated assembly edit sequences'
    GadgetComposition.progress(root, label, done, checked)
    counts.first.times do |index|
      folder = File.join(output, "turn-#{index + 1}")
      Dir.mkdir(folder)
      cases = active.each_with_object([]) do |(id, snapshot), reached|
        next unless snapshot
        query = profiles.fetch(id).fetch(:turns).fetch(index).fetch('request')
        reached << {id: id, prompt: prompt(state(snapshot), query), maxTokens: 96}
      end
      replies = if cases.empty?
                  {}
                else
                  GadgetTransfer.native(binary, native.transform_keys(&:to_sym).merge(cases: cases), folder) do
                    done += 1
                    GadgetComposition.progress(root, label, done, checked)
                  end
                end
      active.each_key do |id|
        turn = profiles.fetch(id).fetch(:turns).fetch(index)
        receipt, active[id] = record(validator, active[id], turn, replies[id], File.join(folder, id))
        rows << receipt.merge(id: id, turn: index + 1, request: turn.fetch('request'))
      end
      File.write(File.join(output, 'turns.json'), JSON.pretty_generate(rows))
    end
    pins.each { |file, hash| raise "Source input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    report = {
      time: Time.now.utc.iso8601, source: commit, planned: checked, replies: done,
      statuses: rows.group_by { |row| row.fetch(:status) }.transform_values(&:size),
      complete_sequences: active.values.compact.size, training_eligible: false
    }
    File.write(File.join(output, 'completed.json'), JSON.pretty_generate(report))
    GadgetComposition.progress(root, label, done, done) if done < checked
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  unless input.keys.sort == %w[data_root output validator] && input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
    raise ArgumentError, 'Expected absolute data_root, output and validator'
  end
  CompositionEdits.run(input)
end
