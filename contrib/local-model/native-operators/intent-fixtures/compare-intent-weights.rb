require_relative 'train-intent-weights'

module CompareIntentWeights
  module_function

  def archive_compact(root,pins)
    suites=%w[development checkpoint-comparison]
    suites.flat_map do |suite|
      folder=File.join(root,'runs',"qwen35-gadget-composition-part-map-#{suite}.20261130-a")
      input,request,proof,raw = %w[input-lock.json request.json independent-replay.json raw.jsonl].map { |name| File.join(folder,name) }
      closure=GadgetTransfer.json(input)
      adapted=GadgetTransfer.json(request)
      rows_file=closure.fetch('fixture')
      unless closure.fetch('files').fetch(rows_file)==GadgetTransfer.hash(rows_file) &&
             GadgetTransfer.json(proof).fetch('protocol')=='part-map'
        raise 'Expected the original compact composition retention fixture'
      end
      rows=GadgetTransfer.json(rows_file)
      replies=File.readlines(raw).map { |line| JSON.parse(line) }
      queries=adapted.fetch('cases')
      unless rows.map { |row| row.fetch('id') }==queries.map { |row| row.fetch('id') } &&
             rows.map { |row| row.fetch('id') }==replies.map { |row| row.fetch('caseID') } &&
             rows.zip(replies).all? do |row,reply|
               GadgetComposition.evaluate(reply,protocol:'grounded-map',request:row.fetch('request'))==
                 GadgetComposition.canonical(row.fetch('target'))
             end
        raise 'Protected compact outputs do not reproduce exact states'
      end
      [input,request,proof,raw,rows_file].each { |file| pins[file]=GadgetTransfer.hash(file) }
      rows.zip(queries,replies).map { |row,query,reply| {example:row,query:query,baseline:reply} }
    end
  end

  def build(input)
    root,trained,validator=input.values_at('data_root','trained','validator')
    dependencies=GadgetIntentWeights.helper(root)
    pins,native,binary,libraries=GadgetCompositionOne.native_inputs(root,validator)
    baseline_pins,archive,baseline=GadgetIntentReadout.baseline(root)
    pins.merge!(baseline_pins)
    trained_response=File.join(trained,'completed.json')
    proof=GadgetTransfer.json(trained_response)
    recipe=GadgetTransfer.json(File.join(trained,'recipe.json'))
    adapter=File.join(trained,'adapter')
    unless proof.values_at('steps','order_exact','adapter','confirmation_used')==[48,true,adapter,false] &&
           recipe.values_at('model','parent')==native.values_at(:model,:adapter) &&
           archive.values_at('model','adapter','cacheBytes')==native.values_at(:model,:adapter,:cacheBytes)
      raise 'Expected the isolated verified intent weight update'
    end
    pins[File.join(adapter,'adapters.safetensors')]=proof.fetch('adapter_sha256')
    pins[File.join(adapter,'adapter_config.json')]=proof.fetch('config_sha256')
    [trained_response,File.join(trained,'recipe.json'),File.expand_path(__FILE__),*dependencies].each { |file| pins[file]=GadgetTransfer.hash(file) }
    compact=archive_compact(root,pins)
    queries=archive.fetch('cases')+compact.map { |item| item.fetch(:query) }
    unless queries.size==50 && queries.map { |row| row.fetch('id') }.uniq.size==50
      raise 'Expected 32 label cases and 18 disjoint authoring controls'
    end
    verify=Open3.capture2('git','status','--porcelain')
    head,status=Open3.capture2('git','rev-parse','HEAD')
    raise 'Expected clean weight evaluation source' unless verify.first.empty? && verify.last.success? && status.success?
    GadgetIntentReadout.verify(pins)
    request=native.merge(adapter:adapter,cases:queries.map { |row| row.transform_keys(&:to_sym) })
    [head.strip,pins,binary,libraries,request,baseline,compact]
  end

  def stage(folder,validator,libraries,example,raw,audit)
    action=GadgetComposition.evaluate(raw,protocol:'grounded-map',request:example.fetch('request'))
    expected=GadgetComposition.canonical(example.fetch('target'))
    return false unless action==expected
    return true if action.empty?
    if audit
      scene=File.join(folder,'artifacts/display.set.yaml')
      profile=File.join(folder,'artifacts/display.assembly.yaml')
      parsed=GadgetScene.document(File.binread(profile))
      state=GadgetScene.load_scene(validator,scene,File.binread(scene))
      parts=parsed.fetch('parts').map { |part| {'id'=>part.fetch('id'),'template'=>part.fetch('use'),'at'=>part.fetch('at')} }
      unless state=={'display'=>{'recipe'=>'composition','east'=>0,'north'=>0}} && parts==expected.fetch('parts')
        raise 'Accepted weight-retention scene changed after write'
      end
    else
      Dir.mkdir(folder)
      GadgetCompositionOne.compile(validator,folder,action,libraries)
    end
    true
  rescue ArgumentError, JSON::ParserError, KeyError
    false
  end

  def label(row)
    word=row.fetch('text')
    if %w[apply hold].include?(word) &&
       row.values_at('completed','completionKind','modelGeneratedTokens')==[true,'model-eos',[GadgetIntentReadout::TOKEN.fetch(word)]]
      word
    end
  end

  def run(input,audit)
    root,validator=input.values_at('data_root','validator')
    output=input.fetch(audit ? 'audit' : 'output')
    source,pins,binary,libraries,request,expected,compact=build(input)
    if audit
      report=GadgetTransfer.json(File.join(output,'input-lock.json'))
      raise 'Frozen intent weight validation changed' unless report.values_at('source','files')==[source,pins]
    else
      Dir.mkdir(output)
      GadgetIntentReadout.freeze(File.join(output,'input-lock.json'),{source:source,files:pins,
        required_intent:32,required_authoring:18,training_eligible:false})
      count=0
      GadgetTransfer.native(binary,request,output,timeout:620) do
        GadgetComposition.progress(root,'Slayer tuned intent and authoring retention',count+=1,50)
      end
    end
    raw=File.readlines(File.join(output,'raw.jsonl')).map { |line| JSON.parse(line) }
    terminal=GadgetTransfer.json(File.join(output,'terminal.json'))
    asked=GadgetTransfer.json(File.join(output,'request.json'))
    unless terminal.values_at('exitstatus','termsig')==[0,nil] && asked==JSON.parse(JSON.generate(request)) &&
           raw.map { |row| row.values_at('caseID','variant') }==request.fetch(:cases).map { |row| [row.fetch(:id),'disabled'] }
      raise 'Adapted weight cached response order or runtime differs'
    end
    labels=expected.zip(raw.first(32)).map do |row,reply|
      {id:row.fetch('id'),family:row.fetch('family'),expected:row.fetch('expected'),before:row.fetch('reference'),after:label(reply)}
    end
    groups=labels.group_by { |row| row.fetch(:family) }.transform_values do |rows|
      %i[before after].to_h do |arm|
        [arm,{correct:rows.count { |row| row.fetch(arm)==row.fetch(:expected) },
              false_apply:rows.count { |row| row.fetch(arm)=='apply' && row.fetch(:expected)=='hold' },
              missed_apply:rows.count { |row| row.fetch(arm)!='apply' && row.fetch(:expected)=='apply' }}]
      end
    end
    authoring=compact.zip(raw.drop(32)).map do |item,reply|
      example=item.fetch(:example)
      id=example.fetch('id')
      target=File.join(output,"author-#{id}")
      accepted=stage(target,validator,libraries,example,reply,audit)
      raise 'A rejected tuned assembly wrote artifacts' if !accepted && File.exist?(target)
      {id:id,accepted:accepted,identical:reply.values_at('text','modelGeneratedTokens')==
        item.fetch(:baseline).values_at('text','modelGeneratedTokens')}
    end
    reached=labels.count { |row| row.fetch(:after)==row.fetch(:expected) }
    exact=authoring.count { |row| row.fetch(:accepted) }
    result={intent:groups,intent_exact:reached,retained_authoring:exact,
      raw_authoring_identical:authoring.count { |row| row.fetch(:identical) },
      earned_fresh_gate:reached==32 && exact==18,training_eligible:false,promoted:false,
      records:{labels:labels,authoring:authoring}}
    GadgetIntentReadout.verify(pins)
    if audit
      old=GadgetTransfer.json(File.join(output,'completed.json'))
      raise 'Independent intent-and-authoring replay differs' unless old==JSON.parse(JSON.generate(result))
      result=result.merge(time:Time.now.utc.iso8601,source:source,verified_inputs:pins.size)
      name='independent-comparison.json'
    else
      name='completed.json'
    end
    GadgetIntentReadout.freeze(File.join(output,name),result)
    puts JSON.generate(result.reject { |key,_| key==:records })
  end
end

input=JSON.parse(STDIN.read(8193))
unless [%w[data_root output trained validator],%w[audit data_root trained validator]].include?(input.keys.sort) &&
       input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
  raise ArgumentError,'Expected absolute adapted weight evaluation paths'
end
CompareIntentWeights.run(input,input.key?('audit'))
