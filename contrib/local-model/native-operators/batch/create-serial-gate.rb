require_relative 'serial-compare'
require_relative 'serial-gate-quarantine'

module SerialGateFixtures
  HIP = 'hip_breadth_ratio'.freeze
  SHOULDER = 'shoulder_breadth_ratio'.freeze
  QUESTIONS = [
    ['shoulder-joints-in-jackets', 'Why do some tailored jackets have a padded shoulder?'],
    ['hips-in-dance-notation', 'How is a hip movement recorded in dance notation?'],
    ['road-shoulder-drainage', 'Why is the shoulder of a road sloped toward the ditch?'],
    ['hip-roof-framing', 'What makes a hip roof different from a gable roof?'],
    ['shoulder-on-bolts', 'Why is the unthreaded shoulder of a shoulder bolt machined to a precise diameter?'],
    ['hip-flask-shape', 'Why are some hip flasks curved on one side?'],
    ['shoulder-in-tire-tread', 'What does the shoulder of a tire do in a turn?'],
    ['hip-belt-on-a-pack', 'Why does a hiking pack have a padded hip belt?'],
    ['ceramic-jar-shoulder', 'Where is the shoulder on a ceramic storage jar?'],
    ['shot-from-the-hip', 'What does shooting from the hip mean in street photography?'],
    ['bottle-shoulder', 'What is the shoulder of a wine bottle called?'],
    ['hips-in-folk-dancing', 'Why are hip motions measured in some folk dances?']
  ].freeze
  ADDS = [
    'Add %s to the stored shoulder breadth ratio.',
    'Use %s as the signed change to the current shoulder breadth multiplier.',
    'Offset the shoulder breadth ratio by a signed delta of %s.',
    'Take the current shoulder breadth and add %s to its ratio.',
    'Apply an additive shoulder breadth adjustment of %s.',
    'Sum the shoulder breadth multiplier and this signed delta: %s.'
  ].freeze
  MULTIPLIES = [
    'Use %s as the factor applied to the current hip breadth ratio.',
    'Take the hip breadth ratio as it stands and multiply it by %s.',
    'Scale the stored hip breadth by %s of its current ratio.',
    'The hip breadth ratio should be its current value times %s.',
    'Rescale the present hip breadth multiplier by a factor of %s.',
    'For the hips, apply %s as a multiplier to the current breadth ratio.'
  ].freeze
  module_function

  def edit(request, field, operation, value)
    {'request' => request, 'contract' => {'kind' => 'edit', 'field' => field, 'operation' => operation, 'value' => Float(value)}}
  end

  def profiles
    QUESTIONS.each_with_index.map do |(family, question), index|
      delta = format('-0.%03d', 5 + index)
      factor = format('%.3f', index.even? ? 0.963 + index * 0.002 : 1.017 + index * 0.002)
      target = format('%.3f', 1.035 + index * 0.002)
      pair = [
        edit(format(ADDS[index / 2], delta), SHOULDER, 'add', delta),
        edit(format(MULTIPLIES[index / 2], factor), HIP, 'multiply', factor)
      ]
      pair.reverse! if index.odd?
      turns = pair + [
        edit("Set the reference-body hip breadth multiplier to exactly #{target}.", HIP, 'set', target),
        edit("The absolute value I want for the hip breadth ratio is #{target}.", HIP, 'set', target),
        {'request' => question, 'contract' => {'kind' => 'no-op'}}
      ]
      {'id' => "serial-factor-delta-#{index + 1}", 'question_family' => family, 'source' => {
        HIP => (982 + index * 3) / 1000.0, SHOULDER => (1001 + index * 2) / 1000.0
      }, 'turns' => turns}
    end
  end

  def normalized(text)
    text.downcase.gsub(/\s+/, ' ').strip
  end

  def collect_old(value, requests, sources)
    case value
    when Array
      value.each { |item| collect_old(item, requests, sources) }
    when Hash
      requests << normalized(SlayerFixtureRequest.text(value)) if value['request'].is_a?(String) || value['prompt'].to_s.include?('Request: ')
      source = value['source']
      sources << source if source.is_a?(Hash) && source.keys.sort == [HIP, SHOULDER]
      value.each_value { |item| collect_old(item, requests, sources) }
    end
  end

  def check_labels(profiles, instruction)
    profiles.each do |profile|
      source = profile.fetch('source')
      profile.fetch('turns').each_with_index do |turn, index|
        HumanActionRequest.build(JSON.generate(source: source, request: turn.fetch('request')), instruction)
        contract = turn.fetch('contract')
        action = if index >= 3
                   {}
                 else
                   {field: contract.fetch('field'), op: contract.fetch('operation'), value: contract.fetch('value')}
                 end
        after = SequentialActionState.apply(source, JSON.generate(action), contract)
        if index < 3
          field = contract.fetch('field')
          low, high = SequentialActionState::BOUNDS.fetch(field)
          unless after.fetch(field) > low && after.fetch(field) < high && source.fetch(field) != after.fetch(field)
            raise ArgumentError, "Expected strictly in-bounds nontrivial edit: #{profile.fetch('id')} turn #{index + 1}"
          end
        end
        source = after
      end
    end
  end

  def prior_manifests(reference)
    root = reference.fetch('data_root')
    open = File.join(root, 'runs/qwen35-definition-noop-eval.20261130-122857-7b04f5/open-profiles.json')
    prior = SerialStudy.json(File.join(root, 'profile-quarantine-20261130T123653Z.json'))
    batch = SerialStudy.json(File.join(root, 'profile-quarantine-batch-20261130T152003Z.json'))
    intent = File.join(root, 'runs/qwen35-action-intent-scoped.20261130-114225-a55d42/sealed')
    intent_latch = SerialStudy.json(File.join(intent, 'CONSUMED.json'))
    intent_manifest = File.join(intent, 'challenge.json')
    consumed = prior.fetch('copied_manifests').to_h { |file| [file, prior.fetch('challenge_sha256')] }
    consumed[batch.fetch('consumed_manifest')] = batch.fetch('manifest_sha256')
    consumed[intent_manifest] = intent_latch.fetch('challenge')
    consumed.merge!(SerialGateQuarantine.manifests(root))
    raise 'Expected historical gate latches' unless [prior.fetch('canonical_attempt'), batch.fetch('latch')].all? { |file| File.file?(file) }
    consumed.each { |file, hash| raise "Consumed profile changed: #{file}" unless SerialStudy.digest(file) == hash }
    reference.fetch('datasets').values.map { |data| data.fetch('path') } + [open] + consumed.keys
  end

  def freeze(input, commit)
    unless input.is_a?(Hash) && input.keys.sort == %w[output reference] &&
           input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
      raise ArgumentError, 'Expected absolute output and reference paths'
    end
    path = input.fetch('reference')
    reference = SerialStudy.json(path)
    instruction = reference.fetch('instruction')
    raise 'Instruction identity changed' unless SerialStudy.digest(instruction) == reference.fetch('frozen_inputs').fetch(instruction)
    SerialStudy.cases(reference)
    fixtures = profiles
    check_labels(fixtures, File.read(instruction))

    known_requests = []
    known_sources = []
    prior = prior_manifests(reference)
    prior.each { |file| collect_old(SerialStudy.json(file), known_requests, known_sources) }
    fresh_requests = fixtures.flat_map { |item| item.fetch('turns').map { |turn| normalized(turn.fetch('request')) } }
    fresh_sources = fixtures.map { |item| item.fetch('source') }
    unless fresh_requests.uniq.size == 60 && (fresh_requests & known_requests).empty? &&
           fresh_sources.uniq.size == 12 && (fresh_sources & known_sources).empty?
      raise 'Fresh profile repeats a request or source pair'
    end

    out = input.fetch('output')
    Dir.mkdir(out)
    manifest = File.join(out, 'profiles.json')
    File.write(manifest, JSON.pretty_generate(fixtures))
    File.write(File.join(out, 'policy.json'), JSON.pretty_generate(
      time: Time.now.utc.iso8601, authoring_source_commit: commit,
      profile_sha256: SerialStudy.digest(manifest), reference: path, reference_sha256: SerialStudy.digest(path),
      profiles: 12, planned_turns_per_arm: 60, candidate_required: 60, retries: 0, repairs: 0,
      contract_version: SequentialActionState::CONTRACT_VERSION, all_rows_training_eligible: false,
      open_after: 'Paired replay preserves 96 open cases, fixes training cases, and records zero regressions',
      scope: 'Fresh source and request profiles within the same two-control human interface'
    ))
    File.write(File.join(out, 'dedupe.json'), JSON.pretty_generate(
      passed: true, normalized_unique_requests: 60, unique_sources: 12,
      request_comparison_count: known_requests.uniq.size, source_comparison_count: known_sources.uniq.size,
      scanned_files: prior.to_h { |file| [file, SerialStudy.digest(file)] }
    ))
    puts JSON.generate(gate: out, profiles: 12, turns_per_arm: 60, inference: false)
  end
end

if $PROGRAM_NAME == __FILE__
  repo = File.expand_path('../../../..', __dir__)
  clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
  raise 'Commit the authoring recipe before freezing the gate' unless status.success? && clean.empty?
  commit, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
  raise 'Cannot identify fixture source' unless status.success?
  SerialGateFixtures.freeze(JSON.parse(STDIN.read(8193)), commit.strip)
end
