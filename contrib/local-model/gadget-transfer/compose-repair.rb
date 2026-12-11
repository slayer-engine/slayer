require_relative 'compose'
require_relative 'rotary-gate'

module CompositionRepair
  module_function

  ARMS = %w[recompose patch].freeze
  ANCHOR = 'qwen35-gadget-composition-worked-parent.20261130-a'.freeze
  FAULTS = %w[display-name view unknown-template repeated-id sign incomplete-vector missing-template wrong-template satisfied-a satisfied-b].freeze
  INPUT_SYSTEM = <<~TEXT.freeze
    Repair a draft for a two-part Slayer display. The user supplies the intended request, the draft, and an observed verifier result.
    Make the smallest change. Keep all other fields. Reply with {} if the draft already meets the request.
    Output one bare JSON object {"path":["parts",0,"id"],"value":"part-id"}. The number is the zero-based draft part index.
    Allowed paths are ["name"], ["view"], ["parts",INDEX,"id"], ["parts",INDEX,"template"], ["parts",INDEX,"at"], and ["parts",INDEX,"at",AXIS].
    Use the original requested labels and signed metre coordinates exactly.
    Example: If the request calls the part bead, and draft part index 1 incorrectly has ID mist, output {"path":["parts",1,"id"],"value":"bead"}.
  TEXT

  def target(index)
    view = GadgetComposition::VIEWS.fetch(index % 3)
    catalogue = GadgetComposition::TEMPLATES.keys
    {'name'=>"repair-proof-#{51 + index}",'view'=>view,'parts'=>[
      {'id'=>"foil-#{index + 4}",'template'=>catalogue.fetch(index % 3),'at'=>[-0.21,(30 + index) / 1000.0,0.015]},
      {'id'=>"rib-#{index + 8}",'template'=>catalogue.fetch((index + 1) % 3),'at'=>[0.18,-0.09,index / 1000.0]}
    ]}
  end

  def draft_for(fault, original)
    draft = Marshal.load(Marshal.dump(original))
    first, second = draft.fetch('parts')
    case fault
    when 'display-name' then draft['name'] += '-draft'
    when 'view' then draft['view'] = (GadgetComposition::VIEWS - [draft.fetch('view')]).first
    when 'unknown-template' then first['template'] += '-old'
    when 'repeated-id' then second['id'] = first.fetch('id')
    when 'sign' then first.fetch('at')[0] *= -1
    when 'incomplete-vector' then second.fetch('at').pop
    when 'missing-template' then second.delete('template')
    when 'wrong-template' then second['template'] = first.fetch('template')
    end
    draft
  end

  def plans
    FAULTS.each_with_index.map do |fault,index|
      expected = GadgetComposition.canonical(target(index))
      first, last = expected.fetch('parts').map do |part|
        "#{part.fetch('template')} as #{part.fetch('id')} at #{JSON.generate(part.fetch('at'))}"
      end
      query = "Build the #{expected.fetch('view')} display named #{expected.fetch('name')}. Put #{last} and #{first}."
      {id:fault,target:expected,request:query,draft:draft_for(fault,expected)}
    end
  end

  def prompt(row, arm, templates: GadgetComposition::TEMPLATES)
    return GadgetComposition.prompt(row.fetch(:request),'worked-example',templates:templates) if arm == 'recompose'
    "<|im_start|>system\n#{INPUT_SYSTEM}<|im_end|>\n<|im_start|>user\n" \
      "Request: #{row.fetch(:request)}\nDraft: #{JSON.generate(row.fetch(:draft))}\n" \
      "Verifier: #{row.fetch(:diagnostic)}<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
  end

  def inspect_draft(row, folder, validator, templates: GadgetComposition::TEMPLATES)
    current = GadgetComposition.canonical(row.fetch(:draft),templates:templates)
  rescue ArgumentError => error
    "Shape rejected: #{error.message}"
  else
    id = row.fetch(:id)
    GadgetComposition.materialize(current,File.join(folder,"draft-#{id}"),validator,templates:templates)
    current == row.fetch(:target) ? 'Slayer read the draft and it meets the supplied target.' :
      'Slayer read the draft. One requested value differs.'
  end

  def apply(draft, patch)
    copy = Marshal.load(Marshal.dump(draft))
    return copy if patch.empty?
    raise ArgumentError, 'Expected one patch path with value' unless patch.keys.sort == %w[path value]
    path, value = patch.values_at('path','value')
    if [%w[name],%w[view]].include?(path)
      copy[path.first] = value
      return copy
    end
    unless path.is_a?(Array) && [3,4].include?(path.size) && path.first == 'parts' && path[1].is_a?(Integer) && (0..1).cover?(path[1])
      raise ArgumentError, 'Patch cannot edit that location'
    end
    part = copy.fetch('parts').fetch(path[1])
    field = path[2]
    if path.size == 3 && %w[id template at].include?(field)
      part[field] = value
    elsif path.size == 4 && field == 'at' && path[3].is_a?(Integer) && (0..2).cover?(path[3]) && part.fetch('at').size == 3
      part.fetch('at')[path[3]] = value
    else
      raise ArgumentError, 'Patch cannot edit that field'
    end
    copy
  end

  def evaluate(record,row,arm)
    return [GadgetComposition.evaluate(record), nil] if arm == 'recompose'
    unless record.values_at('completed','completionKind','routedToNoop') == [true,'model-eos',false]
      raise ArgumentError, 'Expected a complete native patch'
    end
    text = record.fetch('text')
    raise ArgumentError, 'Patch exceeds its byte budget' unless text.bytesize.between?(2,512)
    patch = JSON.parse(text,object_class:GadgetScene::UniqueKeys,max_nesting:4)
    raise ArgumentError, 'Patch must be an object' unless patch.is_a?(Hash)
    [GadgetComposition.canonical(apply(row.fetch(:draft),patch)), patch]
  end

  def inputs(root, validator)
    home = File.join(root,'runs',ANCHOR)
    sources = %w[input-lock request independent-replay].map { |name| File.join(home,"#{name}.json") }
    lock, native, audit = sources.map { |file| GadgetTransfer.json(file) }
    unless audit.values_at('protocol','accepted','replies') == ['worked-example',12,12] && lock.fetch('files').key?(validator)
      raise 'Missing pinned local composer and validator'
    end
    pins = lock.fetch('files')
    assets = GadgetComposition::TEMPLATES.values.map(&:first).uniq.map do |file|
      File.join(GadgetTransfer::REPOSITORY,'manufacture/propulsion/libraries',file)
    end
    (sources + assets).each { |file| pins[file] = GadgetTransfer.hash(file) }
    [pins,native.reject { |key,_| key == 'cases' }.transform_keys(&:to_sym),assets]
  end

  def preflight(output,validator,assets,pins,rows: plans,templates: GadgetComposition::TEMPLATES)
    scenes = File.join(output,'scenes')
    libraries = File.join(scenes,'libraries')
    FileUtils.mkdir_p(libraries)
    assets.each do |file|
      copy = File.join(libraries,File.basename(file))
      FileUtils.cp(file,copy)
      pins[copy] = pins.fetch(file)
    end
    gold = rows.map do |row|
      id = row.fetch(:id)
      artifact = GadgetComposition.materialize(row.fetch(:target),File.join(scenes,"reference-#{id}"),validator,templates:templates)
      artifact.values_at(:scene,:assembly).each { |file| pins[file] = GadgetTransfer.hash(file) }
      row.merge(diagnostic:inspect_draft(row,scenes,validator,templates:templates))
    end
    [gold,scenes]
  end

  def run(input)
    root, output, validator = input.values_at('data_root','output','validator')
    commit = RotaryGate.checked_commit
    pins, native, assets = inputs(root,validator)
    pins.each { |file, hash| raise "Frozen repair input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    Dir.mkdir(output)
    rows, scenes = preflight(output,validator,assets,pins)
    fixture = File.join(output,'plans.json')
    File.write(fixture,JSON.pretty_generate(rows))
    pins[fixture] = GadgetTransfer.hash(fixture)
    File.write(File.join(output,'input-lock.json'),JSON.pretty_generate(source:commit,files:pins,planned_per_arm:rows.size,training_eligible:false))
    binary = pins.keys.find { |file| File.basename(file) == 'noop-generate' }
    done = 0
    label = 'Slayer one-field gadget draft repair'
    GadgetComposition.progress(root,label,done,rows.size * ARMS.size)
    counts = ARMS.to_h do |arm|
      requests = rows.map do |row|
        {id:row.fetch(:id),prompt:prompt(row,arm),maxTokens:arm == 'patch' ? 72 : 128}
      end
      dir = File.join(output,arm)
      Dir.mkdir(dir)
      replies = GadgetTransfer.native(binary,native.merge(cases:requests),dir) do
        done += 1
        GadgetComposition.progress(root,label,done,rows.size * ARMS.size)
      end
      judged = rows.map do |row|
        id = row.fetch(:id)
        reply = replies.fetch(id)
        item = {id:id,raw:reply.fetch('text')}
        begin
          action, patch = evaluate(reply,row,arm)
          raise ArgumentError, 'Response did not reach the exact original request' unless action == row.fetch(:target)
          proof = GadgetComposition.materialize(action,File.join(scenes,"#{arm}-#{id}"),validator)
          item.merge(accepted:true,patch:patch,artifact:proof)
        rescue ArgumentError, KeyError, JSON::ParserError => error
          item.merge(accepted:false,error:error.message)
        end
      end
      File.write(File.join(dir,'scored.json'),JSON.pretty_generate(judged))
      [arm,judged.count { |row| row.fetch(:accepted) }]
    end
    pins.each { |file, hash| raise "Frozen repair input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    report = {tested:counts,planned_per_arm:rows.size,replies:done,source:commit,training_eligible:false}
    File.write(File.join(output,'completed.json'),JSON.pretty_generate(report))
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  unless input.keys.sort == %w[data_root output validator] && input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
    raise ArgumentError, 'Expected absolute data_root, output and validator paths'
  end
  CompositionRepair.run(input)
end
