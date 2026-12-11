require 'tmpdir'
require_relative 'compose'
require_relative 'rotary-gate'

module CompositionConfirmation
  module_function

  FIXTURE = File.join(__dir__, 'composition-families.json').freeze
  FAMILIES = {
    'radial-linkage' => %w[radial-master-rod radial-link-rod],
    'opposed-piston' => %w[opposed-diesel-piston opposed-diesel-wet-liner]
  }.freeze

  def preflight(output, validator)
    source = RotaryGate.checked_commit
    rows = GadgetTransfer.json(FIXTURE)
    groups = rows.group_by { |row| row.fetch('family') }
    unless groups.keys.sort == FAMILIES.keys.sort && groups.values.all? { |group| group.size == 5 } &&
           rows.map { |row| row.fetch('id') }.uniq.size == 10
      raise 'Expected two whole families with five distinct requests each'
    end
    library_root = File.join(GadgetTransfer::REPOSITORY, 'manufacture/propulsion/libraries')
    templates = GadgetComposition::CONFIRMATION_TEMPLATES
    library_names = templates.values.map(&:first).uniq.sort
    libraries = library_names.map { |name| File.join(library_root, name) }
    count = 0
    Dir.mktmpdir('compose-gold-', output) do |proof|
      staged = File.join(proof, 'libraries')
      Dir.mkdir(staged)
      libraries.each { |file| FileUtils.cp(file, staged) }
      groups.each do |family, group|
        actions = group.map do |row|
          target = GadgetComposition.canonical(row.fetch('target'), templates: templates)
          next target if target.empty?
          used = target.fetch('parts').map { |part| part.fetch('template') }
          raise 'Unexpected template family' unless (used - FAMILIES.fetch(family)).empty?
          GadgetComposition.materialize(target, File.join(proof, row.fetch('id')), validator, templates: templates)
          count += 1
          target
        end
        raise 'Expected one informational request per family' unless actions.count(&:empty?) == 1
      end
    end
    raise 'Incomplete gold preflight' unless count == 8
    paths = [FIXTURE, validator, *libraries]
    {source: source, compiled: count, families: groups.transform_values(&:size),
     files: paths.to_h { |file| [file, GadgetTransfer.hash(file)] }, training_eligible: false}
  end

  def read_arm(directory)
    lock, request, audit, scored, complete = %w[input-lock request independent-replay scored completed].map do |name|
      GadgetTransfer.json(File.join(directory, "#{name}.json"))
    end
    count = scored.count { |row| row.fetch('accepted') }
    adapter = request.fetch('adapter')
    weight = File.join(adapter, 'adapters.safetensors')
    receipt_adapter = complete.fetch('tested_adapter', adapter)
    unless audit.values_at('replies', 'accepted', 'protocol') == [scored.size, count, lock.fetch('protocol')] &&
           !complete.fetch('fresh_gate_used') && receipt_adapter == adapter &&
           lock.fetch('files').fetch(weight) == GadgetTransfer.hash(weight)
      raise 'A nomination arm lacks a consistent development audit'
    end
    {request: request, protocol: lock.fetch('protocol'), scores: scored}
  end

  def paired(reference, candidate)
    old, new = [reference, candidate].map { |arm| arm.fetch(:scores) }
    raise 'Unmatched case count' unless old.size == new.size
    old.zip(new).map do |before, after|
      fields = %w[id target]
      raise 'Case or target changed between arms' unless before.values_at(*fields) == after.values_at(*fields)
      [before.fetch('id'), before.fetch('accepted'), after.fetch('accepted')]
    end
  end

  def verify_selection(input)
    root = input.fetch('data_root')
    trials = File.join(root, 'runs')
    directories = [
      File.join(trials, 'qwen35-gadget-composition-weights-parent.20261130-a'),
      input.fetch('candidate'),
      File.join(trials, 'qwen35-gadget-composition.20261130-lowercase-example'),
      input.fetch('retention')
    ]
    unless directories.all? { |dir| File.realpath(dir) == dir && dir.start_with?("#{trials}/qwen35-gadget-composition") }
      raise 'Expected shared composition run directories'
    end
    dev_ref, dev_new, retention_ref, retention_new = directories.map { |dir| read_arm(dir) }
    same_config = dev_new.fetch(:protocol) == retention_new.fetch(:protocol) &&
      dev_new.fetch(:request).fetch('adapter') == retention_new.fetch(:request).fetch('adapter')
    same_model = [dev_ref, dev_new, retention_ref, retention_new].map do |arm|
      arm.fetch(:request).values_at('model', 'cacheBytes', 'variants')
    end.uniq.size == 1
    raise 'Development arms used different model settings' unless same_config && same_model
    dev, retention = [paired(dev_ref, dev_new), paired(retention_ref, retention_new)]
    unless dev.size == 12 && dev.count(&:last) >= 10 && dev.any? { |_, before, after| !before && after } &&
           retention.size == 6 && (dev + retention).none? { |_, before, after| before && !after }
      raise 'Open selection did not earn the one-use family gate'
    end
    adapter = dev_new.fetch(:request).fetch('adapter')
    reference = dev_ref.fetch(:request).fetch('adapter')
    unless adapter == reference
      trial = input.fetch('adapter_trial')
      raise 'Adapter trial does not match selected weights' unless adapter == File.join(trial, 'adapter')
    end
    pins = directories.flat_map do |dir|
      %w[input-lock request independent-replay scored completed].map { |name| File.join(dir, "#{name}.json") }
    end
    {reference: {protocol: dev_ref.fetch(:protocol), adapter: reference},
     candidate: {protocol: dev_new.fetch(:protocol), adapter: adapter},
     evidence: pins.to_h { |file| [file, GadgetTransfer.hash(file)] }}
  end

  def freeze(input)
    gate = input.fetch('gate')
    selection = verify_selection(input)
    Dir.mkdir(gate)
    proof = preflight(gate, input.fetch('validator'))
    manifest = File.join(gate, 'composition-families.json')
    FileUtils.cp(FIXTURE, manifest)
    files = proof.fetch(:files).merge(selection.fetch(:evidence), manifest => GadgetTransfer.hash(manifest))
    policy = proof.merge(selection.reject { |key, _| key == :evidence }, files: files,
                         planned_per_arm: 10, required_candidate_accepted: 10, minimum_repairs: 1,
                         maximum_regressions: 0, adapter_trial: input['adapter_trial'])
    File.write(File.join(gate, 'policy.json'), JSON.pretty_generate(policy))
    puts JSON.generate(gate: gate, planned_per_arm: 10, families: proof.fetch(:families), inference: false)
  end

  def run(input)
    gate, output, root, validator = input.values_at('gate', 'output', 'data_root', 'validator')
    policy_path = File.join(gate, 'policy.json')
    policy = GadgetTransfer.json(policy_path)
    unless policy.values_at('source', 'planned_per_arm', 'required_candidate_accepted', 'minimum_repairs',
                            'maximum_regressions', 'training_eligible') == [RotaryGate.checked_commit, 10, 10, 1, 0, false]
      raise 'Frozen composition policy differs'
    end
    files = policy.fetch('files')
    raise 'Changed validator path' unless files.key?(validator)
    files.each { |file, hash| raise "Frozen gate input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    fixture = File.join(gate, 'composition-families.json')
    identity = files.fetch(fixture)
    registry = File.join(root, 'gates', '.serial-confirmation-quarantine')
    FileUtils.mkdir_p(registry)
    claim = File.join(registry, "#{identity}.json")
    Dir.mkdir(output)
    entry = {time: Time.now.utc.iso8601, consumed_manifest: File.realpath(fixture),
             manifest_sha256: identity, attempt: output, training_eligible: false}
    latch = File.join(gate, 'CONSUMED.json')
    [claim, latch].each do |file|
      File.open(file, File::WRONLY | File::CREAT | File::EXCL) { |stream| stream.write(JSON.pretty_generate(entry)) }
      files[file] = GadgetTransfer.hash(file)
    end
    files[policy_path] = GadgetTransfer.hash(policy_path)
    tally = {name: 'Slayer composition family confirmation', done: 0, total: 20}
    arms = %w[reference candidate].map do |arm|
      folder = File.join(output, arm)
      config = policy.fetch(arm)
      args = {'data_root' => root, 'output' => folder, 'validator' => validator, 'protocol' => config.fetch('protocol')}
      args['adapter_trial'] = policy.fetch('adapter_trial') if config.fetch('adapter') != policy.fetch('reference').fetch('adapter')
      GadgetComposition.run(args, study: {fixture: fixture, pins: files, tally: tally})
      runtime = GadgetTransfer.json(File.join(folder, 'request.json'))
      raise 'Runtime adapter differs from the frozen selection' unless runtime.fetch('adapter') == config.fetch('adapter')
      {scores: GadgetTransfer.json(File.join(folder, 'scored.json'))}
    end
    outcomes = paired(*arms)
    repairs = outcomes.select { |_, before, after| !before && after }.map(&:first)
    regressions = outcomes.select { |_, before, after| before && !after }.map(&:first)
    accepted = arms.map { |arm| arm.fetch(:scores).count { |row| row.fetch('accepted') } }
    result = {time: Time.now.utc.iso8601, manifest_sha256: identity, consumed: true, accepted: accepted,
              repairs: repairs, regressions: regressions, training_eligible: false,
              passed: accepted.last == 10 && !repairs.empty? && regressions.empty?, requires_independent_audit: true}
    File.write(File.join(output, 'completed.json'), JSON.pretty_generate(result))
    puts JSON.generate(result)
  end

  def audit(input)
    gate, output, root = input.values_at('gate', 'audit', 'data_root')
    manifest = File.join(gate, 'composition-families.json')
    identity = GadgetTransfer.hash(manifest)
    local = File.join(gate, 'CONSUMED.json')
    shared = File.join(root, 'gates/.serial-confirmation-quarantine', "#{identity}.json")
    claim = GadgetTransfer.json(local)
    unless File.binread(local) == File.binread(shared) &&
           claim.values_at('consumed_manifest', 'manifest_sha256', 'attempt', 'training_eligible') == [manifest, identity, output, false]
      raise 'One-use claim differs from the audited manifest and run'
    end
    policy = GadgetTransfer.json(File.join(gate, 'policy.json'))
    official = GadgetTransfer.json(File.join(output, 'completed.json'))
    arms = %w[reference candidate].map do |name|
      folder = File.join(output, name)
      replay, scored, lock, request = %w[independent-replay scored input-lock request].map do |file|
        GadgetTransfer.json(File.join(folder, "#{file}.json"))
      end
      unless replay.values_at('replies', 'accepted', 'protocol') == [10, scored.count { |row| row.fetch('accepted') }, lock.fetch('protocol')] &&
             lock.values_at('fixture', 'dataset', 'training_eligible') == [manifest, 'family-confirmation', false] &&
             [lock.fetch('protocol'), request.fetch('adapter')] == policy.fetch(name).values_at('protocol', 'adapter') &&
             [manifest, local, shared].all? { |file| lock.fetch('files').fetch(file) == GadgetTransfer.hash(file) }
        raise 'Independent arm evidence disagrees with the policy'
      end
      {scores: scored, request: request, audited_pins: replay.fetch('verified_inputs')}
    end
    static_runtime = arms.map { |arm| arm.fetch(:request).reject { |key, _| %w[adapter cases].include?(key) } }
    raise 'Unexpected paired runtime differences' unless static_runtime.uniq.size == 1
    results = paired(*arms).to_h { |id, reference, candidate| [id, [reference, candidate]] }
    grouped = GadgetTransfer.json(manifest).group_by { |row| row.fetch('family') }.transform_values do |group|
      cases = group.map { |row| results.fetch(row.fetch('id')) }
      cases.transpose.map { |arm| arm.count(true) }
    end
    accepted = results.values.transpose.map { |arm| arm.count(true) }
    repairs = results.select { |_, pair| pair == [false, true] }.keys
    regressions = results.select { |_, pair| pair == [true, false] }.keys
    passed = accepted.last == 10 && !repairs.empty? && regressions.empty?
    unless official.values_at('manifest_sha256', 'accepted', 'repairs', 'regressions', 'passed') == [identity, accepted, repairs, regressions, passed]
      raise 'Independent family comparison disagrees with original report'
    end
    report = {time: Time.now.utc.iso8601, manifest_sha256: identity, accepted: accepted, paired_by_family: grouped,
              repairs: repairs, regressions: regressions, replies: 20, audited_pins: arms.map { |arm| arm.fetch(:audited_pins) },
              passed: passed, consumed: true, training_eligible: false}
    File.open(File.join(output, 'independent-comparison.json'), File::WRONLY | File::CREAT | File::EXCL) do |file|
      file.write(JSON.pretty_generate(report))
    end
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  unless input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
    raise ArgumentError, 'Expected absolute paths'
  end
  keys = input.keys.sort
  if keys == %w[output validator]
    Dir.mkdir(input.fetch('output'))
    result = CompositionConfirmation.preflight(input.fetch('output'), input.fetch('validator'))
    File.write(File.join(input.fetch('output'), 'completed.json'), JSON.pretty_generate(result))
    puts JSON.generate(result.reject { |key, _| key == :files })
  elsif [%w[candidate data_root gate retention validator], %w[adapter_trial candidate data_root gate retention validator]].include?(keys)
    CompositionConfirmation.freeze(input)
  elsif keys == %w[data_root gate output validator]
    CompositionConfirmation.run(input)
  elsif keys == %w[audit data_root gate]
    CompositionConfirmation.audit(input)
  else
    raise ArgumentError, 'Unexpected composition confirmation inputs'
  end
end
