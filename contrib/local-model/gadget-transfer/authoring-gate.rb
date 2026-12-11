require_relative 'rotary-gate'

module ExhibitAuthoringGate
  module_function

  ALIASES = {
    'ge-lm2500.yaml' => {'assembled' => 'm2500-complete', 'cutaway' => 'm2500-section', 'exploded' => 'm2500-parts'},
    'ge-lm1600.yaml' => {'assembled' => 'training-case', 'cutaway' => 'training-section', 'exploded' => 'training-rack'}
  }.freeze
  FAMILY = 'marine-turbine'.freeze
  MARINE = {family:FAMILY, groups:[FAMILY], aliases:ALIASES, revision:RotaryGate::SCENE_REVISION,
            fixture:File.join(__dir__,'marine-authoring.json')}.freeze

  def freeze(input, plan: MARINE)
    root, gate, validator = input.values_at('data_root', 'gate', 'validator')
    source = RotaryGate.checked_commit
    development = File.join(root, 'runs/qwen35-gadget-authoring.20261130-a')
    prior_lock, prior_review = %w[input-lock.json independent-replay.json].map { |name| File.join(development, name) }
    lock, audit = [prior_lock, prior_review].map { |file| GadgetTransfer.json(file) }
    unless lock.values_at('protocol', 'rotary_opened', 'training_eligible') == ['stock-exhibit', false, false] &&
           audit.values_at('by_status', 'complete_sequences') == [{'accepted' => 12}, 4]
      raise 'The stock-exhibit development selection is missing'
    end
    pins = lock.fetch('files')
    raise 'Different validator from the selection' unless pins.fetch(validator) == GadgetTransfer.hash(validator)
    family, groups, names, revision, source_fixture = plan.values_at(:family,:groups,:aliases,:revision,:fixture)
    rows = GadgetTransfer.json(source_fixture)
    unless rows.size == 6 && rows.map { |row| row.fetch('id') }.uniq.size == 6 &&
           rows.map { |row| row.fetch('family') }.uniq.sort == groups.sort &&
           rows.all? { |row| row.fetch('turns').size == 3 }
      raise 'Unexpected fresh authoring fixture shape'
    end
    Dir.mkdir(gate)
    staged = File.join(gate, 'source')
    scenes = rows.map { |row| row.fetch('source') }.uniq.map do |relative|
      RotaryGate.stage_scene(relative, staged, mapping: names.fetch(File.basename(relative)),revision:revision)
    end
    assets = scenes.flat_map { |scene| RotaryGate.stage_assets(scene.fetch(:staged), staged) + [scene.fetch(:staged)] }.uniq
    fixture = File.join(gate, 'profiles.json')
    File.write(fixture, JSON.pretty_generate(rows))
    GadgetTransfer.profiles(validator, fixture: fixture, source_root: staged).each_value { |item| GadgetTransfer.check_expected(validator, item) }
    files = pins.merge(([fixture,source_fixture,prior_lock,prior_review] + assets).to_h { |file| [file,GadgetTransfer.hash(file)] })
    policy = {
      time: Time.now.utc.iso8601, source: source, family: family, protocol: 'stock-exhibit',
      authored_scene_revision: revision, slayer_release: GadgetTransfer::RELEASE,
      source_scenes: scenes, files: files, planned: 18, required_accepted: 18, training_eligible: false
    }
    File.write(File.join(gate, 'policy.json'), JSON.pretty_generate(policy))
    puts JSON.generate(gate: gate, family: family, planned: 18, inference: false)
  end

  def run(input, plan: MARINE)
    root, gate, output, validator = input.values_at('data_root', 'gate', 'output', 'validator')
    policy_path = File.join(gate, 'policy.json')
    policy = GadgetTransfer.json(policy_path)
    family = plan.fetch(:family)
    unless policy.values_at('source', 'family', 'protocol', 'planned', 'required_accepted', 'training_eligible') ==
           [RotaryGate.checked_commit, family, 'stock-exhibit', 18, 18, false]
      raise 'Frozen authoring policy mismatch'
    end
    pins = policy.fetch('files')
    raise 'Validator is missing from the frozen gate' unless pins.key?(validator)
    pins.each { |file, hash| raise "Frozen input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    fixture = File.join(gate, 'profiles.json')
    identity = pins.fetch(fixture)
    registry = File.join(root, 'gates', '.serial-confirmation-quarantine')
    FileUtils.mkdir_p(registry)
    claim = File.join(registry, "#{identity}.json")
    latch = File.join(gate, 'CONSUMED.json')
    raise 'Authoring attempt directory or latch already exists' if File.exist?(output) || File.exist?(latch)
    receipt = {
      time: Time.now.utc.iso8601, consumed_manifest: File.realpath(fixture), manifest_sha256: identity,
      attempt: output, training_eligible: false
    }
    [claim, latch].each do |path|
      File.open(path, File::WRONLY | File::CREAT | File::EXCL) { |stream| stream.write(JSON.pretty_generate(receipt)) }
    end
    [claim, latch, policy_path].each { |file| pins[file] = GadgetTransfer.hash(file) }
    study = {fixture: fixture, source_root: File.join(gate, 'source'), pins: pins, family: family}
    GadgetTransfer.run({'data_root' => root, 'output' => output, 'validator' => validator,
                        'protocol' => 'stock-exhibit'}, study: study)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  raise ArgumentError, 'Expected absolute authoring gate paths' unless input.is_a?(Hash) &&
    input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }

  case input.keys.sort
  when %w[data_root gate validator] then ExhibitAuthoringGate.freeze(input)
  when %w[data_root gate output validator] then ExhibitAuthoringGate.run(input)
  else raise ArgumentError, 'Unexpected authoring gate inputs'
  end
end
