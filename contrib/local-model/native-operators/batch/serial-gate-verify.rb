require_relative 'serial-gate'

module SerialGateVerify
  module_function

  def verify_pin(pins, path)
    raise ArgumentError, "Confirmation evidence changed: #{path}" unless SerialStudy.digest(path) == pins.fetch(path)
  end

  def replay_arm(profiles, arm_directory, template, instruction)
    verified = []
    previous = {}
    replay_files = []
    native_count = 0
    5.times do |turn|
      state = profiles.map do |profile|
        id = profile.fetch('id')
        source = turn.zero? ? profile.fetch('source') : previous.fetch(id)['actual_after']
        specification = profile.fetch('turns').fetch(turn)
        {'profile' => id, 'turn' => turn + 1, 'source' => source,
         'request' => specification.fetch('request'), 'contract' => specification.fetch('contract')}
      end
      active = state.select { |entry| entry.fetch('source') }
      directory = File.join(arm_directory, "turn-#{turn + 1}")
      records = if active.empty?
                  raise ArgumentError, "Blocked turn has native requests: #{directory}" if File.exist?(directory)
                  {}
                else
                  expected = SerialStudy.requests(active.map { |entry| entry.merge('id' => entry.fetch('profile')) }, instruction)
                  replay_files.concat(%w[request.json raw.jsonl terminal.json].map { |file| File.join(directory, file) })
                  SerialStudy.read_chunk(directory, template, expected)
                end
      native_count += records.size
      previous = state.to_h do |entry|
        id = entry.fetch('profile')
        scored = if entry.fetch('source')
                   result = SerialStudy.score(entry.merge('id' => id), records.fetch(id))
                   entry.merge(result, 'status' => result.fetch('passed') ? 'accepted' : 'failed')
                 else
                   entry.merge('status' => 'blocked')
                 end
        [id, scored]
      end
      verified.concat(previous.values)
    end
    stored = File.join(arm_directory, 'turns.json')
    unless SerialStudy.json(stored) == verified
      raise ArgumentError, "Stored confirmation turns differ from accepted-state replay: #{arm_directory}"
    end
    [verified, replay_files + [stored], native_count]
  end

  def run(input, commit)
    unless input.is_a?(Hash) && input.keys == ['run'] && input.fetch('run').is_a?(String) && input.fetch('run').start_with?('/')
      raise ArgumentError, 'Expected an absolute run path'
    end
    run_path = input.fetch('run')
    completed_path = File.join(run_path, 'completed.json')
    completion = SerialStudy.json(completed_path)
    gate = completion.fetch('gate')
    claim = completion.fetch('quarantine_claim')
    latch = File.join(gate, 'CONSUMED.json')
    unless completion.fetch('consumed') && File.file?(latch) && File.file?(claim)
      raise ArgumentError, 'Independent replay requires a consumed confirmation'
    end
    input_lock = File.join(run_path, 'input-lock.json')
    pins = SerialStudy.json(input_lock).fetch('inputs')
    manifest = File.join(gate, 'profiles.json')
    policy = File.join(gate, 'policy.json')
    base_evidence = [latch, claim, manifest, policy]
    base_evidence.each { |path| verify_pin(pins, path) }
    local = SerialStudy.json(latch)
    shared = SerialStudy.json(claim)
    unless local.values_at('attempt', 'manifest_sha256', 'claim', 'all_rows_training_eligible') ==
           [run_path, pins.fetch(manifest), claim, false] &&
           shared.values_at('attempt', 'manifest_sha256', 'consumed_manifest', 'training_eligible') ==
           [run_path, pins.fetch(manifest), File.realpath(manifest), false]
      raise ArgumentError, 'Confirmation consumption records disagree'
    end
    knowledge = SerialStudy.json(policy)
    reference_path = knowledge.fetch('reference')
    verify_pin(pins, reference_path)
    reference = SerialStudy.json(reference_path)
    instruction_path = reference.fetch('instruction')
    verify_pin(pins, instruction_path)
    instruction = File.read(instruction_path)
    profiles = SerialStudy.json(manifest)
    head_root = File.dirname(reference.fetch('template').fetch('head'))
    arms = SerialReadoutGate::HEADS.to_h do |arm, (head_id, frozen_hash)|
      head = File.join(head_root, "#{head_id}.safetensors")
      verify_pin(pins, head)
      raise ArgumentError, "Unexpected frozen head: #{head}" unless pins.fetch(head) == frozen_hash
      [arm, replay_arm(profiles, File.join(run_path, arm), SerialStudy.template(reference, head), instruction)]
    end
    expected = SerialReadoutGate.combine(arms.fetch('parent').first, arms.fetch('candidate').first)
    normalized = JSON.parse(JSON.generate(expected))
    unless completion.slice(*normalized.keys) == normalized && completion.values_at('retries', 'repairs', 'replacement_states') == [0, 0, 0]
      raise ArgumentError, 'Confirmation summary differs from independent replay'
    end
    files = base_evidence + [reference_path, instruction_path, input_lock, completed_path] +
            arms.values.flat_map { |_, replay_files, _| replay_files }
    report = expected.merge(
      verified_at: Time.now.utc.iso8601, source_commit: commit,
      raw_responses_checked: arms.transform_values { |_, _, count| count },
      files: files.to_h { |path| [path, SerialStudy.digest(path)] },
      new_inference: false
    )
    path = File.join(run_path, 'independent-replay.json')
    File.open(path, File::WRONLY | File::CREAT | File::EXCL) { |file| file.write(JSON.pretty_generate(report)) }
    puts JSON.generate(report.reject { |key, _| key == :files })
  end
end

if $PROGRAM_NAME == __FILE__
  repo = File.expand_path('../../../..', __dir__)
  clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
  raise 'Commit verification code first' unless status.success? && clean.empty?
  commit, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
  raise 'Cannot identify verification source' unless status.success?
  SerialGateVerify.run(JSON.parse(STDIN.read(8193)), commit.strip)
end
