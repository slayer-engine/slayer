require_relative 'serial-compare'

module ReadoutFolds
  FOLDS = 5
  OPS = %w[add multiply set no-op].freeze
  module_function

  def operation(row)
    row.fetch('contract')['operation'] || 'no-op'
  end

  def family(row)
    request = row.fetch('request').downcase
    if operation(row) == 'no-op'
      return Regexp.last_match(1) if request =~ /\Ain this schema, define (.+) in plain language\.\z/
      return Regexp.last_match(1) if request =~ /\Ai am asking about the meaning of (.+)\. please explain the concept\.\z/
      return request.sub(/\Aunrelated margin note: .*?\. (?=[a-z])/, '').sub(/\? the unrelated margin note lists .+\z/, '?')
    end
    request.gsub(/shoulder|hip/, '<control>').gsub(/\bbreadth (ratio|multiplier)\b/, 'breadth <unit>')
           .gsub(/[+-]?\d+(?:\.\d+)?/, '<number>')
  end

  def folds(rows, grouped:)
    hold = Array.new(FOLDS) { [] }
    rows.group_by { |row| operation(row) }.each do |op, group|
      buckets = if grouped
                  families = group.group_by { |row| family(row) }
                  expected = op == 'no-op' ? {3 => 35, 2 => 20, 1 => 5} : {30 => 5}
                  size_counts = families.values.group_by(&:size).transform_values(&:size)
                  raise "Unexpected question or edit template distribution: #{op}" unless size_counts == expected
                  families.sort_by { |text, members| [-members.size, text] }.map(&:last)
                else
                  group.sort_by { |row| Digest::SHA256.hexdigest("readout-folds-v1/#{row.fetch('id')}") }
                       .map { |row| [row] }
                end
      buckets.each_with_index { |members, index| hold[index % FOLDS].concat(members) }
    end
    expect = OPS.to_h { |op| [op, 30] }
    unless hold.all? { |fold| fold.group_by { |row| operation(row) }.transform_values(&:size) == expect } &&
           hold.flatten.map { |row| row.fetch('id') }.uniq.size == 600
      raise 'Expected all 600 rows in five balanced folds'
    end
    hold
  end

  def feature_rows(path, ids)
    bytes = File.binread(path)
    size = bytes.unpack1('Q<')
    header = JSON.parse(bytes.byteslice(8, size))
    width = 2560 * 4
    meta = header.fetch('__metadata__')
    saved_ids = JSON.parse(meta.fetch('row_ids'))
    tensor = header.fetch('features')
    count = saved_ids.size
    unless saved_ids.take(ids.size) == ids && tensor.values_at('dtype', 'shape', 'data_offsets') == ['F32', [count, 2560], [0, count * width]] &&
           bytes.bytesize == 8 + size + count * width
      raise 'Original feature geometry or source order changed'
    end
    [ids.each_with_index.to_h { |id, index| [id, bytes.byteslice(8 + size + index * width, width)] }, meta]
  end

  def write_matrix(path, ids, vectors, metadata)
    header = JSON.generate(
      '__metadata__' => metadata.merge('row_ids' => JSON.generate(ids)),
      'features' => {dtype: 'F32', shape: [ids.size, 2560], data_offsets: [0, ids.size * 2560 * 4]}
    )
    header = header.ljust((header.bytesize + 7) & ~7, ' ')
    File.binwrite(path, [header.bytesize].pack('Q<') + header + ids.map { |id| vectors.fetch(id) }.join)
  end

  def fit(directory, arrangement, labels, vector_data, binary)
    hold, learn = arrangement
    Dir.mkdir(directory)
    training = learn.map { |row| labels.fetch(row.fetch('id')) }
    ids = (learn + hold).map { |row| row.fetch('id') }
    target = File.join(directory, 'labels.json')
    matrix = File.join(directory, 'features.safetensors')
    write_matrix(matrix, ids, *vector_data)
    File.write(target, JSON.pretty_generate(training))
    request = {
      features: matrix, trainingLabels: target, expectedRowIDs: ids, regularization: [0.01, 0.1, 1.0, 10.0],
      controlOrder: (0...learn.size).sort_by { |index| Digest::SHA256.hexdigest("shuffle-fit/#{ids.fetch(index)}") },
      output: File.join(directory, 'heads')
    }
    encoded = JSON.generate(request)
    File.write(File.join(directory, 'request.json'), encoded)
    stdout, stderr, status = Open3.capture3(binary, stdin_data: encoded)
    File.write(File.join(directory, 'raw.json'), stdout)
    File.write(File.join(directory, 'stderr.log'), stderr)
    raise 'CPU head fit failed' unless status.success?
    rows = JSON.parse(stdout)
    raise 'Missing fitted coefficient or label-shuffle control' unless rows.size == 5
    rows.to_h do |variant|
      scores = variant.fetch('scoreRows')
      raise 'Invalid fitted score count' unless scores.size == ids.size && scores.all?(&:finite?)
      protected_scores = scores.take(learn.size).zip(training).reject { |_, label| label.fetch('no_op') }.map(&:first)
      threshold = protected_scores.max + 0.01
      outcomes = hold.zip(scores.drop(learn.size)).map do |row, score|
        id = row.fetch('id')
        {id: id, op: operation(row), no_op: labels.fetch(id).fetch('no_op'), routed: score > threshold,
         score: score}
      end
      [variant.fetch('id'), {threshold: threshold, scores: outcomes}]
    end
  end

  def run(input, commit)
    unless input.is_a?(Hash) && input.keys.sort == %w[fit output runtime] &&
           input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
      raise ArgumentError, 'Expected absolute fit, output and runtime paths'
    end
    source = input.fetch('fit')
    binary = File.join(input.fetch('runtime'), 'fit-heads')
    binary_proof = File.join(input.fetch('runtime'), 'source-freeze-fit-heads.json')
    raise 'CPU fitter source identity changed' unless SerialStudy.json(binary_proof).fetch('program_sha256') == SerialStudy.digest(binary)
    cases, label_file, features, feature_proof = %w[training-cases.json training-labels.json features.safetensors feature-completed.json].map { |name| File.join(source, name) }
    pins = [cases, label_file, features, feature_proof, binary, binary_proof].to_h { |file| [file, SerialStudy.digest(file)] }
    source_proof = SerialStudy.json(feature_proof)
    unless source_proof.values_at('train_count', 'closed_gate_cases_included', 'features_sha256') == [600, false, pins.fetch(features)]
      raise 'Unexpected original training feature provenance'
    end
    rows = SerialStudy.json(cases)
    labels = SerialStudy.json(label_file).to_h { |row| [row.fetch('id'), row] }
    ids = rows.map { |row| row.fetch('id') }
    unless ids.uniq.size == 600 && labels.keys == ids &&
           rows.all? { |row| labels.fetch(row.fetch('id')).fetch('no_op') == (operation(row) == 'no-op') }
      raise 'Training labels do not match pinned source cases'
    end
    data = feature_rows(features, ids)
    parts = {'family' => folds(rows, grouped: true), 'row-control' => folds(rows, grouped: false)}
    out = input.fetch('output')
    Dir.mkdir(out)
    File.write(File.join(out, 'input-lock.json'), JSON.pretty_generate(
      source_commit: commit, files: pins, policy: 'Train-fold edit maximum score plus 0.01',
      holdout_row_ids: parts.transform_values { |splits| splits.map { |items| items.map { |row| row.fetch('id') } } },
      fresh_gate_used: false
    ))
    all = parts.to_h do |name, splits|
      evaluated = splits.each_with_index.map do |hold, index|
        training = rows - hold
        fit(File.join(out, "#{name}-#{index + 1}"), [hold, training], labels, data, binary)
      end
      merged = evaluated.first.keys.to_h do |id|
        scores = evaluated.flat_map { |fold| fold.fetch(id).fetch(:scores) }
        [id, scores.group_by { |row| row.fetch(:op) }.transform_values do |group|
          {cases: group.size, misroutes: group.count { |row| row.fetch(:routed) != row.fetch(:no_op) }}
        end]
      end
      [name, merged]
    end
    pins.each { |file, hash| raise "Original fit input changed: #{file}" unless SerialStudy.digest(file) == hash }
    report = {time: Time.now.utc.iso8601, folds_per_plan: FOLDS, scope: 'Original training features',
              by_split: all, native_generation: false, promoted: false}
    File.write(File.join(out, 'completed.json'), JSON.pretty_generate(report))
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  repo = File.expand_path('../../../..', __dir__)
  clean, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
  raise 'Commit the readout fold study before use' unless status.success? && clean.empty?
  head, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
  raise 'Cannot identify readout-fold source' unless status.success?
  ReadoutFolds.run(JSON.parse(STDIN.read(8193)), head.strip)
end
