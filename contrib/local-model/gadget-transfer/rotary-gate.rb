require_relative 'run'

module RotaryGate
  module_function

  SCENE_REVISION = '83511f683a1300fd323a3a7e70552b4c6bde0a0a'.freeze
  ALIASES = {
    'mazda-13b-power-unit.yaml' => {
      'assembled' => 'closed-housing', 'cutaway' => 'open-section', 'exploded' => 'parts-layout'
    },
    'mazda-20b-power-unit.yaml' => {
      'assembled' => 'casework', 'cutaway' => 'cut-section', 'exploded' => 'separated-parts'
    }
  }.freeze
  ARMS = {'reference' => 'baseline', 'selector' => 'single-selector'}.freeze

  def checked_commit
    repo = GadgetTransfer::REPOSITORY
    clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
    raise 'Commit the fixture before freezing it' unless status.success? && clean.empty?
    commit, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
    raise 'Cannot identify the gate source' unless status.success?
    commit.strip
  end

  def stage_scene(relative, stage, mapping: ALIASES.fetch(File.basename(relative)), revision: SCENE_REVISION)
    repo = GadgetTransfer::REPOSITORY
    raw, status = Open3.capture2('git', '-C', repo, 'show', "#{revision}:#{relative}")
    raise "Cannot retrieve the authored exhibit: #{relative}" unless status.success?
    destination = File.join(stage, relative)
    FileUtils.mkdir_p(File.dirname(destination))
    remapped = raw.gsub(/^(    )(\w+)(: \{gadget-assembly:)/) do
      "#{Regexp.last_match(1)}#{mapping.fetch(Regexp.last_match(2))}#{Regexp.last_match(3)}"
    end.gsub(/(\{recipe: )(\w+)(,)/) do
      "#{Regexp.last_match(1)}#{mapping.fetch(Regexp.last_match(2))}#{Regexp.last_match(3)}"
    end
    expected = GadgetScene.document(raw)
    view = expected.fetch('scene')
    view['recipes'] = view.fetch('recipes').transform_keys { |key| mapping.fetch(key) }
    view.fetch('set').fetch('things').each_value { |thing| thing['recipe'] = mapping.fetch(thing.fetch('recipe')) }
    raise 'Renaming changed more than the fixture recipe IDs and references' unless GadgetScene.document(remapped) == expected
    File.write(destination, remapped)
    source_digest = Digest::SHA256.hexdigest(raw)
    {source: relative, original_sha256: source_digest, staged: destination, recipe_ids: mapping}
  end

  def stage_assets(scene, source_root)
    repo = GadgetTransfer::REPOSITORY
    recipes = GadgetScene.document(File.read(scene)).fetch('scene').fetch('recipes')
    pending = recipes.values.map do |recipe|
      File.expand_path(recipe.fetch('gadget-assembly').fetch('file'), File.dirname(scene))
    end
    copied = []
    until pending.empty?
      target = pending.shift
      next if copied.include?(target)
      prefix = "#{source_root}/"
      raise 'Holdout sidecar escaped its source tree' unless target.start_with?("#{prefix}manufacture/propulsion/")
      source = File.join(repo, target.delete_prefix(prefix))
      FileUtils.mkdir_p(File.dirname(target))
      FileUtils.cp(source, target)
      copied << target
      nested = GadgetScene.document(File.read(target)).fetch('libraries', [])
      pending.concat(nested.map { |name| File.expand_path(name, File.dirname(target)) })
    end
    copied
  end

  def freeze(input)
    gate, validator, root = input.values_at('gate', 'validator', 'data_root')
    source = checked_commit
    selected = File.join(root, 'runs/qwen35-gadget-development.20261130-single-selector')
    lock_path, proof_path = %w[input-lock.json independent-replay.json].map { |name| File.join(selected, name) }
    selection, proof = [lock_path, proof_path].map { |path| GadgetTransfer.json(path) }
    unless selection.values_at('protocol', 'rotary_opened') == ['single-selector', false] &&
           proof.values_at('protocol', 'raw_replies', 'complete_sequences', 'by_status') == ['single-selector', 12, 4, {'accepted' => 12}]
      raise 'Prior audited development selection is missing'
    end
    prior_pins = selection.fetch('files')
    raise 'Different validator from the development selection' unless prior_pins.fetch(validator) == GadgetTransfer.hash(validator)
    fixture = File.join(gate, 'profiles.json')
    staged = File.join(gate, 'source')
    candidate = GadgetTransfer.json(File.join(__dir__, 'rotary.json'))
    unless candidate.size == 6 && candidate.map { |row| row.fetch('id') }.uniq.size == 6 &&
           candidate.all? { |row| row.fetch('family') == 'rotary' && row.fetch('turns').size == 3 }
      raise 'Expected exactly six new rotary sequences'
    end
    Dir.mkdir(gate)
    provenance = candidate.map { |row| row.fetch('source') }.uniq.map { |relative| stage_scene(relative, staged) }
    sources = provenance.flat_map { |scene| stage_assets(scene.fetch(:staged), staged) + [scene.fetch(:staged)] }.uniq
    File.write(fixture, JSON.pretty_generate(candidate))
    GadgetTransfer.profiles(validator, fixture: fixture, source_root: staged).each_value do |item|
      GadgetTransfer.check_expected(validator, item)
    end
    files = prior_pins.merge(([fixture, lock_path, proof_path] + sources).to_h { |file| [file, GadgetTransfer.hash(file)] })
    policy = {
      time: Time.now.utc.iso8601, source: source, slayer_release: GadgetTransfer::RELEASE,
      authored_scene_revision: SCENE_REVISION, source_scenes: provenance, files: files,
      profiles: 6, planned_per_arm: 18, required_selector_accepted: 18, minimum_matched_repairs: 1,
      maximum_matched_regressions: 0, training_eligible: false
    }
    File.write(File.join(gate, 'policy.json'), JSON.pretty_generate(policy))
    puts JSON.generate(gate: gate, profiles: 6, planned_per_arm: 18, inference: false)
  end

  def run(input)
    gate, out, root, validator = input.values_at('gate', 'output', 'data_root', 'validator')
    commit = checked_commit
    policy_path = File.join(gate, 'policy.json')
    policy = GadgetTransfer.json(policy_path)
    unless policy.values_at('source', 'profiles', 'planned_per_arm', 'required_selector_accepted', 'minimum_matched_repairs',
                            'maximum_matched_regressions', 'training_eligible') == [commit, 6, 18, 18, 1, 0, false]
      raise 'Frozen gate policy changed'
    end
    files = policy.fetch('files')
    raise 'Changed validator path' unless files.key?(validator)
    files.each { |file, hash| raise "Gate input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    fixture = File.join(gate, 'profiles.json')
    identity = files.fetch(fixture)
    registry = File.join(root, 'gates', '.serial-confirmation-quarantine')
    FileUtils.mkdir_p(registry)
    claim = File.join(registry, "#{identity}.json")
    Dir.mkdir(out)
    entry = {
      time: Time.now.utc.iso8601, consumed_manifest: File.realpath(fixture), manifest_sha256: identity,
      attempt: out, training_eligible: false
    }
    File.open(claim, File::WRONLY | File::CREAT | File::EXCL) { |file| file.write(JSON.pretty_generate(entry)) }
    latch = File.join(gate, 'CONSUMED.json')
    File.open(latch, File::WRONLY | File::CREAT | File::EXCL) { |file| file.write(JSON.pretty_generate(entry)) }
    [claim, latch, policy_path].each { |file| files[file] = GadgetTransfer.hash(file) }
    study = {fixture: fixture, source_root: File.join(gate, 'source'), pins: files}
    ARMS.each do |label, protocol|
      GadgetTransfer.run({'data_root' => root, 'output' => File.join(out, label), 'validator' => validator,
                          'protocol' => protocol}, study: study)
    end
    reference, candidate = ARMS.keys.map { |arm| GadgetTransfer.json(File.join(out, arm, 'turns.json')) }
    raise 'Unexpected planned rows' unless reference.size == 18 && candidate.size == 18
    matched = reference.zip(candidate).select do |before, after|
      fields = %w[id turn request]
      raise 'Unmatched projected row' unless before.values_at(*fields) == after.values_at(*fields)
      before['source_state'] && before['source_state'] == after['source_state']
    end
    repairs = matched.select { |before, after| before.fetch('status') == 'failed' && after.fetch('status') == 'accepted' }
    regressions = matched.select { |before, after| before.fetch('status') == 'accepted' && after.fetch('status') == 'failed' }
    accepted = [reference, candidate].map { |arm| arm.count { |row| row.fetch('status') == 'accepted' } }
    result = {
      time: Time.now.utc.iso8601, source: commit, planned_per_arm: 18, matched_states: matched.size,
      accepted: accepted, matched_repairs: repairs.map { |_, row| row.values_at('id', 'turn') },
      matched_regressions: regressions.map { |_, row| row.values_at('id', 'turn') }, manifest_sha256: identity,
      consumed: true, training_eligible: false, passed: accepted.last == 18 && repairs.size >= 1 && regressions.empty?
    }
    File.write(File.join(out, 'completed.json'), JSON.pretty_generate(result))
    puts JSON.generate(result)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  raise ArgumentError, 'Expected absolute path inputs' unless input.is_a?(Hash) &&
    input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }

  case input.keys.sort
  when %w[data_root gate validator] then RotaryGate.freeze(input)
  when %w[data_root gate output validator] then RotaryGate.run(input)
  else raise ArgumentError, 'Unexpected rotary gate inputs'
  end
end
