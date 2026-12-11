require_relative 'compose-repair-diff'

module GadgetRepairConfirmation
  module_function

  FIXTURE = File.join(__dir__,'composition-repair-families.json').freeze
  GROUPS = {'gallery-mounts'=>%w[gallery-plinth curatorial-label], 'survey-markers'=>%w[survey-pin sample-ring]}.freeze
  TEMPLATES = GadgetComposition::TEMPLATES.merge(
    'gallery-plinth'=>['gallery-mounts.yaml',false],'curatorial-label'=>['gallery-mounts.yaml',false],
    'survey-pin'=>['survey-markers.yaml',false],'sample-ring'=>['survey-markers.yaml',false]
  ).freeze
  DEVELOPMENT = 'qwen35-gadget-composition-repair-diff.20261130-a'.freeze

  def plans
    rows = GadgetTransfer.json(FIXTURE)
    groups = rows.group_by { |row| row.fetch('family') }
    unless groups.keys.sort == GROUPS.keys.sort && groups.values.all? { |family| family.size == 5 } &&
           rows.map { |row| row.fetch('id') }.uniq.size == 10
      raise 'Expected two complete repair families'
    end
    rows.map do |row|
      target = GadgetComposition.canonical(row.fetch('target'),templates:TEMPLATES)
      current = CompositionRepair.draft_for(row.fetch('fault'),target)
      if row.fetch('fault') == 'compound'
        current['name'] += '-draft'
        current['view'] = 'assembled'
      end
      fields = target.fetch('parts').map { |part| part.fetch('template') }
      unless (fields - GROUPS.fetch(row.fetch('family'))).empty?
        raise 'Unexpected fresh family template'
      end
      row.transform_keys(&:to_sym).merge(target:target,draft:current)
    end
  end

  def judge(row, replacement)
    unless replacement == row.fetch(:target)
      return {outcome:'wrong-intent', patch:nil, action:nil}
    end
    begin
      patch = GadgetRepairDiff.derive(row.fetch(:draft),replacement,templates:TEMPLATES)
      action = GadgetComposition.canonical(CompositionRepair.apply(row.fetch(:draft),patch),templates:TEMPLATES)
      raise 'Repaired result differs from the exact solver target' unless action == replacement
      {outcome:patch.empty? ? 'no-change' : 'repair',patch:patch,action:action}
    rescue ArgumentError => error
      raise unless error.message == 'No unique bounded repair fits the replacement intent'
      {outcome:'decline',patch:nil,action:nil}
    end
  end

  def freeze(input)
    root, gate, validator = input.values_at('data_root','gate','validator')
    source = RotaryGate.checked_commit
    anchor = File.join(root,'runs',DEVELOPMENT,'completed.json')
    receipt = GadgetTransfer.json(anchor)
    unless receipt.values_at('accepted','planned','no_change','new_inference') == [10,10,2,false]
      raise 'Open derived-repair replay failed'
    end
    pins, _, assets = CompositionRepair.inputs(root,validator)
    # gallery-mounts lives in the assets checkout (SLAYER_ASSETS), not here.
    fixtures = GROUPS.keys.map do |name|
      next File.join(ENV.fetch('SLAYER_ASSETS'),'models','built','mounts','gallery',"#{name}.yaml") if name == 'gallery-mounts'
      File.join(__dir__,'fixture-libraries',"#{name}.yaml")
    end
    (fixtures + [anchor,FIXTURE]).each { |file| pins[file] = GadgetTransfer.hash(file) }
    Dir.mkdir(gate)
    candidates, = CompositionRepair.preflight(gate,validator,assets+fixtures,pins,rows:plans,templates:TEMPLATES)
    candidates.each do |row|
      expected = judge(row,row.fetch(:target)).fetch(:outcome)
      raise 'Gold repair decision differs from its declared outcome' unless expected == row.fetch(:expected)
    end
    manifest = File.join(gate,'profiles.json')
    File.write(manifest,JSON.pretty_generate(candidates))
    pins[manifest] = GadgetTransfer.hash(manifest)
    policy = {source:source,planned:10,required_outcomes:{'repair'=>6,'no-change'=>2,'decline'=>2},
              files:pins,training_eligible:false}
    File.write(File.join(gate,'policy.json'),JSON.pretty_generate(policy))
    puts JSON.generate(gate:gate,plans:10,compiled_gold:10,synthetic_template_families:GROUPS.keys,inference:false)
  end

  def run(input)
    root, gate, output, validator = input.values_at('data_root','gate','output','validator')
    policy_path = File.join(gate,'policy.json')
    policy = GadgetTransfer.json(policy_path)
    unless policy.values_at('source','planned','training_eligible') == [RotaryGate.checked_commit,10,false]
      raise 'Frozen repair gate differs'
    end
    pins = policy.fetch('files')
    raise 'Different validator from the repair gate' unless pins.key?(validator)
    pins.each { |file, hash| raise "Changed repair gate input: #{file}" unless GadgetTransfer.hash(file) == hash }
    raise 'Repair output already exists' if File.exist?(output)
    manifest = File.join(gate,'profiles.json')
    digest = pins.fetch(manifest)
    registry = File.join(root,'gates/.serial-confirmation-quarantine')
    FileUtils.mkdir_p(registry)
    claim = {time:Time.now.utc.iso8601,consumed_manifest:File.realpath(manifest),manifest_sha256:digest,attempt:output,training_eligible:false}
    [File.join(registry,"#{digest}.json"),File.join(gate,'CONSUMED.json')].each do |file|
      File.open(file,File::WRONLY|File::CREAT|File::EXCL) { |stream| stream.write(JSON.pretty_generate(claim)) }
      pins[file] = GadgetTransfer.hash(file)
    end
    pins[policy_path] = GadgetTransfer.hash(policy_path)
    _, config, = CompositionRepair.inputs(root,validator)
    rows = GadgetTransfer.json(manifest).map { |row| row.transform_keys(&:to_sym) }
    Dir.mkdir(output)
    scenes = File.join(output,'scenes')
    libs = File.join(scenes,'libraries')
    FileUtils.mkdir_p(libs)
    TEMPLATES.values.map(&:first).uniq.each do |file|
      source = File.join(gate,'scenes','libraries',file)
      copy = File.join(libs,file)
      FileUtils.cp(source,copy)
      pins[copy] = pins.fetch(source)
    end
    File.write(File.join(output,'input-lock.json'),JSON.pretty_generate(files:pins,gate:gate,manifest:manifest,training_eligible:false))
    requests = rows.map do |row|
      {id:row.fetch(:id),prompt:CompositionRepair.prompt(row,'recompose',templates:TEMPLATES),maxTokens:128}
    end
    binary = pins.keys.find { |file| File.basename(file) == 'noop-generate' }
    count = 0
    label = 'Slayer verified draft repair confirmation'
    GadgetComposition.progress(root,label,count,rows.size)
    replies = GadgetTransfer.native(binary,config.merge(cases:requests),output) do
      count += 1
      GadgetComposition.progress(root,label,count,rows.size)
    end
    result = rows.map do |row|
      id = row.fetch(:id)
      raw = replies.fetch(id)
      state = begin
        GadgetComposition.evaluate(raw,templates:TEMPLATES)
      rescue ArgumentError, JSON::ParserError, KeyError
        nil
      end
      outcome = judge(row,state)
      action = outcome.fetch(:action)
      artifact = action && GadgetComposition.materialize(action,File.join(scenes,id),validator,templates:TEMPLATES)
      {id:id,raw:raw.fetch('text'),outcome:outcome.fetch(:outcome),patch:outcome.fetch(:patch),artifact:artifact,
       accepted:outcome.fetch(:outcome) == row.fetch(:expected)}
    end
    pins.each { |file, hash| raise "Changed repair gate input: #{file}" unless GadgetTransfer.hash(file) == hash }
    File.write(File.join(output,'scored.json'),JSON.pretty_generate(result))
    report = {accepted:result.count { |row| row.fetch(:accepted) },generated:count,consumed_manifest:digest,training_eligible:false}
    File.write(File.join(output,'completed.json'),JSON.pretty_generate(report))
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  raise ArgumentError, 'Expected absolute paths' unless input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  case input.keys.sort
  when %w[data_root gate validator] then GadgetRepairConfirmation.freeze(input)
  when %w[data_root gate output validator] then GadgetRepairConfirmation.run(input)
  else raise ArgumentError, 'Unexpected repair gate arguments'
  end
end
