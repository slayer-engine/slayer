require_relative 'run-readout'
require 'fileutils'

module GadgetIntentWeights
  module_function

  STEPS = 48
  CHUNK = '32'.freeze
  RATE = '0.000002'.freeze
  VALIDATION_ROWS = 16
  ALGORITHM = 'answer-masked local LoRA, eight decoder layers, ordered single-row updates'.freeze

  def helper(root)
    recurrence = File.join(root,'source/slayer-native-recurrence-ordered/contrib/local-model/native-operators/recurrence-trainer/compare-step.rb')
    support = File.join(root,'source/slayer-gadget-layout-training/contrib/local-model/gadget-transfer/train-layout.rb')
    require recurrence
    require support
    [recurrence,support]
  end

  def plans(root)
    pins,_,request,labels,_ = GadgetIntentReadout.sources(root)
    model,adapter, = request.values_at('model','adapter','cacheBytes')
    families=labels.first(64).group_by { |row| row.fetch('family') }
    raise 'Expected eight independent intent learning groups' unless families.size==8 && families.values.all? { |rows| rows.size==8 }
    ordered=families.keys.sort_by { |family| Digest::SHA256.hexdigest("gadget-intent-split-v1/#{family}") }
    hold=ordered.first(2)
    training=ordered.drop(2)
    queries=request.fetch('cases').first(64).to_h { |row| [row.fetch('id'),row.fetch('prompt')] }
    protected,claim_count=GadgetLayoutTraining.exclusions(root)
    ledger=Dir[File.join(root,'gates/.serial-confirmation-quarantine/*.json')].sort
    raise 'Intent training exclusion registry changed mid-preflight' unless ledger.size==claim_count
    ledger.each do |file|
      claim=GadgetIntentReadout.json(file)
      pins[file]=GadgetIntentReadout.sha(file)
      pins[claim.fetch('consumed_manifest')]=claim.fetch('manifest_sha256')
    end
    dataset={'train'=>training,'valid'=>hold}.transform_values do |names|
      names.map { |family| families.fetch(family) }.transpose.flatten(1).map do |row|
        prompt=queries.fetch(row.fetch('id'))
        text=prompt.split(GadgetIntentReadout::USER,2).last.delete_suffix(GadgetIntentReadout::END_USER)
        digest=GadgetLayoutTraining.request_hash(text)
        if protected[digest] || !%w[apply hold].include?(row.fetch('label'))
          raise 'Incorrect or previously protected intent learning row'
        end
        row.merge('request_sha256'=>digest,'text'=>prompt+row.fetch('label')+"<|im_end|>\n")
      end
    end
    sizes=dataset.transform_values(&:size)
    hashes=dataset.values.flatten.map { |row| row.fetch('request_sha256') }
    unless sizes=={'train'=>STEPS,'valid'=>VALIDATION_ROWS} && hashes.uniq.size==64
      raise 'Intent weights data overlaps or has the wrong group sizes'
    end
    [pins,model,adapter,dataset,claim_count,{'train'=>training,'valid'=>hold}]
  end

  def setup(root, output)
    support=helper(root)
    pins,model,adapter,dataset,claims,groups=plans(root)
    ordered=File.join(root,'toolchains/mlx-swift-20261130-recurrence-ordered-v2/build-provenance.json')
    known=File.join(root,'runs/qwen35-recurrence-ordered-steps.20261130-a/completed.json')
    build=GadgetIntentReadout.json(ordered)
    behavior=GadgetIntentReadout.json(known)
    binary=build.fetch('binary')
    unless build.values_at('ordered_training_schedule','isolated')==['ordered-v1',true] &&
           behavior.fetch('optimizer_steps')==28 && behavior.fetch('samples').last.fetch('mode')=='checkpoint'
      raise 'Expected the measured local recurrence trainer with an ordered schedule'
    end
    wrapper=File.join(root,'source/slayer-local-runtime/contrib/local-model/sequential-edits/training-progress.rb')
    pins.merge!(build.fetch('files'))
    pins[binary]=build.fetch('sha256')
    [ordered,known,wrapper,File.expand_path(__FILE__),*support].each { |file| pins[file]=GadgetIntentReadout.sha(file) }
    GadgetIntentReadout.verify(pins)
    source,status=Open3.capture2('git','rev-parse','HEAD')
    dirty,check=Open3.capture2('git','status','--porcelain')
    raise 'Expected a clean weight refinement source' unless status.success? && check.success? && dirty.empty?
    Dir.mkdir(output)
    folder=File.join(output,'data')
    Dir.mkdir(folder)
    dataset.each do |name,rows|
      file=File.join(folder,"#{name}.jsonl")
      File.open(file,'wb') { |io| rows.each { |row| io.puts(JSON.generate(text:row.fetch('text'))) } }
      pins[file]=GadgetIntentReadout.sha(file)
    end
    labels=File.join(output,'supervision.json')
    GadgetIntentReadout.freeze(labels,dataset.transform_values { |rows| rows.map { |row| row.reject { |key,_| key=='text' } } })
    pins[labels]=GadgetIntentReadout.sha(labels)
    recipe={source:source.strip,pins:pins,model:model,parent:adapter,trainer:binary,wrapper:wrapper,
      training_rows:STEPS,validation_rows:VALIDATION_ROWS,grouped_partitions:groups,steps:STEPS,learning_rate:RATE,
      optimizer:ALGORITHM,verified_exclusions:claims,chunk_tokens:Integer(CHUNK),confirmation_used:false}
    GadgetIntentReadout.freeze(File.join(output,'recipe.json'),recipe)
    puts JSON.generate(recipe.reject { |key,_| key==:pins })
  end

  def train(root,output)
    helper(root)
    recipe=GadgetIntentReadout.json(File.join(output,'recipe.json'))
    _,_,_,eligible,_,groups=plans(root)
    pins=recipe.fetch('pins')
    GadgetIntentReadout.verify(pins)
    unless recipe.values_at('training_rows','validation_rows','steps','learning_rate','chunk_tokens','confirmation_used')==
      [48,16,48,RATE,32,false]
      raise 'The frozen intent weight recipe differs'
    end
    unless groups==recipe.fetch('grouped_partitions') && eligible.all? do |name,rows|
      path=File.join(output,'data',"#{name}.jsonl")
      expected=rows.map { |row| JSON.generate(text:row.fetch('text')) }
      File.readlines(path,chomp:true)==expected
    end
      raise 'The live exclusion registry changes the frozen eligible corpus'
    end
    parent,model,binary,wrapper=recipe.values_at('parent','model','trainer','wrapper')
    folder=File.join(output,'adapter')
    Dir.mkdir(folder)
    %w[adapter_config.json adapters.safetensors].each { |name| FileUtils.cp(File.join(parent,name),folder) }
    weight=File.join(folder,'adapters.safetensors')
    arguments=['ruby',wrapper,binary,'lora','train','--model',model,'--data',File.join(output,'data'),
       '--adapter',weight,'--resume','--batch-size','1','--lora-layers','8','--iterations',STEPS.to_s,
       '--learning-rate',RATE,'--cache-size','1024','--steps-per-report','4','--steps-per-eval',STEPS.to_s,
       '--validation-batches',VALIDATION_ROWS.to_s,'--save-every',STEPS.to_s]
    environment={'SLAYER_TRAINING_NAME'=>'Slayer 4B intent LoRA','SLAYER_TRAINING_STEPS'=>STEPS.to_s,
      'SLAYER_TRAINING_PROGRESS'=>File.join(root,'training.json'),'SLAYER_TRAIN_SCHEDULE'=>'ordered-v1',
      'SLAYER_RECURRENCE_CHUNK'=>CHUNK,'SLAYER_RECORD_TRAIN_MEMORY'=>'1','SWIFT_BACKTRACE'=>'enable=no'}
    GadgetIntentReadout.freeze(File.join(output,'command.json'),{argv:arguments,environment:environment})
    started=Process.clock_gettime(Process::CLOCK_MONOTONIC)
    log=File.join(output,'train.log')
    system(environment,*arguments,out:log,err:[:child,:out])
    status=$?
    elapsed=Process.clock_gettime(Process::CLOCK_MONOTONIC)-started
    GadgetIntentReadout.freeze(File.join(output,'terminal.json'),{exitstatus:status.exitstatus,termsig:status.termsig})
    raise 'Actual intent weight run failed' unless status.success?
    trace=File.read(log)
    visited=trace.scan(/SLAYER_TRAIN_ROW (\d+)/).flatten.map { |value| Integer(value) }
    peaks=trace.scan(/SLAYER_TRAIN_MEMORY .*peak=(\d+)/).flatten.map { |value| Integer(value) }
    unless visited==(0...STEPS).to_a && trace.include?("Iteration #{STEPS}: saved weights") && !peaks.empty?
      raise 'Intent LoRA did not visit every ordered training example'
    end
    before=RecurrenceStep.tensors(File.join(parent,'adapters.safetensors'))
    after=RecurrenceStep.tensors(weight)
    unless before.keys.sort==after.keys.sort && before.all? { |key,value| after.fetch(key).first==value.first }
      raise 'The new intent adapter changed its frozen target layout'
    end
    changed=before.count { |key,value| after.fetch(key)!=value }
    raise 'The intent adapter kept all input tensors' if changed.zero?
    GadgetIntentReadout.verify(pins)
    report={time:Time.now.utc.iso8601,steps:STEPS,order_exact:true,changed_float32_tensors:changed,adapter:folder,
      adapter_sha256:GadgetIntentReadout.sha(weight),config_sha256:GadgetIntentReadout.sha(File.join(folder,'adapter_config.json')),
      peak_mlx_bytes:peaks.max,elapsed_seconds:elapsed,confirmation_used:false,promoted:false}
    GadgetIntentReadout.freeze(File.join(output,'completed.json'),report)
    puts JSON.generate(report)
  end
end

if $PROGRAM_NAME==__FILE__
  input=JSON.parse(STDIN.read(8193))
  unless [%w[data_root output],%w[data_root train]].include?(input.keys.sort) &&
         input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
    raise ArgumentError,'Expected absolute intent adaptation paths'
  end
  if input.key?('train')
    GadgetIntentWeights.train(*input.values_at('data_root','train'))
  else
    GadgetIntentWeights.setup(*input.values_at('data_root','output'))
  end
end
