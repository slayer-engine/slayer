require 'digest'
require 'json'
require 'open3'
require 'time'
require 'timeout'

module IntentCutoffStudy
  module_function

  LABELS = {'apply'=>9974,'hold'=>6084}.freeze
  CASES = File.join(__dir__,'cutoff-open.json').freeze
  CALIBRATION = 'qwen35-gadget-composition-intent-label.20261130-b'.freeze
  MARKER = "<|im_start|>user\n".freeze
  SUFFIX = "<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n".freeze
  LAYERS = [16,24,32].freeze

  def json(path)
    JSON.parse(File.read(path))
  end

  def digest(path)
    Digest::SHA256.file(path).hexdigest
  end

  def verify(pins)
    pins.each { |path, hash| raise "Intent cutoff pin changed: #{path}" unless digest(path) == hash }
  end

  def read_archive(root)
    folder = File.join(root,'runs',CALIBRATION)
    lock, request, proof, raw = %w[input-lock.json request.json independent-label-comparison.json raw.jsonl].map { |name| File.join(folder,name) }
    archived = json(request)
    results = File.readlines(raw).map { |line| JSON.parse(line) }
    unless json(proof).values_at('replies','label_correct','training_eligible') == [16,{'apply'=>8,'hold'=>8},false] &&
           archived.fetch('cases').map { |row| row.fetch('id') } == results.map { |row| row.fetch('caseID') } &&
           results.all? { |row| row.values_at('modelGeneratedTokens','completed','completionKind') ==
             [[LABELS.fetch(row.fetch('text'))],true,'model-eos'] }
      raise 'Expected frozen cached label calibration'
    end
    model, adapter = archived.values_at('model','adapter')
    pins = json(lock).fetch('files').select { |file,_| file.start_with?("#{model}/","#{adapter}/") }
    [lock,request,proof,raw,CASES,File.expand_path(__FILE__)].each { |file| pins[file] = digest(file) }
    calibration = results.map { |row| {'id'=>row.fetch('caseID'), 'label'=>row.fetch('text'), 'family'=>'calibration'} }
    [archived, calibration, results, pins]
  end

  def open_queries(archive, rows)
    system = archive.first.fetch('prompt').split(MARKER,2).first
    unless archive.all? { |entry| entry.fetch('prompt').start_with?(system+MARKER) && entry.fetch('prompt').end_with?(SUFFIX) } &&
           rows.group_by { |row| row.fetch('family') }.values.map { |group| group.group_by { |row| row.fetch('label') }.transform_values(&:size) }.uniq ==
             [{'apply'=>4,'hold'=>4}]
      raise 'Unexpected intent prompt family or prior wrapper'
    end
    rows.map do |row|
      text = row.fetch('request')
      raise 'Invalid user text in cutoff study' unless text.bytesize.between?(1,512) && !text.include?('<|')
      {'id'=>row.fetch('id'),'maxTokens'=>8,'prompt'=>system+MARKER+text+SUFFIX}
    end
  end

  def pin_binary(pins, runtime)
    build = File.join(runtime,'build-provenance.json')
    receipt = json(build)
    entry = receipt.fetch('programs').find { |row| row.fetch('program')=='gadget-intent-prefix' }
    binary = File.join(runtime,'gadget-intent-prefix')
    unless !receipt.fetch('source_dirty') && entry.fetch('binary') == binary
      raise 'Expected a source-pinned early intent executable'
    end
    pins[build] = digest(build)
    pins[binary] = entry.fetch('sha256')
    binary
  end

  def run_native(binary, request, output, root)
    stderr_path = File.join(output,'stderr.log')
    raw = File.join(output,'raw.jsonl')
    progress = File.join(root,'training.json')
    count = 0
    Open3.popen3({'SWIFT_BACKTRACE'=>'enable=no'},binary) do |writer,stdout,stderr,process|
      logging = Thread.new { File.write(stderr_path,stderr.read) }
      begin
        Timeout.timeout(600) do
          writer.write(JSON.generate(request))
          writer.close
          File.open(raw,'wb') do |file|
            stdout.each_line do |line|
              file.write(line)
              file.flush
              count += 1
              temporary = "#{progress}.#{Process.pid}"
              File.write(temporary,JSON.generate(name:'Slayer early intent comparison',phase:'evaluation',
                done:count,total:request.fetch('cases').size,updated_at:Time.now.utc.iso8601))
              File.rename(temporary,progress)
            end
          end
          logging.value
          status = process.value
          File.write(File.join(output,'terminal.json'),JSON.generate(exitstatus:status.exitstatus,termsig:status.termsig))
          raise "Early intent runner failed: #{stderr_path}" unless status.success?
        end
      rescue Timeout::Error
        Process.kill('KILL',process.pid) if process.alive?
        raise
      end
    end
    File.readlines(raw).map { |line| JSON.parse(line) }
  end

  def body(row)
    row.values_at('caseID','inputTokens','text','modelGeneratedTokens','completed','completionKind','routedToNoop')
  end

  def score(cases, raw, old)
    raise 'Unexpected native case list' unless cases.map { |row| row.fetch('id') } == raw.map { |row| row.fetch('caseID') }
    cases.zip(raw,old).map do |row,result,original|
      reads = result.fetch('observations').to_h { |entry| [entry.fetch('layers'),entry] }
      raise 'Unexpected executed layer counts' unless reads.keys.sort == LAYERS &&
        reads.values.all? { |obs| obs.fetch('token') == LABELS.fetch(obs.fetch('text')) }
      generated = result.fetch('generated')
      reference = generated.fetch('text')
      valid = generated.values_at('completed','completionKind','modelGeneratedTokens') ==
        [true,'model-eos',[LABELS[reference]]]
      {id:row.fetch('id'), family:row.fetch('family'), expected:row.fetch('label'),
       reads:reads, reference:valid ? reference : nil,
       reference_prefill_ms:generated.fetch('prefillMilliseconds'),reference_decode_ms:generated.fetch('decodeMilliseconds'),
       calibration_match:original && body(original)==body(generated)}
    end
  end

  def report(records)
    groups = records.group_by { |row| row.fetch(:family) }
    groups.transform_values do |rows|
      {cases:rows.size,reference_correct:rows.count { |row| row.fetch(:reference)==row.fetch(:expected) },
       two_label:LAYERS.to_h do |depth|
         [depth,{
           correct:rows.count { |row| row.fetch(:reads).fetch(depth).fetch('text')==row.fetch(:expected) },
           agrees_with_reference:rows.count { |row| row.fetch(:reads).fetch(depth).fetch('text')==row.fetch(:reference) },
           milliseconds:rows.sum { |row| row.fetch(:reads).fetch(depth).fetch('milliseconds') }
         }]
       end}
    end
  end

  def run(root, output, runtime)
    archive, calibration, old, pins = read_archive(root)
    binary = pin_binary(pins,runtime)
    cases = json(CASES)
    request = archive.reject { |key,_| key=='variants' }
    request['cases'] += open_queries(archive.fetch('cases'),cases)
    source,status = Open3.capture2('git','rev-parse','HEAD')
    dirty,check = Open3.capture2('git','status','--porcelain')
    raise 'Expected clean intent study source' unless status.success? && check.success? && dirty.empty?
    verify(pins)
    Dir.mkdir(output)
    File.write(File.join(output,'input-lock.json'),JSON.pretty_generate(files:pins,source:source.strip,
      calibration:16,open:16,primary_layers:24,required:16,training_eligible:false))
    File.write(File.join(output,'request.json'),JSON.pretty_generate(request))
    raw = run_native(binary,request,output,root)
    records = score(calibration+cases,raw,old)
    summary = report(records)
    verify(pins)
    earned = records.first(16).all? { |row| row.fetch(:calibration_match) } &&
      records.last(16).all? { |row| row.fetch(:reads).fetch(24).fetch('text')==row.fetch(:expected) }
    result = {time:Time.now.utc.iso8601,source:source.strip,calibration_matches:records.count { |row| row[:calibration_match] },
      verified_inputs:pins.size,groups:summary,earned_fresh_gate:earned,training_eligible:false,promoted:false,records:records}
    File.write(File.join(output,'completed.json'),JSON.pretty_generate(result))
    puts JSON.generate(result.reject { |key,_| key==:records })
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  unless input.keys.sort == %w[data_root output runtime] &&
         input.values.all? { |file| file.is_a?(String) && file.start_with?('/') }
    raise ArgumentError, 'Expected absolute intent study paths'
  end
  IntentCutoffStudy.run(*input.values_at('data_root','output','runtime'))
end
