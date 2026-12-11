require_relative 'compose-repair'

module GadgetRepairDiff
  module_function

  def differences(draft, proposal, parts)
    changes = %w[name view].each_with_object([]) do |field, output|
      value = proposal.fetch(field)
      output << {'path'=>[field],'value'=>value} unless draft[field] == value
    end
    draft.fetch('parts').zip(parts).each_with_index do |(before,after),index|
      %w[id template at].each do |field|
        value = after.fetch(field)
        original = before[field]
        next if original == value
        path = ['parts',index,field]
        if field == 'at' && original.is_a?(Array) && original.size == 3
          indices = (0..2).select { |axis| original[axis] != value[axis] }
          if indices.size == 1
            axis = indices.first
            changes << {'path'=>path+[axis],'value'=>value[axis]}
            next
          end
        end
        changes << {'path'=>path,'value'=>value}
      end
    end
    changes
  end

  def derive(draft, proposal, templates: GadgetComposition::TEMPLATES)
    unless draft.is_a?(Hash) && draft['parts'].is_a?(Array) && draft['parts'].size == 2 &&
           draft['parts'].all? { |part| part.is_a?(Hash) }
      raise ArgumentError, 'Expected a two-part draft to repair'
    end
    intent = GadgetComposition.canonical(proposal,templates:templates)
    raise ArgumentError, 'Missing exact replacement intent' if intent.empty?
    candidates = intent.fetch('parts').permutation.map { |order| differences(draft,intent,order) }
      .select { |changes| changes.size <= 1 }.map { |changes| changes.first || {} }.uniq
    accepted = candidates.select do |patch|
      begin
        GadgetComposition.canonical(CompositionRepair.apply(draft,patch),templates:templates) == intent
      rescue ArgumentError, KeyError
        false
      end
    end
    raise ArgumentError, 'No unique bounded repair fits the replacement intent' unless accepted.one?
    accepted.first
  end

  def replay(input)
    run, output, validator = input.values_at('run','output','validator')
    commit = RotaryGate.checked_commit
    lock, proof, plans = %w[input-lock independent-comparison plans].map do |name|
      GadgetTransfer.json(File.join(run,"#{name}.json"))
    end
    pins = lock.fetch('files')
    unless proof.fetch('accepted').fetch('recompose') == 10 && pins.key?(validator)
      raise 'Expected an exact independently audited recomposition arm'
    end
    archive = File.join(run,'recompose')
    paths = [File.join(run,'independent-comparison.json'),*%w[request.json raw.jsonl terminal.json scored.json].map { |name| File.join(archive,name) }]
    paths.each { |file| pins[file] = GadgetTransfer.hash(file) }
    pins.each { |file, hash| raise "Changed archived repair input: #{file}" unless GadgetTransfer.hash(file) == hash }
    raw = File.readlines(File.join(archive,'raw.jsonl')).map { |line| JSON.parse(line) }
    requests = GadgetTransfer.json(File.join(archive,'request.json')).fetch('cases')
    raise 'Unexpected archival coverage' unless [raw.size,requests.size,plans.size].uniq == [10]
    Dir.mkdir(output)
    scenes = File.join(output,'scenes')
    libraries = File.join(scenes,'libraries')
    FileUtils.mkdir_p(libraries)
    GadgetComposition::TEMPLATES.values.map(&:first).uniq.each do |library|
      source = File.join(run,'scenes','libraries',library)
      staged = File.join(libraries,library)
      FileUtils.cp(source,staged)
      raise 'Library copy differs from the archived bytes' unless GadgetTransfer.hash(staged) == pins.fetch(source)
    end
    results = plans.zip(raw,requests).map do |plan,reply,saved|
      row = plan.transform_keys(&:to_sym)
      id = row.fetch(:id)
      unless saved.values_at('id','prompt') == [id,CompositionRepair.prompt(row,'recompose')] && reply.fetch('caseID') == id
        raise 'Captured recomposition belongs to a different repair'
      end
      begin
        intended = GadgetComposition.evaluate(reply)
        patch = derive(row.fetch(:draft),intended)
        repaired = GadgetComposition.canonical(CompositionRepair.apply(row.fetch(:draft),patch))
        raise ArgumentError, 'Repaired draft missed the exact original intent' unless repaired == row.fetch(:target)
        artifact = GadgetComposition.materialize(repaired,File.join(scenes,"repaired-#{id}"),validator)
        gold = File.join(run,'scenes',"reference-#{id}.assembly.yaml")
        raise 'Verified repair changed unrelated fields' unless File.binread(artifact.fetch(:assembly)) == File.binread(gold)
        {id:id,accepted:true,patch:patch,artifact:artifact,raw:reply.fetch('text')}
      rescue ArgumentError, KeyError, JSON::ParserError => error
        {id:id,accepted:false,error:error.message,raw:reply.fetch('text')}
      end
    end
    report = {source:commit, input_run:run, accepted:results.count { |row| row.fetch(:accepted) },planned:results.size,
              no_change:results.count { |row| row[:patch] == {} }, verified_inputs:pins.size,
              new_inference:false, training_eligible:false}
    File.write(File.join(output,'turns.json'),JSON.pretty_generate(results))
    File.write(File.join(output,'completed.json'),JSON.pretty_generate(report))
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  unless input.keys.sort == %w[output run validator] && input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
    raise ArgumentError, 'Expected absolute output, run and validator paths'
  end
  GadgetRepairDiff.replay(input)
end
