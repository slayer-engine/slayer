require 'digest'
require 'fileutils'
require 'time'
require 'timeout'
require_relative 'scene'
require_relative 'coordinates'

module GadgetTransfer
  module_function

  REPOSITORY = File.expand_path('../../..', __dir__).freeze
  FIXTURE = File.join(__dir__, 'development.json').freeze
  AUTHORING = File.join(__dir__, 'authoring.json').freeze
  COORDINATES = File.join(__dir__, 'coordinate-development.json').freeze
  PLACEMENT_PROTOCOLS = %w[stock-exhibit stock-coordinate-direct stock-coordinate-refs].freeze
  RELEASE = 'd2c1daa73ddea983c44b555c65e7d911120aa37d'.freeze
  INSTRUCTION = <<~TEXT.freeze
    Return exactly one JSON object for editing a Slayer display scene. Reply {} for a question with no edit.
    For a display change return {"thing":"EXHIBIT_ID","field":"recipe","op":"set","value":"RECIPE_ID"}.
    An exhibit ID identifies a placement. A recipe ID selects geometry, even when it has the same name as a placement.
    For a movement return {"thing":"EXHIBIT_ID","field":"east","op":"add","value":NUMBER}, or use north.
    East and north are positive. West is negative east and south is negative north. Use set for an absolute coordinate.
    Choose existing IDs from the supplied state. Change only the requested field. Emit bare JSON with no explanation.
  TEXT

  def json(path)
    JSON.parse(File.read(path))
  end

  def hash(path)
    Digest::SHA256.file(path).hexdigest
  end

  RECIPE_IDS = "For a recipe edit, value must be the key in the recipe map, even when the request names its view label. If the map contains \"open-demo\":\"cutaway\", output \"open-demo\".\n".freeze

  def prompt(state, recipes, request, protocol)
    instruction = case protocol
                  when 'recipe-keys' then INSTRUCTION + RECIPE_IDS
                  when 'view-label', 'view-or-recipe'
                    INSTRUCTION.sub('"field":"recipe","op":"set","value":"RECIPE_ID"', '"field":"view","op":"set","value":"VIEW_LABEL"')
                      .sub('A recipe ID selects geometry, even when it has the same name as a placement.', 'For a display change, use the view label shown as a value in the recipe map.')
              when 'single-selector', *PLACEMENT_PROTOCOLS
                INSTRUCTION.sub('RECIPE_ID', 'SELECTOR').sub('A recipe ID selects geometry, even when it has the same name as a placement.', 'For a display change the selector may be an existing recipe ID or its view label. The scene resolves it if it names exactly one recipe.')
                  else INSTRUCTION
                  end
    if PLACEMENT_PROTOCOLS.include?(protocol)
      instruction += "For a new display return {\"op\":\"place\",\"thing\":\"NEW_EXHIBIT_ID\",\"recipe\":\"SELECTOR\",\"east\":NUMBER,\"north\":NUMBER}. The ID is the requested new name. Use signed absolute world coordinates. A recipe ID or its view label may be the selector. Current exhibits may only be changed by their existing edit actions.\n"
    end
    coordinate_context = ''
    if protocol == 'stock-coordinate-refs'
      instruction = instruction.sub('"east":NUMBER,"north":NUMBER', '"east":"NUMBER_ID","north":"NUMBER_ID"')
      instruction += "For placement choose one literal ID for each coordinate. The values beside the IDs are exact signed decimals. Use numeric values for ordinary changes to existing exhibits.\n"
      coordinate_context = "Number IDs: #{JSON.generate(GadgetCoordinates.literals(request))}\n"
    end
    if protocol == 'view-or-recipe'
      instruction += "When the request explicitly names a recipe, you may return field recipe with a literal recipe ID from the keys of the map.\n"
    end
    "<|im_start|>system\n#{instruction}<|im_end|>\n<|im_start|>user\n" \
      "Exhibits: #{JSON.generate(state)}\nRecipe IDs mapped to views: #{JSON.generate(recipes)}\n" \
      "#{coordinate_context}Request: #{request}<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
  end

  def profiles(validator, fixture: FIXTURE, source_root: REPOSITORY)
    json(fixture).to_h do |sequence|
      origin = File.expand_path(sequence.fetch('source'), source_root)
      raise 'Scene origin escaped the fixture root' unless origin.start_with?("#{source_root}/")
      bytes = File.read(origin)
      state = GadgetScene.load_scene(validator, origin, bytes)
      [sequence.fetch('id'), {origin: origin, source: sequence, current: [bytes, state], choices: GadgetScene.recipes(bytes)}]
    end
  end

  def source_files(origin, source_root: REPOSITORY)
    source = GadgetScene.document(File.read(origin)).fetch('scene').fetch('recipes')
    next_files = source.values.map { |recipe| File.expand_path(recipe.fetch('gadget-assembly').fetch('file'), File.dirname(origin)) }
    files = [origin]
    until next_files.empty?
      file = next_files.shift
      next if files.include?(file)
      raise 'Pilot sidecar is outside the pinned source tree' unless file.start_with?("#{source_root}/manufacture/propulsion/")
      files << file
      libraries = GadgetScene.document(File.read(file)).fetch('libraries', [])
      next_files.concat(libraries.map { |name| File.expand_path(name, File.dirname(file)) })
    end
    files
  end

  def check_expected(validator, item)
    bytes, state = item.fetch(:current)
    item.fetch(:source).fetch('turns').each do |turn|
      original = state
      action = turn.fetch('target')
      bytes, state = GadgetScene.apply(action, bytes, state, item.fetch(:choices))
      raise 'Reference action is already satisfied' if !action.empty? && original == state
      parsed = GadgetScene.load_scene(validator, item.fetch(:origin), bytes)
      raise 'Reference target differs from the Slayer reader' unless parsed == state
    end
  end

  def native(binary, request, out)
    File.write(File.join(out, 'request.json'), JSON.pretty_generate(request))
    Open3.popen3(binary) do |writer, reader, stderr, process|
      error = Thread.new { File.write(File.join(out, 'stderr.log'), stderr.read) }
      begin
        Timeout.timeout(220) do
          writer.write(JSON.generate(request))
          writer.close
          File.open(File.join(out, 'raw.jsonl'), 'wb') do |file|
            if block_given?
              reader.each_line do |line|
                file.write(line)
                file.flush
                yield
              end
            else
              IO.copy_stream(reader, file)
            end
          end
          error.value
          status = process.value
          File.write(File.join(out, 'terminal.json'), JSON.generate(exitstatus: status.exitstatus, termsig: status.termsig))
          raise 'Native baseline failed' unless status.success?
        end
      rescue Timeout::Error
        Process.kill('KILL', process.pid) if process.alive?
        raise
      end
    end
    rows = File.readlines(File.join(out, 'raw.jsonl')).map { |line| JSON.parse(line) }
    ids = request.fetch(:cases).map { |row| row.fetch(:id) }
    unless rows.map { |row| row.fetch('caseID') } == ids && rows.all? { |row| row.fetch('variant') == 'disabled' }
      raise 'Native reply set or readout mode differs from the request'
    end
    rows.to_h { |row| [row.fetch('caseID'), row] }
  end

  def assess(validator, item, turn, reply, directory, id, protocol)
    return {status: 'blocked'} unless item[:current]

    bytes, state = item.fetch(:current)
    target = turn.fetch('target')
    row = {source_state: state, target: target}
    begin
      action = GadgetScene.parse_action(reply)
      raise ArgumentError, 'Placement is outside this protocol' if action['op'] == 'place' && !PLACEMENT_PROTOCOLS.include?(protocol)
      bind = protocol == 'view-label' || (protocol == 'view-or-recipe' && action['field'] == 'view')
      effective = bind ? GadgetScene.bind_view(action, item.fetch(:choices)) : action
      effective = GadgetScene.bind_selector(action, item.fetch(:choices)) if protocol == 'single-selector' || PLACEMENT_PROTOCOLS.include?(protocol)
      effective = GadgetCoordinates.resolve(effective, turn.fetch('request')) if protocol == 'stock-coordinate-refs'
      artifact, proposal = GadgetScene.apply(effective, bytes, state, item.fetch(:choices))
      row.merge!(action: action, resolved_action: effective, proposed_state: proposal)
      parsed = GadgetScene.load_scene(validator, item.fetch(:origin), artifact)
      raise ArgumentError, 'Slayer resolved a different placement' unless parsed == proposal

      _, expected = GadgetScene.apply(target, bytes, state, item.fetch(:choices))
      if proposal != expected || (target.empty? && !action.empty?)
        raise ArgumentError, 'Accepted scene shape misses the requested target'
      end
      file = File.join(directory, "#{id}.set.yaml")
      File.write(file, artifact)
      item[:current] = [artifact, parsed]
      row.merge(status: 'accepted', candidate_file: file, slayer_read: true, exact_target: true)
    rescue ArgumentError, JSON::ParserError, KeyError => error
      item[:current] = nil
      row.merge(status: 'failed', error: error.message)
    end
  end

  def run(input, study: nil)
    protocol = input.fetch('protocol', 'baseline')
    raise ArgumentError, 'Unknown protocol' unless (%w[baseline recipe-keys view-label view-or-recipe single-selector] + PLACEMENT_PROTOCOLS).include?(protocol)
    paths = input.reject { |key, _| key == 'protocol' }
    root, output, validator = paths.values_at('data_root', 'output', 'validator')
    unless paths.keys.sort == %w[data_root output validator] && paths.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
      raise ArgumentError, 'Expected absolute data_root, output and validator paths'
    end
    commit, status = Open3.capture2('git', '-C', REPOSITORY, 'rev-parse', 'HEAD')
    clean, clean_status = Open3.capture2('git', '-C', REPOSITORY, 'status', '--porcelain')
    raise 'Commit and clean the fixture checkout before inference' unless status.success? && clean_status.success? && clean.empty?
    reference_path = File.join(root, 'toolchains/mlx-swift-20261130/two-control-batch-adoption-v1.json')
    reference = json(reference_path)
    vars = reference.fetch('template')
    historical = File.join(root, 'runs/qwen35-noop-head.20261129-81821-1simcif')
    binary = File.join(historical, 'runtime/noop-generate')
    proof_path = File.join(historical, 'generation-started.json')
    proof = json(proof_path)
    pins = reference.fetch('frozen_inputs').merge(binary => proof.fetch('backend_sha256'))
    if study && (protocol == 'stock-exhibit') != %w[marine-turbine authored-stock-confirmation].include?(study[:family])
      raise ArgumentError, 'Protocol does not match the frozen fixture family'
    end
    rotary = study && !study.key?(:family)
    fixture = if study
                study.fetch(:fixture)
              elsif protocol == 'stock-exhibit'
                AUTHORING
              elsif PLACEMENT_PROTOCOLS.include?(protocol)
                COORDINATES
              else
                FIXTURE
              end
    source_root = study ? study.fetch(:source_root) : REPOSITORY
    if study
      pins.merge!(study.fetch(:pins)) do |file, operator_hash, frozen_hash|
        raise "Conflicting pinned identity: #{file}" unless operator_hash == frozen_hash
        operator_hash
      end
    end
    [proof_path, reference_path, validator, fixture].each { |file| pins[file] ||= hash(file) }
    items = profiles(validator, fixture: fixture, source_root: source_root)
    items.each_value do |item|
      source_files(item.fetch(:origin), source_root: source_root).each { |file| pins[file] ||= hash(file) }
      check_expected(validator, item)
    end
    pins.each { |file, expected| raise "Frozen input changed: #{file}" unless hash(file) == expected }
    Dir.mkdir(output)
    planned = items.size * 3
    File.write(File.join(output, 'input-lock.json'), JSON.pretty_generate(
      source: commit.strip, slayer_release: RELEASE, protocol: protocol, files: pins, model_baseline: 'blend-95',
      development_families: %w[planetary-gearbox inline-piston], reserved_family: 'rotary', rotary_opened: !!rotary,
      fixture: fixture, source_root: source_root, gate_family: study && study.fetch(:family, 'rotary'), head_enabled: false, training_eligible: false
    ))
    evidence = []
    3.times do |turn_index|
      directory = File.join(output, "turn-#{turn_index + 1}")
      Dir.mkdir(directory)
      inputs = items.each_with_object([]) do |(id, item), active|
        next unless item[:current]
        turn = item.fetch(:source).fetch('turns').fetch(turn_index)
        active << {id: id, prompt: prompt(item.fetch(:current).last, item.fetch(:choices), turn.fetch('request'), protocol), maxTokens: 96}
      end
      request = {
        model: vars.fetch('model'), adapter: vars.fetch('adapter'), cacheBytes: vars.fetch('cacheBytes'),
        variants: [{name: 'disabled'}], cases: inputs
      }
      replies = inputs.empty? ? {} : native(binary, request, directory)
      items.each do |id, item|
        turn = item.fetch(:source).fetch('turns').fetch(turn_index)
        evidence << assess(validator, item, turn, replies[id], directory, id, protocol).merge(
          id: id, turn: turn_index + 1, request: turn.fetch('request')
        )
      end
      File.write(File.join(output, 'turns.json'), JSON.pretty_generate(evidence))
      temp = File.join(output, 'progress.tmp')
      File.write(temp, JSON.generate(name: "Slayer gadget #{protocol}", phase: 'eval',
                                     done: evidence.size, total: planned, updated_at: Time.now.to_i))
      File.rename(temp, File.join(root, 'training.json'))
    end
    pins.each { |file, expected| raise "Frozen input changed during evaluation: #{file}" unless hash(file) == expected }
    result = {
      time: Time.now.utc.iso8601, planned: evidence.size, source: commit.strip, slayer_release: RELEASE, protocol: protocol,
      by_status: evidence.group_by { |entry| entry.fetch(:status) }.transform_values(&:size),
      complete_sequences: evidence.group_by { |entry| entry.fetch(:id) }.count { |_, turns| turns.all? { |turn| turn[:status] == 'accepted' } },
      rotary_opened: !!rotary, rendered: false, model_weights_changed: false
    }
    File.write(File.join(output, 'completed.json'), JSON.pretty_generate(result))
    puts JSON.generate(result)
  end
end

GadgetTransfer.run(JSON.parse(STDIN.read(8193))) if $PROGRAM_NAME == __FILE__
