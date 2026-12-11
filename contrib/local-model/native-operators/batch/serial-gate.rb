require 'timeout'
require_relative 'serial-compare'
require_relative 'serial-gate-quarantine'

module SerialReadoutGate
  HEADS = {
    'parent' => ['ridge-10p0', '7ff88786a1d31f1a287206277b7320914cc855b00a5bd26f9f2943d7e78f1aa0'],
    'candidate' => ['ridge-0p01', 'f51786cd29595e311f518cd8252f4dbe9513ac3115cde0f4bcb1d8a483e535ad']
  }.freeze
  module_function

  def ready!(by_dataset)
    open = by_dataset.fetch('open-actions')
    train = by_dataset.fetch('training-replay')
    retained = open.values_at('cases', 'parent_accepted', 'candidate_accepted') == [96, 96, 96]
    improved = train.fetch('cases') == 600 && !train.fetch('fixes').empty?
    stable = [open, train].all? { |data| data.fetch('regressions').empty? }
    raise ArgumentError, 'Serial comparison did not meet the confirmation entry criteria' unless retained && improved && stable
  end

  def serial_request(binary, directory, template, expected)
    Dir.mkdir(directory)
    request = JSON.generate(template.merge('cases' => expected))
    File.write(File.join(directory, 'request.json'), request)
    File.open(File.join(directory, 'raw.jsonl'), 'wb') do |log|
      File.open(File.join(directory, 'stderr.log'), 'wb') do |errors|
        Open3.popen3(binary) do |writer, reader, error_reader, process|
          drain = Thread.new { IO.copy_stream(error_reader, errors) }
          begin
            Timeout.timeout(320) do
              writer.write(request)
              writer.close
              reader.each_line { |line| log.write(line); log.flush }
              drain.value
              terminal = process.value
              File.write(File.join(directory, 'terminal.json'), JSON.pretty_generate(
                exitstatus: terminal.exitstatus, termsig: terminal.termsig
              ))
            end
          rescue Timeout::Error
            begin
              Process.kill('KILL', process.pid)
            rescue Errno::ESRCH
              # The native watchdog may already have exited.
            end
            raise
          ensure
            writer.close unless writer.closed?
          end
        end
      end
    end
    SerialStudy.read_chunk(directory, template, expected)
  end

  def result(profile, turn, source, record)
    original = profile.fetch('turns').fetch(turn)
    row = {'profile' => profile.fetch('id'), 'turn' => turn + 1, 'request' => original.fetch('request'),
           'source' => source, 'contract' => original.fetch('contract')}
    return row.merge('status' => 'blocked') unless source
    scored = SerialStudy.score(row.merge('id' => profile.fetch('id')), record)
    row.merge(scored).merge('status' => scored.fetch('passed') ? 'accepted' : 'failed')
  end

  def execute_arm(binary, template, profiles, instruction, out)
    state = profiles.to_h { |profile| [profile.fetch('id'), profile.fetch('source')] }
    output = []
    5.times do |turn|
      cases = profiles.each_with_object([]) do |profile, active|
        id = profile.fetch('id')
        next unless state.fetch(id)
        active << {'id' => id, 'source' => state.fetch(id), 'request' => profile.fetch('turns').fetch(turn).fetch('request')}
      end
      records = if cases.empty?
                  {}
                else
                  serial_request(binary, File.join(out, "turn-#{turn + 1}"), template, SerialStudy.requests(cases, instruction))
                end
      profiles.each do |profile|
        id = profile.fetch('id')
        row = result(profile, turn, state.fetch(id), records[id])
        state[id] = row['actual_after']
        output << row
      end
      File.write(File.join(out, 'turns.json'), JSON.pretty_generate(output))
      yield output.size
    end
    output
  end

  def combine(parent, candidate)
    pairs = parent.zip(candidate)
    unless pairs.length == 60 && candidate.length == 60 &&
           pairs.all? { |left, right| left.values_at('profile', 'turn', 'request', 'contract') == right.values_at('profile', 'turn', 'request', 'contract') }
      raise ArgumentError, 'Confirmation arms differ in planned turn identities'
    end
    comparable = pairs.select do |left, right|
      left.fetch('source') && left.fetch('source') == right.fetch('source')
    end
    fixes = comparable.select { |left, right| left.fetch('status') == 'failed' && right.fetch('status') == 'accepted' }
    regressions = comparable.select { |left, right| left.fetch('status') == 'accepted' && right.fetch('status') == 'failed' }
    counts = {'parent' => parent, 'candidate' => candidate}.transform_values do |rows|
      %w[accepted failed blocked].to_h { |status| [status, rows.count { |row| row.fetch('status') == status }] }
    end
    {
      passed: counts.fetch('candidate').fetch('accepted') == 60 && regressions.empty?,
      planned_turns_per_arm: 60, counts: counts, same_source_pairs: comparable.size,
      matched_fixes: fixes.map { |left, _| left.values_at('profile', 'turn') },
      matched_regressions: regressions.map { |left, _| left.values_at('profile', 'turn') }
    }
  end

  def run(input, commit)
    unless input.is_a?(Hash) && input.keys.sort == %w[comparison gate output] &&
           input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
      raise ArgumentError, 'Expected absolute comparison, gate and output paths'
    end
    comparison = File.join(input.fetch('comparison'), 'completed.json')
    compared = SerialStudy.json(comparison)
    ready!(compared.fetch('by_dataset'))
    gate = input.fetch('gate')
    out = input.fetch('output')
    manifest = File.join(gate, 'profiles.json')
    policy_path = File.join(gate, 'policy.json')
    policy = SerialStudy.json(policy_path)
    if File.exist?(File.join(gate, 'CONSUMED.json'))
      raise ArgumentError, 'The confirmation has already been consumed'
    end
    unless SerialStudy.digest(manifest) == policy.fetch('profile_sha256') &&
           policy.values_at('profiles', 'planned_turns_per_arm', 'candidate_required', 'contract_version', 'all_rows_training_eligible') ==
             [12, 60, 60, SequentialActionState::CONTRACT_VERSION, false]
      raise ArgumentError, 'Frozen confirmation identity changed'
    end
    profiles = SerialStudy.json(manifest)
    unless profiles.size == 12 && profiles.map { |profile| profile.fetch('id') }.uniq.size == 12 &&
           profiles.all? { |profile| profile.fetch('turns').size == 5 }
      raise ArgumentError, 'Unexpected confirmation profile shape'
    end
    reference_path = policy.fetch('reference')
    unless SerialStudy.digest(reference_path) == policy.fetch('reference_sha256') &&
           compared.fetch('inputs').fetch('reference') == reference_path
      raise ArgumentError, 'Confirmation reference and serial comparison differ'
    end
    reference = SerialStudy.json(reference_path)
    locked = reference.fetch('frozen_inputs').dup
    head_root = File.dirname(reference.fetch('template').fetch('head'))
    templates = HEADS.transform_values do |name|
      head_id, hash = name
      head = File.join(head_root, "#{head_id}.safetensors")
      locked[head] = hash
      reference.fetch('template').merge('head' => head, 'headSHA256' => hash, 'capacities' => [1])
    end
    [manifest, policy_path, reference_path, comparison].each { |path| locked[path] = SerialStudy.digest(path) }
    locked.each { |path, hash| raise "Frozen input changed: #{path}" unless SerialStudy.digest(path) == hash }
    instruction = File.read(reference.fetch('instruction'))
    Dir.mkdir(out)
    claim = SerialGateQuarantine.claim(reference.fetch('data_root'), manifest, policy.fetch('profile_sha256'), out)
    latch = File.join(gate, 'CONSUMED.json')
    File.open(latch, File::WRONLY | File::CREAT | File::EXCL) do |file|
      file.write(JSON.pretty_generate(time: Time.now.utc.iso8601, source_commit: commit,
                                      attempt: out, manifest_sha256: policy.fetch('profile_sha256'), claim: claim,
                                      all_rows_training_eligible: false))
    end
    locked[claim] = SerialStudy.digest(claim)
    locked[latch] = SerialStudy.digest(latch)
    File.write(File.join(out, 'input-lock.json'), JSON.pretty_generate(source_commit: commit, inputs: locked))
    progress = File.join(reference.fetch('data_root'), 'training.json')
    arms = templates.each_with_index.to_h do |(arm, template), index|
      directory = File.join(out, arm)
      Dir.mkdir(directory)
      rows = execute_arm(reference.fetch('binary'), template, profiles, instruction, directory) do |done|
        File.write(progress, JSON.pretty_generate(
          name: "Slayer serial confirmation #{arm}", phase: 'eval',
          done: index * 60 + done, total: 120, updated_at: Time.now.to_i
        ))
      end
      [arm, rows]
    end
    locked.each { |path, hash| raise "Frozen input changed during execution: #{path}" unless SerialStudy.digest(path) == hash }
    summary = combine(arms.fetch('parent'), arms.fetch('candidate')).merge(
      time: Time.now.utc.iso8601, source_commit: commit, gate: gate, consumed: true, quarantine_claim: claim,
      retries: 0, repairs: 0, replacement_states: 0, promoted: false
    )
    File.write(File.join(out, 'completed.json'), JSON.pretty_generate(summary))
    puts JSON.generate(summary)
  end
end

if $PROGRAM_NAME == __FILE__
  repo = File.expand_path('../../../..', __dir__)
  clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
  raise 'Commit confirmation code before inference' unless status.success? && clean.empty?
  commit, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
  raise 'Cannot identify confirmation source' unless status.success?
  SerialReadoutGate.run(JSON.parse(STDIN.read(8193)), commit.strip)
end
