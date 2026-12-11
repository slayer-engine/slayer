require 'tmpdir'
require_relative 'compose-edits'

module CompositionEditConfirmation
  module_function

  FIXTURE = File.join(__dir__, 'composition-edit-families.json').freeze
  GROUPS = {
    'service-pumps' => %w[external-gear-pump centrifugal-service-pump],
    'electrical-cutaways' => %w[rotating-electrical-machine distributor-six]
  }.freeze
  OPEN_EDIT = 'qwen35-gadget-composition-edits.20261130-b'.freeze

  def stage_sources(gate, validator)
    rows = GadgetTransfer.json(FIXTURE)
    families = rows.group_by { |profile| profile.fetch('family') }
    unless families.keys.sort == GROUPS.keys.sort && families.values.all? { |profiles| profiles.size == 3 } &&
           rows.map { |profile| profile.fetch('id') }.uniq.size == 6
      raise 'Expected six unique profiles from two complete families'
    end
    templates = CompositionEdits::CONFIRMATION_TEMPLATES
    source = File.join(GadgetTransfer::REPOSITORY, 'manufacture/propulsion/libraries/power-unit-hardware.yaml')
    original = File.join(gate, 'sources')
    libraries = File.join(original, 'libraries')
    FileUtils.mkdir_p(libraries)
    FileUtils.cp(source, libraries)
    profiles = rows.to_h do |row|
      id, family, target, turns = row.values_at('id', 'family', 'initial', 'turns')
      initial = GadgetComposition.canonical(target, templates: templates)
      names = initial.fetch('parts').map { |part| part.fetch('template') }
      unless GadgetComposition::NAME.match?(id) && turns.size == 3 && (names - GROUPS.fetch(family)).empty?
        raise 'Unexpected held-out source or sequence'
      end
      proof = GadgetComposition.materialize(initial, File.join(original, id), validator, templates: templates)
      current = CompositionEdits.snapshot(proof.fetch(:scene), templates: templates)
      raise 'Compiled initial assembly differs' unless CompositionEdits.state(current) == initial
      [id, {initial: current, turns: turns}]
    end
    gold = Dir.mktmpdir('edit-gold-', gate) { |stage| CompositionEdits.preflight(validator, profiles, stage) }
    raise 'Expected all eighteen gold states to compile' unless gold == 18
    inputs = profiles.values.flat_map { |profile| profile.fetch(:initial).fetch(:files) }
    [families.transform_values(&:size), [source, *inputs].uniq]
  end

  def freeze(input)
    root, gate, validator = input.values_at('data_root', 'gate', 'validator')
    source = RotaryGate.checked_commit
    directory = File.join(root, 'runs', OPEN_EDIT)
    audit_file = File.join(directory, 'independent-replay.json')
    audit = GadgetTransfer.json(audit_file)
    unless audit.values_at('replies', 'statuses', 'complete_sequences', 'training_eligible') == [12, {'accepted' => 12}, 4, false]
      raise 'Stateful development replay did not qualify this candidate'
    end
    locks = GadgetTransfer.json(File.join(directory, 'input-lock.json')).fetch('files')
    raise 'Different validator from the verified open run' unless locks.fetch(validator) == GadgetTransfer.hash(validator)
    request_hash = ->(text) { Digest::SHA256.hexdigest(text.downcase.gsub(/\s+/, ' ').strip) }
    used_requests = GadgetTransfer.json(File.join(directory, 'turns.json')).map { |row| request_hash.call(row.fetch('request')) }
    gate_requests = GadgetTransfer.json(FIXTURE).flat_map { |row| row.fetch('turns').map { |turn| request_hash.call(turn.fetch('request')) } }
    unless gate_requests.uniq.size == 18 && (gate_requests & used_requests).empty?
      raise 'Fresh stateful requests overlap the development replay'
    end
    Dir.mkdir(gate)
    families, files = stage_sources(gate, validator)
    manifest = File.join(gate, 'sequences.json')
    FileUtils.cp(FIXTURE, manifest)
    evidence = [FIXTURE, manifest, validator, audit_file, File.join(directory, 'input-lock.json'), *files]
    case_policy = {
      time: Time.now.utc.iso8601, source: source, families: families, planned: 18, complete_sequences_required: 6,
      files: evidence.to_h { |file| [file, GadgetTransfer.hash(file)] }, training_eligible: false
    }
    File.write(File.join(gate, 'policy.json'), JSON.pretty_generate(case_policy))
    puts JSON.generate(gate: gate, planned: 18, families: families, gold_compiled: 18, inference: false)
  end

  def run(input)
    root, gate, output, validator = input.values_at('data_root', 'gate', 'output', 'validator')
    policy = GadgetTransfer.json(File.join(gate, 'policy.json'))
    unless policy.values_at('source', 'planned', 'complete_sequences_required', 'training_eligible') ==
           [RotaryGate.checked_commit, 18, 6, false]
      raise 'Frozen stateful gate policy differs'
    end
    files = policy.fetch('files')
    raise 'Validator changed' unless files.key?(validator)
    files.each { |file, hash| raise "Changed frozen stateful input: #{file}" unless GadgetTransfer.hash(file) == hash }
    raise 'Output directory already exists' if File.exist?(output)
    manifest = File.join(gate, 'sequences.json')
    identity = files.fetch(manifest)
    registry = File.join(root, 'gates/.serial-confirmation-quarantine')
    FileUtils.mkdir_p(registry)
    paths = [File.join(registry, "#{identity}.json"), File.join(gate, 'CONSUMED.json')]
    claim = {time: Time.now.utc.iso8601, consumed_manifest: File.realpath(manifest), manifest_sha256: identity,
             attempt: output, training_eligible: false}
    paths.each do |file|
      File.open(file, File::WRONLY | File::CREAT | File::EXCL) { |stream| stream.write(JSON.pretty_generate(claim)) }
    end
    CompositionEdits.run(input, gate: gate)
  end

  def report(input)
    gate, output = input.values_at('gate', 'audit')
    manifest = File.join(gate, 'sequences.json')
    claim = GadgetTransfer.json(File.join(gate, 'CONSUMED.json'))
    unless claim.values_at('attempt', 'consumed_manifest', 'manifest_sha256', 'training_eligible') ==
           [output, manifest, GadgetTransfer.hash(manifest), false]
      raise 'Audited run and consumed gate differ'
    end
    profiles = GadgetTransfer.json(manifest).group_by { |row| row.fetch('family') }
    all = GadgetTransfer.json(File.join(output, 'turns.json')).group_by { |row| row.fetch('id') }
    audit = GadgetTransfer.json(File.join(output, 'independent-replay.json'))
    families = profiles.transform_values do |group|
      trials = group.map { |row| all.fetch(row.fetch('id')) }
      accepted = trials.flatten.count { |row| row.fetch('status') == 'accepted' }
      {accepted: accepted, planned: 9, complete_sequences: trials.count { |turns| turns.all? { |row| row.fetch('status') == 'accepted' } }}
    end
    accepted, complete = %i[accepted complete_sequences].map { |key| families.values.sum { |value| value.fetch(key) } }
    unless audit.values_at('replies', 'complete_sequences') == [all.values.flatten.count { |row| row.fetch('status') != 'blocked' }, complete] &&
           audit.fetch('statuses').fetch('accepted', 0) == accepted
      raise 'Grouped family results disagree with the independent replay'
    end
    result = {time: Time.now.utc.iso8601, manifest_sha256: claim.fetch('manifest_sha256'), accepted: accepted,
              planned: 18, complete_sequences: complete, families: families, passed: accepted == 18 && complete == 6,
              verified_inputs: audit.fetch('verified_inputs'), training_eligible: false}
    File.open(File.join(output, 'family-comparison.json'), File::WRONLY | File::CREAT | File::EXCL) do |file|
      file.write(JSON.pretty_generate(result))
    end
    puts JSON.generate(result)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  raise ArgumentError, 'Expected absolute paths' unless input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  case input.keys.sort
  when %w[data_root gate validator] then CompositionEditConfirmation.freeze(input)
  when %w[data_root gate output validator] then CompositionEditConfirmation.run(input)
  when %w[audit gate] then CompositionEditConfirmation.report(input)
  else raise ArgumentError, 'Unexpected stateful confirmation inputs'
  end
end
