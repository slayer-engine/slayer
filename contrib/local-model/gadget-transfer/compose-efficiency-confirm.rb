require 'tmpdir'
require_relative 'compose-confirm'

module CompositionEfficiencyConfirmation
  module_function

  FIXTURE = File.join(__dir__, 'composition-efficiency-families.json').freeze
  TEMPLATES = GadgetComposition::EFFICIENCY_TEMPLATES
  GROUPS = {'airflow-throttle' => %w[intake-throttle],
            'injection-nozzle' => %w[mechanical-spray-nozzle mechanical-unit-injector]}.freeze
  ARMS = {'reference' => 'worked-example', 'candidate' => 'grounded-map'}.freeze
  RELEASE_RULE = {'planned' => 10, 'required_accepted' => 10, 'minimum_matched_assemblies' => 6,
                  'minimum_token_reduction_percent' => 12, 'allowed_regressions' => 0}.freeze

  def check_development(root)
    {'checkpoint-comparison' => [12,10,12], 'development' => [6,6,6]}.map do |dataset, expected|
      path = File.join(root,'runs',"qwen35-gadget-composition-grounded-#{dataset}.20261130-a/completed.json")
      verdict = GadgetTransfer.json(path)
      unless verdict.values_at('cases','accepted_before','accepted_now') == expected &&
             verdict.values_at('used_existing_native_replies','prompt_bytes_unchanged','training_eligible','regressions') == [true,true,false,[]]
        raise 'Compact grounding did not preserve the exact open composition targets'
      end
      path
    end
  end

  def preflight(gate, validator)
    groups = GadgetTransfer.json(FIXTURE).group_by { |row| row.fetch('family') }
    raise 'Expected two untouched families' unless groups.keys.sort == GROUPS.keys.sort
    libraries = TEMPLATES.values.map(&:first).uniq.sort.map do |file|
      File.join(GadgetTransfer::REPOSITORY,'manufacture/propulsion/libraries',file)
    end
    Dir.mktmpdir('efficiency-gold-', gate) do |folder|
      destination = File.join(folder,'libraries')
      Dir.mkdir(destination)
      libraries.each { |file| FileUtils.cp(file,destination) }
      groups.each do |family, rows|
        raise 'Family must have five distinct requests' unless rows.size == 5 && rows.map { |row| row.fetch('id') }.uniq.size == 5
        passes = rows.count do |row|
          target = GadgetComposition.canonical(row.fetch('target'), templates:TEMPLATES)
          next false if target.empty?
          raise 'Unexpected stock template family' unless (target.fetch('parts').map { |part| part.fetch('template') } - GROUPS.fetch(family)).empty?
          GadgetComposition.materialize(target,File.join(folder,row.fetch('id')),validator,templates:TEMPLATES)
          true
        end
        raise 'Expected four assemblies and a question in each family' unless passes == 4
      end
    end
    libraries
  end

  def freeze(input)
    root, gate, validator = input.values_at('data_root','gate','validator')
    source = RotaryGate.checked_commit
    proof = check_development(root)
    Dir.mkdir(gate)
    libraries = preflight(gate,validator)
    manifest = File.join(gate,'composition-efficiency-families.json')
    FileUtils.cp(FIXTURE,manifest)
    files = [FIXTURE,manifest,validator,*proof,*libraries].to_h { |file| [file,GadgetTransfer.hash(file)] }
    policy = {source:source, time:Time.now.utc.iso8601, files:files, rules:RELEASE_RULE, protocols:ARMS,
              compiled_gold:8, families:GROUPS.keys, training_eligible:false}
    File.write(File.join(gate,'policy.json'),JSON.pretty_generate(policy))
    puts JSON.generate(gate:gate, planned_per_arm:10, compiled_gold:8, inference:false)
  end

  def run(input)
    root, gate, output, validator = input.values_at('data_root','gate','output','validator')
    policy_path = File.join(gate,'policy.json')
    policy = GadgetTransfer.json(policy_path)
    unless policy.values_at('source','rules','protocols','training_eligible') == [RotaryGate.checked_commit, RELEASE_RULE, ARMS, false]
      raise 'Unexpected one-use efficiency policy'
    end
    files = policy.fetch('files')
    raise 'Verifier was changed' unless files.key?(validator)
    files.each { |file, hash| raise "Changed efficiency gate input: #{file}" unless GadgetTransfer.hash(file) == hash }
    raise 'Output already exists' if File.exist?(output)
    manifest = File.join(gate,'composition-efficiency-families.json')
    identity = files.fetch(manifest)
    registry = File.join(root,'gates/.serial-confirmation-quarantine')
    FileUtils.mkdir_p(registry)
    claims = [File.join(registry,"#{identity}.json"), File.join(gate,'CONSUMED.json')]
    latch = {time:Time.now.utc.iso8601,attempt:output,consumed_manifest:File.realpath(manifest),
             manifest_sha256:identity, training_eligible:false}
    claims.each do |file|
      File.open(file,File::WRONLY|File::CREAT|File::EXCL) { |stream| stream.write(JSON.pretty_generate(latch)) }
      files[file] = GadgetTransfer.hash(file)
    end
    files[policy_path] = GadgetTransfer.hash(policy_path)
    Dir.mkdir(output)
    runset = {fixture:manifest, pins:files, templates:TEMPLATES, dataset:'efficiency-confirmation',
              tally:{name:'Slayer compact gadget efficiency confirmation',done:0,total:20}}
    ARMS.each do |label, protocol|
      cli = {'data_root'=>root,'output'=>File.join(output,label),'validator'=>validator,'protocol'=>protocol}
      GadgetComposition.run(cli,study:runset)
    end
  end

  def read_run(output, label, manifest, protocol)
    folder = File.join(output,label)
    lock, replay, request, scores = %w[input-lock independent-replay request scored].map do |name|
      GadgetTransfer.json(File.join(folder,"#{name}.json"))
    end
    raw = File.readlines(File.join(folder,'raw.jsonl')).map { |line| JSON.parse(line) }
    count = scores.count { |row| row.fetch('accepted') }
    unless lock.values_at('fixture','protocol','dataset','training_eligible') == [manifest,protocol,'efficiency-confirmation',false] &&
           replay.values_at('replies','accepted') == [10,count] && raw.map { |row| row.fetch('caseID') } == scores.map { |row| row.fetch('id') }
      raise 'Efficiency arm lacks a matching independent replay'
    end
    {scores:scores, raw:raw.to_h { |row| [row.fetch('caseID'),row] }, pins:replay.fetch('verified_inputs'),
     runtime:request.reject { |key,_| key == 'cases' }}
  end

  def audit(input)
    root, gate, output = input.values_at('data_root','gate','audit')
    manifest = File.join(gate,'composition-efficiency-families.json')
    identity = GadgetTransfer.hash(manifest)
    local = File.join(gate,'CONSUMED.json')
    shared = File.join(root,'gates/.serial-confirmation-quarantine',"#{identity}.json")
    claim = GadgetTransfer.json(local)
    unless claim.values_at('attempt','manifest_sha256','training_eligible') == [output,identity,false] && File.binread(local) == File.binread(shared)
      raise 'Mismatched one-use manifest'
    end
    arms = ARMS.map { |label, protocol| read_run(output,label,manifest,protocol) }
    raise 'Unmatched base or adapter' unless arms.map { |arm| arm.fetch(:runtime) }.uniq.size == 1
    pairs = CompositionConfirmation.paired(*arms)
    repairs = pairs.select { |_,before,after| !before && after }.map(&:first)
    regressions = pairs.select { |_,before,after| before && !after }.map(&:first)
    rows = GadgetTransfer.json(manifest).to_h { |row| [row.fetch('id'),row] }
    matched = pairs.select { |id,before,after| before && after && !rows.fetch(id).fetch('target').empty? }.map(&:first)
    native = arms.map do |arm|
      raw = arm.fetch(:raw)
      {tokens:matched.sum { |id| raw.fetch(id).fetch('modelGeneratedTokens').size },
       decode_ms:matched.sum { |id| raw.fetch(id).fetch('decodeMilliseconds') }}
    end
    first, last = native.map { |result| result.fetch(:tokens) }
    reduction = first.positive? ? (first - last) * 100.0 / first : 0.0
    accepted = [pairs.count { |row| row[1] },pairs.count(&:last)]
    by_family = pairs.group_by { |id,_,_| rows.fetch(id).fetch('family') }.transform_values do |group|
      [group.count { |row| row[1] }, group.count(&:last)]
    end
    passed = accepted.last == RELEASE_RULE.fetch('required_accepted') && regressions.empty? &&
      matched.size >= RELEASE_RULE.fetch('minimum_matched_assemblies') &&
      reduction >= RELEASE_RULE.fetch('minimum_token_reduction_percent')
    report = {time:Time.now.utc.iso8601,manifest_sha256:identity,accepted:accepted,by_family:by_family,
              matched_assemblies:matched.size,repairs:repairs,regressions:regressions,matched_native:native,
              token_reduction_percent:reduction,independent_inputs:arms.map { |arm| arm.fetch(:pins) },
              passed:passed,training_eligible:false}
    File.open(File.join(output,'independent-comparison.json'),File::WRONLY|File::CREAT|File::EXCL) { |file| file.write(JSON.pretty_generate(report)) }
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  raise ArgumentError, 'Expected absolute paths' unless input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  case input.keys.sort
  when %w[data_root gate validator] then CompositionEfficiencyConfirmation.freeze(input)
  when %w[data_root gate output validator] then CompositionEfficiencyConfirmation.run(input)
  when %w[audit data_root gate] then CompositionEfficiencyConfirmation.audit(input)
  else raise ArgumentError, 'Unexpected compact confirmation inputs'
  end
end
