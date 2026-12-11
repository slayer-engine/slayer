require 'json'
require 'digest'
require 'open3'
require 'time'
require_relative '../clients/actions/human_action_request'
require_relative 'fixture-request'

module SerialStudy
  DATASETS = {'training-replay' => 600, 'open-actions' => 96}.freeze
  SCORE_FIELDS = %w[id dataset source request contract actual_text completion_kind passed].freeze
  module_function

  def json(path)
    JSON.parse(File.read(path))
  end

  def digest(path)
    Digest::SHA256.file(path).hexdigest
  end

  def cases(reference)
    rows = DATASETS.flat_map do |key, count|
      fixture = reference.fetch('datasets').fetch(key)
      path = fixture.fetch('path')
      raise ArgumentError, "Fixture identity changed: #{key}" unless digest(path) == fixture.fetch('sha256')
      items = json(path)
      raise ArgumentError, "Wrong fixture denominator: #{key}" unless items.size == count
      items.map { |item| item.merge('dataset' => key) }
    end
    raise ArgumentError, 'Duplicate fixture ID' unless rows.map { |row| row.fetch('id') }.uniq.size == rows.size
    rows
  end

  def requests(rows, instruction)
    rows.map do |row|
      input = JSON.generate(source: row.fetch('source'), request: SlayerFixtureRequest.text(row))
      prompt = HumanActionRequest.build(input, instruction).fetch(:prompt)
      {'id' => row.fetch('id'), 'prompt' => prompt, 'maxTokens' => 96}
    end
  end

  def template(reference, head)
    reference.fetch('template').merge('head' => head, 'headSHA256' => digest(head), 'capacities' => [1])
  end

  def read_chunk(path, template, expected)
    actual_request = json(File.join(path, 'request.json'))
    raise ArgumentError, "Native request mismatch: #{path}" unless actual_request == template.merge('cases' => expected)
    terminal = json(File.join(path, 'terminal.json'))
    raise ArgumentError, "The native process did not complete: #{path}" unless terminal == {'exitstatus' => 0, 'termsig' => nil}

    events = File.readlines(File.join(path, 'raw.jsonl')).map { |line| JSON.parse(line) }
    finish = events.pop
    unless finish && finish.values_at('event', 'arm', 'capacity', 'groups') == ['arm-finished', 0, 1, expected.size]
      raise ArgumentError, "Missing serial completion event: #{path}"
    end
    records = events.map do |event|
      unless event.values_at('event', 'arm', 'capacity') == ['record', 0, 1]
        raise ArgumentError, "Unexpected native event: #{path}"
      end
      event.fetch('record')
    end
    unless records.map { |record| record.fetch('caseID') }.sort == expected.map { |request| request.fetch('id') }.sort
      raise ArgumentError, "Native record IDs differ from the request: #{path}"
    end
    unless records.all? { |record| record.fetch('headSHA256') == template.fetch('headSHA256') }
      raise ArgumentError, "Native head mismatch: #{path}"
    end
    records.to_h { |record| [record.fetch('caseID'), record] }
  end

  def score(row, record)
    source = row.fetch('source')
    contract = row.fetch('contract')
    result = row.slice('id', 'dataset', 'source', 'contract').merge(
      'request' => SlayerFixtureRequest.text(row), 'actual_text' => record.fetch('text'),
      'completion_kind' => record.fetch('completionKind')
    )
    begin
      reply = HumanActionRequest.reply(record, source)
      actual = SequentialActionState.apply(source, JSON.generate(reply.fetch(:action)), contract)
      raise ArgumentError, 'Caller and independent target disagree' unless actual == reply.fetch(:proposed_controls)
      result.merge('passed' => true, 'actual_after' => actual)
    rescue ArgumentError, KeyError, JSON::ParserError => error
      result.merge('passed' => false, 'error' => error.message)
    end
  end

  def verify_completion(completion, policy, scored, path)
    counts = scored.group_by { |row| row.fetch('dataset') }.transform_values do |group|
      [group.size, group.count { |row| row.fetch('passed') }]
    end
    recorded = completion.fetch('by_dataset').transform_values { |entry| entry.values_at('cases', 'accepted') }
    unless counts == recorded && completion.fetch('passed') == scored.all? { |row| row.fetch('passed') } &&
           completion.values_at('source_commit', 'promoted') == [policy.fetch('source_commit'), false]
      raise ArgumentError, "Completion totals or identity disagree with the replay: #{path}"
    end
  end

  def load_run(path, reference_path, reference, rows, instruction, head_name)
    files = %w[completed.json input-lock.json scored.json].map { |name| File.join(path, name) }
    completion, lock, saved = files.map { |file| json(file) }
    policy = lock.fetch('policy')
    unless completion.fetch('policy') == policy && policy.values_at('capacity', 'contract_version', 'repairs', 'retries', 'fresh_gate_opened') ==
           [1, SequentialActionState::CONTRACT_VERSION, 0, 0, false] && completion.fetch('cases') == rows.size
      raise ArgumentError, "Incomplete or incompatible serial receipt: #{path}"
    end

    inputs = lock.fetch('files')
    raise ArgumentError, "Reference was not pinned: #{path}" unless inputs.fetch(reference_path) == digest(reference_path)
    head = inputs.keys.find { |file| File.basename(file) == head_name }
    raise ArgumentError, "Wrong pinned head: #{path}" unless head && inputs.fetch(head) == completion.fetch('head_sha256')
    inputs.each { |file, hash| raise ArgumentError, "Input identity changed: #{file}" unless digest(file) == hash }

    expected_chunks = rows.each_slice(32).to_a
    unless Dir.glob(File.join(path, 'chunk-*')).size == expected_chunks.size
      raise ArgumentError, "Missing or excess chunks: #{path}"
    end
    request_template = template(reference, head)
    records = {}
    expected_chunks.each_with_index do |subset, index|
      chunk = File.join(path, "chunk-#{index}")
      files.concat(%w[request.json raw.jsonl terminal.json].map { |name| File.join(chunk, name) })
      records.merge!(read_chunk(chunk, request_template, requests(subset, instruction)))
    end
    scored = rows.map { |row| score(row, records.fetch(row.fetch('id'))) }
    unless saved.size == scored.size && saved.zip(scored).all? { |before, after| before.slice(*SCORE_FIELDS) == after.slice(*SCORE_FIELDS) && before['actual_after'] == after['actual_after'] }
      raise ArgumentError, "Saved scores disagree with the independent replay: #{path}"
    end
    verify_completion(completion, policy, scored, path)
    {completion: completion, files: files + inputs.keys, records: records, scored: scored}
  end

  def paired_rows(parent, candidate)
    parent.fetch(:scored).zip(candidate.fetch(:scored)).map do |before, after|
      id = before.fetch('id')
      left = parent.fetch(:records).fetch(id)
      right = candidate.fetch(:records).fetch(id)
      both_generation = [left, right].all? { |record| record.fetch('routedToNoop') == false }
      left_tokens = left.fetch('modelGeneratedTokens')
      right_tokens = right.fetch('modelGeneratedTokens')
      {
        id: id, dataset: before.fetch('dataset'), parent: before, candidate: after,
        feature_match: left.fetch('featureSHA256') == right.fetch('featureSHA256'),
        routing_change: left.fetch('routedToNoop') != right.fetch('routedToNoop'),
        both_generated: both_generation, generated_token_match: left_tokens == right_tokens,
        parent_generated_tokens: left_tokens.size, candidate_generated_tokens: right_tokens.size
      }
    end
  end

  def summarize(pairs)
    {
      cases: pairs.size,
      parent_accepted: pairs.count { |pair| pair.fetch(:parent).fetch('passed') },
      candidate_accepted: pairs.count { |pair| pair.fetch(:candidate).fetch('passed') },
      fixes: pairs.select { |pair| !pair.fetch(:parent).fetch('passed') && pair.fetch(:candidate).fetch('passed') }.map { |pair| pair.fetch(:id) },
      regressions: pairs.select { |pair| pair.fetch(:parent).fetch('passed') && !pair.fetch(:candidate).fetch('passed') }.map { |pair| pair.fetch(:id) },
      feature_mismatches: pairs.count { |pair| !pair.fetch(:feature_match) },
      routing_changes: pairs.count { |pair| pair.fetch(:routing_change) },
      parent_generated_tokens: pairs.sum { |pair| pair.fetch(:parent_generated_tokens) },
      candidate_generated_tokens: pairs.sum { |pair| pair.fetch(:candidate_generated_tokens) },
      shared_generation_token_mismatches: pairs.count { |pair| pair.fetch(:both_generated) && !pair.fetch(:generated_token_match) }
    }
  end

  def run(input, commit)
    unless input.is_a?(Hash) && input.keys.sort == %w[candidate output parent reference] &&
           input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
      raise ArgumentError, 'Expected absolute candidate, output, parent and reference paths'
    end
    reference_path = input.fetch('reference')
    reference = json(reference_path)
    instruction = reference.fetch('instruction')
    unless digest(instruction) == reference.fetch('frozen_inputs').fetch(instruction)
      raise ArgumentError, 'Instruction identity changed'
    end
    rows = cases(reference)
    parent = load_run(input.fetch('parent'), reference_path, reference, rows, File.read(instruction), 'ridge-10p0.safetensors')
    candidate = load_run(input.fetch('candidate'), reference_path, reference, rows, File.read(instruction), 'ridge-0p01.safetensors')
    pairs = paired_rows(parent, candidate)
    by_dataset = DATASETS.keys.to_h { |key| [key, summarize(pairs.select { |pair| pair.fetch(:dataset) == key })] }
    out = input.fetch('output')
    Dir.mkdir(out)
    files = parent.fetch(:files) + candidate.fetch(:files) + [instruction]
    File.write(File.join(out, 'input-lock.json'), JSON.pretty_generate(files.uniq.to_h { |file| [file, digest(file)] }))
    File.write(File.join(out, 'comparisons.json'), JSON.pretty_generate(pairs))
    report = {
      time: Time.now.utc.iso8601, source_commit: commit, inputs: input,
      run_commits: {parent: parent.fetch(:completion).fetch('source_commit'), candidate: candidate.fetch(:completion).fetch('source_commit')},
      contract_version: SequentialActionState::CONTRACT_VERSION, by_dataset: by_dataset,
      new_inference: false, fresh_gate_used: false, promoted: false
    }
    File.write(File.join(out, 'completed.json'), JSON.pretty_generate(report))
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  repo = File.expand_path('../../../..', __dir__)
  clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
  raise 'Commit comparison code before producing the receipt' unless status.success? && clean.empty?
  commit, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
  raise 'Cannot identify comparison source' unless status.success?
  SerialStudy.run(JSON.parse(STDIN.read(8193)), commit.strip)
end
