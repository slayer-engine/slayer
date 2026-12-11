require 'tempfile'
require_relative 'run'
require_relative 'part-grounding'

module GadgetComposition
  module_function

  FIXTURE = File.join(__dir__, 'composition.json').freeze
  EVALUATION = File.join(__dir__, 'composition-eval.json').freeze
  TEMPLATES = {
    'planetary-stage' => ['planetary.yaml', true],
    'sealed-filter' => ['power-unit-hardware.yaml', false],
    'surface-condenser' => ['power-unit-hardware.yaml', false]
  }.freeze
  CONFIRMATION_TEMPLATES = TEMPLATES.merge(
    'radial-master-rod' => ['radial-hardware.yaml', false],
    'radial-link-rod' => ['radial-hardware.yaml', false],
    'opposed-diesel-piston' => ['opposed-diesel-hardware.yaml', false],
    'opposed-diesel-wet-liner' => ['opposed-diesel-hardware.yaml', false]
  ).freeze
  EFFICIENCY_TEMPLATES = TEMPLATES.merge(
    'intake-throttle' => ['power-unit-hardware.yaml', false],
    'mechanical-spray-nozzle' => ['power-unit-hardware.yaml', false],
    'mechanical-unit-injector' => ['power-unit-hardware.yaml', true]
  ).freeze
  VIEWS = %w[assembled cutaway exploded].freeze
  NAME = /\A[a-z][a-z0-9-]{0,31}\z/
  INSTRUCTION = <<~TEXT.freeze
    Compose one new Slayer display from two stock visual templates. Output one bare JSON object.
    Format: {"name":"DISPLAY_ID","view":"VIEW","parts":[{"id":"PART_ID","template":"TEMPLATE_ID","at":[X,Y,Z]},{"id":"PART_ID","template":"TEMPLATE_ID","at":[X,Y,Z]}]}.
    Views: assembled, cutaway, exploded. Templates: planetary-stage, sealed-filter, surface-condenser.
    Preserve each requested ID, template and signed position in metres. Reply {} to an informational question.
  TEXT

  def canonical(action, templates: TEMPLATES)
    return {} if action.empty?

    name, view, parts = action.values_at('name', 'view', 'parts')
    unless action.keys.sort == %w[name parts view] && name.is_a?(String) && NAME.match?(name) &&
           VIEWS.include?(view) && parts.is_a?(Array) && parts.size == 2
      raise ArgumentError, 'Expected one valid display with two parts'
    end
    parts.each do |part|
      raise ArgumentError, 'Expected a typed part object' unless part.is_a?(Hash)
      id, template, coordinates = part.values_at('id', 'template', 'at')
      unless part.keys.sort == %w[at id template] && id.is_a?(String) && NAME.match?(id) &&
             templates.key?(template) && coordinates.is_a?(Array) && coordinates.size == 3 &&
             coordinates.all? { |coordinate| coordinate.is_a?(Numeric) && coordinate.finite? && coordinate.abs <= 1 }
        raise ArgumentError, 'Invalid part identity, template or signed position'
      end
    end
    raise ArgumentError, 'Repeated part ID' unless parts.map { |part| part.fetch('id') }.uniq.size == parts.size
    {'name' => name, 'view' => view, 'parts' => parts.sort_by { |part| part.fetch('id') }}
  end

  def materialize(action, file_prefix, validator, templates: TEMPLATES)
    pieces = action.fetch('parts')
    libraries = pieces.map { |part| templates.fetch(part.fetch('template')).first }.uniq.sort
    parts = pieces.map do |part|
      template = part.fetch('template')
      row = {'id' => part.fetch('id'), 'use' => template, 'at' => part.fetch('at')}
      row['bind-drives'] = {'input' => 'display-driver'} if templates.fetch(template).last
      row
    end
    profile = {
      'version' => 'gadget-assembly/v1', 'name' => action.fetch('name'), 'title' => action.fetch('name'),
      'sources' => ['https://github.com/janearc/slayer'],
      'geometry-notes' => 'Visual study built from existing Slayer templates in authored display positions.',
      'libraries' => libraries.map { |file| "libraries/#{file}" },
      'drives' => {'display-driver' => {'hz' => 1}}, 'parts' => parts
    }
    sidecar = "#{file_prefix}.assembly.yaml"
    scene_path = "#{file_prefix}.set.yaml"
    File.write(sidecar, Psych.dump(profile))
    scene = {
      '$schema' => 'https://github.com/janearc/slayer/schemas/ecosystem-v2.json',
      'scene' => {
        'name' => action.fetch('name'), 'setting' => 'space', 'light' => 'none', 'seed' => 1,
        'film' => {'width' => 640, 'height' => 480, 'wide' => 50, 'rays' => 1},
        'cameras' => {'display' => {'location' => {'at' => [1.45, 1.5, 1.1]},
                                   'orientation' => {'look_at' => [0, 0, 0]}}},
        'recipes' => {'composition' => {'gadget-assembly' => {'file' => File.basename(sidecar),
                                                              'component' => action.fetch('view')}}},
        'set' => {'things' => {'display' => {'recipe' => 'composition', 'seed' => 1, 'complexity' => 'quick',
                                           'east' => 0, 'north' => 0}}},
        'world' => {'unit' => 1, 'suns' => {'key' => {'toward' => [-1, 1, 2], 'colour' => {'srgb_linear' => [1.6, 1.55, 1.5]}, 'source' => 'eye'}}}
      }
    }
    bytes = Psych.dump(scene)
    state = GadgetScene.load_scene(validator, scene_path, bytes)
    unless state == {'display' => {'recipe' => 'composition', 'east' => 0, 'north' => 0}}
      raise ArgumentError, 'Compiled display differs from the scene placement'
    end
    File.write(scene_path, bytes)
    {scene: scene_path, assembly: sidecar, parts: parts.size}
  end

  EXACT_ID_EXAMPLE = <<~TEXT.freeze
    Copy the display name and each requested part ID exactly. Keep the name, part ID and template ID in their own fields. Do not decorate an ID with a view or a template word.
    Example request: Build the cutaway named case-card. Put the sealed-filter called clip at [0.13,0,0] and the planetary-stage called loop at [-0.14,0,0].
    Example answer: {"name":"case-card","view":"cutaway","parts":[{"id":"clip","template":"sealed-filter","at":[0.13,0,0]},{"id":"loop","template":"planetary-stage","at":[-0.14,0,0]}]}
  TEXT
  MAP_INSTRUCTION = <<~TEXT.freeze
    Compose one new Slayer display from two stock visual templates. Output one bare JSON object.
    Format: {"name":"display-id","view":"view-id","parts":{"first-part-id":["template-id",X,Y,Z],"second-part-id":["template-id",X,Y,Z]}}.
    Views: assembled, cutaway, exploded. Templates: planetary-stage, sealed-filter, surface-condenser.
    Use each exact requested part ID as a key in parts. Each value starts with its template ID followed by its signed position in metres. Preserve the exact display ID. Reply {} to an informational question.
    Example request: Build the cutaway named case-card. Put the sealed-filter called clip at [0.13,0,0] and the planetary-stage called loop at [-0.14,0,0].
    Example answer: {"name":"case-card","view":"cutaway","parts":{"clip":["sealed-filter",0.13,0,0],"loop":["planetary-stage",-0.14,0,0]}}
  TEXT
  PROTOCOLS = %w[baseline lowercase-example copy-ids worked-example part-map grounded-map].freeze

  def prompt(request, protocol = 'baseline', templates: TEMPLATES)
    instruction = case protocol
                  when 'lowercase-example', 'worked-example'
                    lower = INSTRUCTION.gsub('DISPLAY_ID', 'display-id').gsub('PART_ID','part-id')
                      .gsub('TEMPLATE_ID','template-id').gsub('"VIEW"','"view-id"')
                    protocol == 'worked-example' ? lower + EXACT_ID_EXAMPLE : lower
                  when 'copy-ids'
                    INSTRUCTION + "Keep each requested display and part ID byte for byte. Use lowercase letters and hyphens as named. Copy template IDs exactly as listed.\n"
                  when 'part-map', 'grounded-map'
                    MAP_INSTRUCTION
                  else INSTRUCTION
                  end
    if templates != TEMPLATES
      instruction = instruction.sub("Templates: #{TEMPLATES.keys.join(', ')}.", "Templates: #{templates.keys.join(', ')}.")
    end
    "<|im_start|>system\n#{instruction}<|im_end|>\n<|im_start|>user\n" \
      "#{request}<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
  end

  def evaluate(answer, templates: TEMPLATES, protocol: 'baseline', request: nil)
    unless answer.values_at('completed', 'completionKind', 'routedToNoop') == [true, 'model-eos', false]
      raise ArgumentError, 'Expected complete decoder answer'
    end
    bytes = answer.fetch('text')
    raise ArgumentError, 'Reply is outside the typed action budget' unless bytes.bytesize.between?(2, 1536)
    action = JSON.parse(bytes, object_class: GadgetScene::UniqueKeys, max_nesting: 6)
    raise ArgumentError, 'Expected a JSON object' unless action.is_a?(Hash)
    if %w[part-map grounded-map].include?(protocol) && !action.empty?
      parts = action['parts']
      unless action.keys.sort == %w[name parts view] && parts.is_a?(Hash) && parts.size == 2 &&
             parts.values.all? { |part| part.is_a?(Array) && part.size == 4 }
        raise ArgumentError, 'Expected two part IDs with a template and three coordinates each'
      end
      named = parts.map do |id, (template, x, y, z)|
        id = GadgetPartGrounding.resolve(id, template, request) if protocol == 'grounded-map'
        {'id' => id, 'template' => template, 'at' => [x, y, z]}
      end
      action = {'name' => action.fetch('name'), 'view' => action.fetch('view'), 'parts' => named}
    end
    canonical(action, templates: templates)
  end

  def progress(root, title, done, total)
    Tempfile.create('.composition-progress-', root) do |file|
      file.write(JSON.generate(name: title, phase: 'eval', done: done, total: total, updated_at: Time.now.to_i) + "\n")
      file.close
      File.rename(file.path, File.join(root, 'training.json'))
    end
  end

  def run(input, study: nil)
    protocol = input.fetch('protocol', 'baseline')
    raise ArgumentError, 'Unknown composition protocol' unless PROTOCOLS.include?(protocol)
    dataset = input.fetch('dataset', 'development')
    raise ArgumentError, 'Unknown composition dataset' unless %w[development checkpoint-comparison].include?(dataset)
    fixture = study ? study.fetch(:fixture) : (dataset == 'checkpoint-comparison' ? EVALUATION : FIXTURE)
    templates = study ? study.fetch(:templates, CONFIRMATION_TEMPLATES) : TEMPLATES
    paths = input.reject { |key, _| %w[protocol dataset].include?(key) }
    keys = paths.keys.sort
    unless (%w[data_root output validator] == keys || %w[adapter_trial data_root output validator] == keys) &&
           paths.values.all? { |value| value.is_a?(String) && value.start_with?('/') }
      raise ArgumentError, 'Expected absolute data_root, output and validator paths'
    end
    root, output, validator = paths.values_at('data_root', 'output', 'validator')
    checkout = GadgetTransfer::REPOSITORY
    clean, status = Open3.capture2('git', '-C', checkout, 'status', '--porcelain')
    commit, head_status = Open3.capture2('git', '-C', checkout, 'rev-parse', 'HEAD')
    raise 'Commit the composition fixture before inference' unless status.success? && clean.empty? && head_status.success?
    dev = File.join(root, 'runs/qwen35-gadget-authoring.20261130-a/input-lock.json')
    pins = GadgetTransfer.json(dev).fetch('files')
    reference = File.join(root, 'toolchains/mlx-swift-20261130/two-control-batch-adoption-v1.json')
    vars = GadgetTransfer.json(reference).fetch('template')
    binary = pins.keys.find { |file| File.basename(file) == 'noop-generate' }
    raise 'Missing verified composition runtime' unless binary && pins.key?(validator)
    libs = File.join(checkout, 'manufacture/propulsion/libraries')
    source_libraries = templates.values.map(&:first).uniq.sort.map { |file| File.join(libs, file) }
    ([dev, fixture] + source_libraries).each { |file| pins[file] = GadgetTransfer.hash(file) }
    pins.merge!(study.fetch(:pins)) if study
    adapter = vars.fetch('adapter')
    if paths.key?('adapter_trial')
      trial = paths.fetch('adapter_trial')
      unless trial.start_with?("#{root}/runs/qwen35-gadget-composition-lora.") && File.realpath(trial) == trial
        raise 'Unexpected adapter trial directory'
      end
      receipt_path = File.join(trial, 'completed.json')
      receipt = GadgetTransfer.json(receipt_path)
      original_hash = pins.fetch(File.join(adapter, 'adapters.safetensors'))
      unless receipt.values_at('parent_sha256', 'steps', 'heldout_used', 'promoted') == [original_hash, 48, false, false] &&
             receipt.fetch('adapter') == File.join(trial, 'adapter')
        raise 'Unexpected adapter provenance'
      end
      adapter = receipt.fetch('adapter')
      weight = File.join(adapter, 'adapters.safetensors')
      config = File.join(adapter, 'adapter_config.json')
      pins.merge!(receipt_path => GadgetTransfer.hash(receipt_path), weight => receipt.fetch('adapter_sha256'), config => receipt.fetch('config_sha256'))
    end
    pins.each { |file, hash| raise "Frozen input changed: #{file}" unless GadgetTransfer.hash(file) == hash }

    rows = GadgetTransfer.json(fixture)
    Dir.mkdir(output)
    folder = File.join(output, 'scenes')
    library_path = File.join(folder, 'libraries')
    FileUtils.mkdir_p(library_path)
    source_libraries.each do |file|
      staged = File.join(library_path, File.basename(file))
      FileUtils.cp(file, staged)
      pins[staged] = pins.fetch(file)
    end
    rows.each do |row|
      target = canonical(row.fetch('target'), templates: templates)
      materialize(target, File.join(folder, "reference-#{row.fetch('id')}"), validator, templates: templates) unless target.empty?
    end
    File.write(File.join(output, 'input-lock.json'), JSON.pretty_generate(
      source: commit.strip, slayer_release: GadgetTransfer::RELEASE, files: pins, protocol: protocol, fixture: fixture,
      dataset: study ? study.fetch(:dataset, 'family-confirmation') : dataset,
      scope: study ? 'One-use family confirmation' : 'Development only',
      training_eligible: false, rotary_opened: false, marine_opened: false
    ))
    requests = rows.map { |row| {id: row.fetch('id'), prompt: prompt(row.fetch('request'), protocol, templates: templates), maxTokens: 128} }
    runtime = {model: vars.fetch('model'), adapter: adapter, cacheBytes: vars.fetch('cacheBytes'),
               variants: [{name: 'disabled'}], cases: requests}
    tally = study ? study.fetch(:tally) : {name: "Slayer composition #{protocol}", done: 0, total: rows.size}
    progress(root, *tally.values_at(:name, :done, :total))
    replies = GadgetTransfer.native(binary, runtime, output) do
      tally[:done] += 1
      progress(root, *tally.values_at(:name, :done, :total))
    end
    results = rows.map do |row|
      id = row.fetch('id')
      target = canonical(row.fetch('target'), templates: templates)
      record = {id: id, target: target, actual: replies.fetch(id).fetch('text')}
      begin
        action = evaluate(replies.fetch(id), templates: templates, protocol: protocol, request: row.fetch('request'))
        raise ArgumentError, 'Action differs from the requested display' unless action == target
        artifact = materialize(action, File.join(folder, "model-#{id}"), validator, templates: templates) unless action.empty?
        record.merge(accepted: true, artifact: artifact, effective_action: action)
      rescue ArgumentError, JSON::ParserError, KeyError => error
        record.merge(accepted: false, error: error.message)
      end
    end
    pins.each { |file, hash| raise "Frozen input changed during evaluation: #{file}" unless GadgetTransfer.hash(file) == hash }
    File.write(File.join(output, 'scored.json'), JSON.pretty_generate(results))
    report = {
      time: Time.now.utc.iso8601, source: commit.strip, protocol: protocol, planned: rows.size, accepted: results.count { |row| row.fetch(:accepted) },
      assemblies: results.count { |row| row[:artifact] }, fresh_gate_used: !study.nil?,
      tested_adapter: adapter, reference_adapter: vars.fetch('adapter')
    }
    File.write(File.join(output, 'completed.json'), JSON.pretty_generate(report))
    puts JSON.generate(report)
  end
end

GadgetComposition.run(JSON.parse(STDIN.read(8193))) if $PROGRAM_NAME == __FILE__
