require_relative 'serial-compare'

module SerialThresholdAudit
  HEADS = {'ridge-10' => 'ridge-10p0.safetensors', 'ridge-0.01' => 'ridge-0p01.safetensors'}.freeze
  module_function

  def saved_scores(rows, native)
    rows.map do |row|
      id = row.fetch('id')
      record = native.fetch(id)
      score, threshold, routed = record.values_at('score', 'threshold', 'routedToNoop')
      unless [score, threshold].all? { |value| value.is_a?(Numeric) && value.finite? } && routed == (score > threshold)
        raise "Native threshold or reply invalid: #{id}"
      end
      contract = row.fetch('contract')
      empty_valid = begin
        SequentialActionState.apply(row.fetch('source'), '{}', contract)
        true
      rescue ArgumentError
        false
      end
      {id: id, dataset: row.fetch('dataset'), kind: contract.fetch('kind'),
       operation: contract['operation'], score: score, threshold: threshold, routed: routed, empty_valid: empty_valid}
    end
  end

  def sweep(rows)
    train = rows.select { |row| row.fetch(:dataset) == 'training-replay' }
    open = rows.select { |row| row.fetch(:dataset) == 'open-actions' }
    current = rows.map { |row| row.fetch(:threshold) }.uniq
    raise 'Expected one frozen threshold' unless current.size == 1
    minimum = open.reject { |row| row.fetch(:routed) }.map { |row| row.fetch(:score) }.max
    maximum = open.select { |row| row.fetch(:routed) }.map { |row| row.fetch(:score) }.min
    raise 'Incomplete open routing classes' unless minimum && maximum && minimum < maximum
    protected = (train + open).select { |row| row.fetch(:routed) && row.fetch(:empty_valid) }
    all_declines_upper = protected.map { |row| row.fetch(:score) }.min
    required = train.reject { |row| row.fetch(:empty_valid) }
    max_required = required.map { |row| row.fetch(:score) }.max
    candidates = ([minimum] + train.map { |row| row.fetch(:score) } + current).uniq.sort
    outcomes = candidates.select { |threshold| threshold >= minimum && threshold < maximum }.map do |threshold|
      routed = ->(row) { row.fetch(:score) > threshold }
      failures = required.select(&routed)
      misses = protected.reject(&routed)
      {
        threshold: threshold, forced_empty_edits: failures.size,
        skipped_previous_valid_declines: misses.size,
        required_edit_ids: failures.map { |row| row.fetch(:id) },
        lost_decline_ids: misses.map { |row| row.fetch(:id) }
      }
    end
    {
      current: outcomes.find { |item| item.fetch(:threshold) == current.fetch(0) },
      open_preserving_interval: {inclusive_minimum: minimum, exclusive_maximum: maximum},
      retain_all_previous_valid_declines_exclusive_maximum: all_declines_upper,
      repair_all_training_empty_edit_routes_inclusive_minimum: max_required,
      can_do_both: max_required < all_declines_upper && max_required < maximum,
      open_preserving_best_empty_edits: outcomes.min_by { |row| row.values_at(:forced_empty_edits, :skipped_previous_valid_declines) },
      all_declines_preserving_best: outcomes.select { |row| row.fetch(:skipped_previous_valid_declines).zero? }
                                            .min_by { |row| row.fetch(:forced_empty_edits) },
      thresholds_checked: outcomes.size
    }
  end

  def run(input, source)
    unless input.is_a?(Hash) && input.keys.sort == %w[candidate output parent reference] &&
           input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
      raise ArgumentError, 'Expected an absolute candidate, output, parent and reference'
    end
    reference_path = input.fetch('reference')
    reference = SerialStudy.json(reference_path)
    rows = SerialStudy.cases(reference)
    instruction = File.read(reference.fetch('instruction'))
    evidence = {}
    by_head = HEADS.each_with_index.to_h do |(key, name), index|
      path = input.fetch(index.zero? ? 'parent' : 'candidate')
      replay = SerialStudy.load_run(path, reference_path, reference, rows, instruction, name)
      replay.fetch(:files).each { |file| evidence[file] ||= SerialStudy.digest(file) }
      [key, sweep(saved_scores(rows, replay.fetch(:records)))]
    end
    output = input.fetch('output')
    Dir.mkdir(output)
    summary = {
      time: Time.now.utc.iso8601, source_commit: source, cases: rows.size, by_head: by_head,
      fresh_confirmation_used: false, new_inference: false, checkpoint_changed: false
    }
    File.write(File.join(output, 'input-lock.json'), JSON.pretty_generate(files: evidence))
    File.write(File.join(output, 'completed.json'), JSON.pretty_generate(summary))
    puts JSON.generate(summary)
  end
end

if $PROGRAM_NAME == __FILE__
  repo = File.expand_path('../../../..', __dir__)
  clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
  raise 'Commit the threshold audit before use' unless status.success? && clean.empty?
  head, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
  raise 'Cannot identify threshold audit source' unless status.success?
  SerialThresholdAudit.run(JSON.parse(STDIN.read(8193)), head.strip)
end
