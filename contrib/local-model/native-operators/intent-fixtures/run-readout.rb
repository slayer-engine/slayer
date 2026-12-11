require 'csv'
require 'digest'
require 'json'
require 'open3'
require 'time'
require 'timeout'

module GadgetIntentReadout
  module_function

  TRAIN = File.join(__dir__,'readout-train.tsv').freeze
  CUTOFF = 'qwen35-gadget-intent-prefix.20261130-a'.freeze
  USER = "<|im_start|>user\n".freeze
  END_USER = "<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n".freeze
  TOKEN = {'apply'=>9974,'hold'=>6084}.freeze
  TOOLS = %w[gadget-intent-features fit-gadget-intent-readout].freeze

  def json(file)
    JSON.parse(File.read(file))
  end

  def sha(file)
    Digest::SHA256.file(file).hexdigest
  end

  def freeze(file,document)
    File.open(file,File::WRONLY|File::CREAT|File::EXCL) { |io| io.write(JSON.pretty_generate(document)) }
  end

  def verify(pins)
    pins.each { |file, hash| raise "Changed intent readout input: #{file}" unless sha(file)==hash }
  end

  def tool(root,name,pins)
    dir = File.join(root,'toolchains/mlx-swift-20261130',"#{name}-v1")
    proof = File.join(dir,'build-provenance.json')
    record = json(proof)
    build = record.fetch('programs').find { |item| item.fetch('program')==name }
    binary = File.join(dir,name)
    raise 'Missing verified readout build' unless !record.fetch('source_dirty') && build.fetch('binary')==binary
    pins[proof] = sha(proof)
    pins[binary] = build.fetch('sha256')
    binary
  end

  def baseline(root)
    folder = File.join(root,'runs',CUTOFF)
    receipt, request, lock, raw = %w[completed.json request.json input-lock.json raw.jsonl].map { |file| File.join(folder,file) }
    proof, specification = [receipt,request].map { |file| json(file) }
    cases = proof.fetch('records')
    unless proof.fetch('calibration_matches')==16 && cases.size==32 &&
           cases.map { |row| row.fetch('id') } == specification.fetch('cases').map { |row| row.fetch('id') }
      raise 'Expected previous observed layer cutoff and open reference records'
    end
    model,adapter = specification.values_at('model','adapter')
    pins = json(lock).fetch('files').select { |file,_| file.start_with?("#{model}/","#{adapter}/") }
    [receipt,request,lock,raw,TRAIN,File.expand_path(__FILE__)].each { |file| pins[file] = sha(file) }
    [pins,specification,cases]
  end

  def sources(root)
    pins,archive,baseline = baseline(root)
    variants = TOOLS.to_h { |name| [name,tool(root,name,pins)] }
    archive_rows = archive.fetch('cases')
    wrapper = archive_rows.first.fetch('prompt').split(USER,2).first
    training = CSV.read(TRAIN,headers:true,col_sep:"\t",quote_char:nil).map(&:to_h)
    groups = training.group_by { |row| row.fetch('family') }
    unless groups.size==8 && groups.values.all? { |rows| rows.size==8 &&
           rows.group_by { |row| row.fetch('label') }.transform_values(&:size)=={'apply'=>4,'hold'=>4} } &&
           archive_rows.map { |row| row.fetch('prompt') }.all? { |prompt| prompt.start_with?(wrapper+USER) && prompt.end_with?(END_USER) }
      raise 'Unexpected training language families or archived wrapper'
    end
    queries = training.map do |row|
      text = row.fetch('request')
      raise 'Invalid training request' if text.include?('<|') || text.bytesize>640
      {'id'=>row.fetch('id'),'prompt'=>wrapper+USER+text+END_USER}
    end
    queries += archive_rows.map { |row| row.slice('id','prompt') }
    unless queries.map { |row| row.fetch('id') }.uniq.size==96 && queries.map { |row| row.fetch('prompt') }.uniq.size==96 &&
           (baseline.map { |row| row.fetch('family') } & groups.keys).empty?
      raise 'Readout training overlaps an evaluation family or request'
    end
    gold = training.map { |row| row.slice('id','family','label') } + baseline.map do |row|
      {'id'=>row.fetch('id'),'family'=>"open/#{row.fetch('family')}",'label'=>row.fetch('expected')}
    end
    verify(pins)
    [pins,variants,archive.reject { |key,_| key=='cases' }.merge('cases'=>queries),gold,baseline]
  end

  def execute_features(binary,request,output,root)
    raw = File.join(output,'features.jsonl')
    log = File.join(output,'features.stderr.log')
    progress = File.join(root,'training.json')
    done = 0
    Open3.popen3({'SWIFT_BACKTRACE'=>'enable=no'},binary) do |writer,stdout,stderr,process|
      errors = Thread.new { File.write(log,stderr.read) }
      begin
        Timeout.timeout(480) do
          writer.write(JSON.generate(request))
          writer.close
          File.open(raw,'wb') do |file|
            stdout.each_line do |line|
              file.write(line)
              file.flush
              done += 1
              tmp = "#{progress}.#{Process.pid}"
              File.write(tmp,JSON.generate(name:'Slayer gadget intent feature extraction',phase:'eval',
                done:done,total:request.fetch('cases').size,updated_at:Time.now.to_i))
              File.rename(tmp,progress)
            end
          end
          errors.value
          status = process.value
          freeze(File.join(output,'feature-terminal.json'),{exitstatus:status.exitstatus,termsig:status.termsig})
          raise "Failed frozen-feature export: #{log}" unless status.success?
        end
      rescue Timeout::Error
        Process.kill('KILL',process.pid) if process.alive?
        raise
      end
    end
    [raw,request.fetch('output')]
  end

  def checks(raw,gold,baseline)
    rows = File.readlines(raw).map { |line| JSON.parse(line) }
    unless rows.map { |row| row.fetch('caseID') } == gold.map { |row| row.fetch('id') } &&
           rows.all? { |row| row.fetch('layerInvocations')==16 && row.fetch('featureSHA256').match?(/\A[0-9a-f]{64}\z/) }
      raise 'Unexpected feature ordering, validity or executed layer depth'
    end
    rows.drop(64).zip(baseline).each do |record,reference|
      prior = reference.fetch('reads').fetch('16')
      unless record.fetch('directToken')==prior.fetch('token') && (record.fetch('directMargin')-prior.fetch('margin')).abs < 1e-7
        raise "Layer 16 feature calibration differs: #{record.fetch('caseID')}"
      end
    end
    rows
  end

  def extract(root,output)
    pins,tools,request,gold,baseline = sources(root)
    Dir.mkdir(output)
    request['output'] = File.join(output,'features.safetensors')
    freeze(File.join(output,'input-lock.json'),{files:pins,training_rows:64,calibration_rows:16,open_rows:16})
    freeze(File.join(output,'feature-request.json'),request)
    label_file = File.join(output,'labels.json')
    freeze(label_file,gold)
    raw,features = execute_features(tools.fetch('gadget-intent-features'),request,output,root)
    rows = checks(raw,gold,baseline)
    verify(pins)
    paths = [raw,features,label_file,File.join(output,'feature-request.json'),File.join(output,'feature-terminal.json')]
    receipt = {exported:rows.size,calibrated_replays:32,files:paths.to_h { |file| [file,sha(file)] }}
    freeze(File.join(output,'feature-export.json'),receipt)
    puts JSON.generate(receipt.reject { |key,_| key==:files })
  end

  def score_rows(fit,baseline)
    entries = fit.fetch('evaluation')
    if entries.map { |row| row.fetch('id') } != baseline.map { |row| row.fetch('id') }
      raise 'Evaluation readout row order changed'
    end
    baseline.zip(entries).map do |row,score|
      ratings = {
        reference:row.fetch('reference'), direct:row.fetch('reads').fetch('16').fetch('text'),
        learned:score.fetch('score')>0 ? 'apply' : 'hold',
        label_control:score.fetch('shuffledScore')>0 ? 'apply' : 'hold'
      }
      {id:row.fetch('id'), family:row.fetch('family'), expected:row.fetch('expected'), scores:score, ratings:ratings}
    end
  end

  def groups(rows)
    rows.group_by { |row| row.fetch(:family) }.transform_values do |group|
      %i[reference direct learned label_control].to_h do |mode|
        false_apply = group.count { |row| row.fetch(:ratings).fetch(mode)=='apply' && row.fetch(:expected)=='hold' }
        false_hold = group.count { |row| row.fetch(:ratings).fetch(mode)=='hold' && row.fetch(:expected)=='apply' }
        correct = group.count { |row| row.fetch(:ratings).fetch(mode)==row.fetch(:expected) }
        [mode,{correct:correct,false_apply:false_apply,false_hold:false_hold}]
      end
    end
  end

  def fit(root,output)
    pins,tools,request,gold,baseline = sources(root)
    lock, export = %w[input-lock.json feature-export.json].map { |file| json(File.join(output,file)) }
    unless lock.fetch('files')==pins && export.values_at('exported','calibrated_replays')==[96,32] &&
           json(File.join(output,'feature-request.json'))==request.merge('output'=>File.join(output,'features.safetensors')) &&
           json(File.join(output,'labels.json'))==gold
      raise 'Intent readout feature provenance differs'
    end
    verify(export.fetch('files'))
    checks(File.join(output,'features.jsonl'),gold,baseline)
    head = File.join(output,'head.safetensors')
    input = {features:File.join(output,'features.safetensors'),labels:File.join(output,'labels.json'),output:head}
    freeze(File.join(output,'fit-request.json'),input)
    data,stderr,status = Open3.capture3({'SWIFT_BACKTRACE'=>'enable=no'},tools.fetch('fit-gadget-intent-readout'),stdin_data:JSON.generate(input))
    File.write(File.join(output,'fit.stderr.log'),stderr)
    raise 'The grouped readout fit failed' unless status.success?
    proof = JSON.parse(data)
    unless proof.values_at('trainingRows','evaluationRows','headSHA256')==[64,32,sha(head)]
      raise 'The fitted head or train/eval split changed'
    end
    freeze(File.join(output,'fit.json'),proof)
    rows = score_rows(proof,baseline)
    verified = groups(rows)
    earned = rows.all? { |row| row.fetch(:ratings).fetch(:learned)==row.fetch(:expected) }
    verify(pins)
    verify(export.fetch('files'))
    result = {time:Time.now.utc.iso8601,feature_layer:16,grouped_fit:proof.fetch('crossValidation'),
      selected_lambda:proof.fetch('selectedRegularization'),head:head,head_sha256:sha(head),groups:verified,
      earned_fresh_gate:earned,evaluation_used_for_fit:false,promoted:false,records:rows}
    freeze(File.join(output,'completed.json'),result)
    puts JSON.generate(result.reject { |key,_| key==:records })
  end
end

if $PROGRAM_NAME==__FILE__
  input = JSON.parse(STDIN.read(8193))
  unless [%w[data_root output],%w[data_root fit]].include?(input.keys.sort) &&
         input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
    raise ArgumentError, 'Expected absolute intent readout paths'
  end
  if input.key?('fit')
    GadgetIntentReadout.fit(*input.values_at('data_root','fit'))
  else
    GadgetIntentReadout.extract(*input.values_at('data_root','output'))
  end
end
