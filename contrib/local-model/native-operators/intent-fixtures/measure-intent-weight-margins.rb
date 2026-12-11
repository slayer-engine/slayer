require_relative 'run-cutoff'
require_relative 'run-readout'

module MeasureIntentWeightMargins
  module_function

  VARIANT = 'qwen35-gadget-intent-weights-evaluation.20261130-a'.freeze
  DEPTHS = [16,24,32].freeze

  def load_variant(root, baseline, pins)
    dir = File.join(root,'runs',VARIANT)
    proof, lock, native, raw = %w[independent-comparison.json input-lock.json request.json raw.jsonl].map do |file|
      File.join(dir,file)
    end
    recorded = GadgetIntentReadout.json(proof)
    spec = GadgetIntentReadout.json(native)
    adapter = spec.fetch('adapter')
    rows = File.readlines(raw).first(32).map { |line| JSON.parse(line) }
    unless recorded.values_at('intent_exact','retained_authoring','earned_fresh_gate','training_eligible') == [30,18,false,false] &&
           spec.values_at('model','cacheBytes') == baseline.values_at('model','cacheBytes') &&
           spec.fetch('cases').first(32) == baseline.fetch('cases') &&
           rows.map { |row| row.fetch('caseID') } == baseline.fetch('cases').map { |row| row.fetch('id') } &&
           adapter != baseline.fetch('adapter')
      raise 'Unexpected adapter comparison or changed intent prompts'
    end
    pins.merge!(GadgetIntentReadout.json(lock).fetch('files').select { |file,_| file.start_with?("#{adapter}/") })
    [proof,lock,native,raw].each { |file| pins[file] = GadgetIntentReadout.sha(file) }
    [baseline.merge('adapter'=>adapter),rows]
  end

  def layer_margins(row)
    observations = row.fetch('observations').to_h { |item| [item.fetch('layers'),item] }
    unless observations.keys.sort == DEPTHS && observations.values.all? { |item| item.fetch('margin').finite? }
      raise 'Expected finite measurements at all intended depths'
    end
    observations.transform_values { |item| item.fetch('margin') }
  end

  def evidence(gold, before, after, cached)
    id, family, expected = gold.values_at('id','family','expected')
    unless [before,after,cached].all? { |row| row.fetch('caseID') == id } &&
           after.fetch('inputTokens') == before.fetch('inputTokens') &&
           IntentCutoffStudy.body(after.fetch('generated')) == IntentCutoffStudy.body(cached)
      raise 'Layer comparison failed to replay the original input or tuned cached answer'
    end
    left, right = [before,after].map { |row| layer_margins(row) }
    sign = expected == 'apply' ? 1 : -1
    terms = DEPTHS.to_h do |depth|
      [depth,{before:left.fetch(depth),after:right.fetch(depth),
              expected_label_delta:sign*(right.fetch(depth)-left.fetch(depth))}]
    end
    {id:id,family:family,expected:expected,cached_before:before.fetch('generated').fetch('text'),
     cached_after:after.fetch('generated').fetch('text'),depths:terms}
  end

  def summarize(rows)
    DEPTHS.to_h do |depth|
      values = rows.map { |row| row.fetch(:depths).fetch(depth) }
      [depth,{mean_expected_label_delta:values.sum { |row| row.fetch(:expected_label_delta) }/values.size,
              majority_label_changes:values.count { |row| row.fetch(:before).positive? != row.fetch(:after).positive? },
              maximum_abs_delta:values.map { |row| (row.fetch(:after)-row.fetch(:before)).abs }.max}]
    end
  end

  def run(root, output)
    pins, baseline, expected = GadgetIntentReadout.baseline(root)
    binary = GadgetIntentReadout.tool(root,'gadget-intent-prefix',pins)
    original_raw = File.join(root,'runs',GadgetIntentReadout::CUTOFF,'raw.jsonl')
    source, status = Open3.capture2('git','rev-parse','HEAD')
    status.success? or raise 'Expected a named source revision'
    request, cached = load_variant(root,baseline,pins)
    [__FILE__,File.expand_path('run-cutoff.rb',__dir__)].each { |file| pins[File.expand_path(file)] = GadgetIntentReadout.sha(file) }
    GadgetIntentReadout.verify(pins)
    original = File.readlines(original_raw).map { |line| JSON.parse(line) }
    Dir.mkdir(output)
    GadgetIntentReadout.freeze(File.join(output,'input-lock.json'),{files:pins,source:source.strip,training_eligible:false})
    GadgetIntentReadout.freeze(File.join(output,'request.json'),request)
    new_rows = IntentCutoffStudy.run_native(binary,request,output,root)
    unless new_rows.size == expected.size && new_rows.size == 32
      raise 'Adapter margin comparison returned a partial trace'
    end
    rows = expected.zip(original,new_rows,cached).map { |values| evidence(*values) }
    misses = rows.select { |row| row.fetch(:cached_after) != row.fetch(:expected) }
    GadgetIntentReadout.verify(pins)
    report = {time:Time.now.utc.iso8601,source:source.strip,replies:rows.size,untouched_families_used:false,
              scopes:rows.group_by { |row| row.fetch(:family) }.transform_values { |family| summarize(family) },
              repeated_misses:misses,verified_inputs:pins.size,training_eligible:false,promoted:false,records:rows}
    GadgetIntentReadout.freeze(File.join(output,'completed.json'),report)
    puts JSON.generate(report.reject { |key,_| key == :records })
  end
end

input = JSON.parse(STDIN.read(8193))
unless input.keys.sort == %w[data_root output] && input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
  raise ArgumentError, 'Expected absolute model diagnostics paths'
end
MeasureIntentWeightMargins.run(*input.values_at('data_root','output'))
