require 'tmpdir'
require_relative 'compose'
require_relative 'rotary-gate'

module GadgetCompositionOne
  module_function

  PROTOCOLS = %w[worked-example grounded-map].freeze
  ANCHOR = 'qwen35-gadget-composition-efficiency-confirmation.20261130-a'.freeze
  PROFILE = File.join(__dir__, 'composition-profile.json').freeze
  ARCHIVED_PATHS = %w[data_root output validator].freeze
  LOCAL_PATHS = %w[adapter backend model output validator].freeze

  def inputs(input)
    protocol = input.fetch('protocol','grounded-map')
    text = input.fetch('request')
    paths = input.reject { |key,_| %w[protocol request].include?(key) }
    unless [ARCHIVED_PATHS, LOCAL_PATHS].include?(paths.keys.sort) &&
           paths.values.all? { |file| file.is_a?(String) && file.start_with?('/') } &&
           PROTOCOLS.include?(protocol) && text.is_a?(String) && text.bytesize.between?(3,640) &&
           text == text.strip && !text.include?('<|') && !text.match?(/[[:cntrl:]&&[^\t\n]]/)
      raise ArgumentError, 'Expected a bounded plain request, supported protocol and absolute paths'
    end
    [paths, protocol, text]
  end

  def local_inputs(paths)
    model, adapter, binary, validator = paths.values_at('model', 'adapter', 'backend', 'validator')
    unless File.file?(binary) && File.executable?(binary) &&
           File.file?(validator) && File.executable?(validator) &&
           !File.identical?(binary, validator)
      raise 'Expected executable inference and Slayer reader files'
    end
    profile = GadgetTransfer.json(PROFILE)
    raise 'Unknown composition profile' unless profile.fetch('schema') == 1

    pins = {binary => profile.fetch('runtime_sha256'),
            validator => GadgetTransfer.hash(validator),
            PROFILE => GadgetTransfer.hash(PROFILE)}
    {'model' => model, 'adapter' => adapter}.each do |key, directory|
      files = profile.fetch(key)
      expected_weights = files.keys.grep(/\.safetensors\z/).sort
      actual_weights = Dir.glob('**/*.safetensors', base: directory).sort
      raise "Unexpected files in #{key} weights" unless actual_weights == expected_weights

      files.each { |file, hash| pins[File.join(directory, file)] = hash }
    end
    library_root = File.join(GadgetTransfer::REPOSITORY, 'manufacture/propulsion/libraries')
    libraries = profile.fetch('libraries').map do |file, hash|
      path = File.join(library_root, file)
      pins[path] = hash
      path
    end
    config = {model: model, adapter: adapter, cacheBytes: 536870912,
              variants: [{name: 'disabled'}]}
    [pins, config, binary, libraries]
  end

  def native_inputs(root, validator)
    anchor = File.join(root,'runs',ANCHOR)
    proof_path = File.join(anchor,'independent-comparison.json')
    arm = File.join(anchor,'candidate')
    lock_file, request, audit_file = %w[input-lock.json request.json independent-replay.json].map { |file| File.join(arm,file) }
    proof, lock, native_request, audit = [proof_path,lock_file,request,audit_file].map { |file| GadgetTransfer.json(file) }
    unless proof.values_at('accepted','passed') == [[10,10],true] &&
           audit.values_at('replies','accepted','protocol') == [10,10,'grounded-map'] &&
           lock.fetch('files').key?(validator)
      raise 'The qualified local runtime receipt is missing'
    end
    model = native_request.fetch('model')
    adapter = native_request.fetch('adapter')
    binary = lock.fetch('files').keys.find { |file| File.basename(file) == 'noop-generate' }
    raise 'The local native model entry point is missing' unless binary
    pins = lock.fetch('files').select do |file,_|
      file == binary || file == validator || file.start_with?("#{model}/","#{adapter}/")
    end
    libraries = GadgetComposition::TEMPLATES.values.map(&:first).uniq.map do |file|
      File.join(GadgetTransfer::REPOSITORY,'manufacture/propulsion/libraries',file)
    end
    (libraries+[proof_path,lock_file,request,audit_file]).each { |file| pins[file] = GadgetTransfer.hash(file) }
    config = native_request.reject { |key,_| key == 'cases' }.transform_keys(&:to_sym)
    [pins,config,binary,libraries]
  end

  def compile(validator, output, action, libraries)
    folder = Dir.mktmpdir('.candidate-',output)
    begin
      assets = File.join(folder,'libraries')
      Dir.mkdir(assets)
      libraries.each do |file|
        copy = File.join(assets,File.basename(file))
        FileUtils.cp(file,copy)
        raise 'Compiled library differs from its pinned source' unless GadgetTransfer.hash(copy) == GadgetTransfer.hash(file)
      end
      checked = GadgetComposition.materialize(action,File.join(folder,'display'),validator)
      ready = File.join(output,'artifacts')
      File.rename(folder,ready)
      checked.merge(scene:File.join(ready,File.basename(checked.fetch(:scene))),
                    assembly:File.join(ready,File.basename(checked.fetch(:assembly))))
    ensure
      FileUtils.remove_entry(folder) if File.exist?(folder)
    end
  end

  def run(input)
    paths, protocol, text = inputs(input)
    root, output, validator = paths.values_at('data_root', 'output', 'validator')
    source = RotaryGate.checked_commit
    pins, config, binary, libraries = root ? native_inputs(root, validator) : local_inputs(paths)
    pins.each { |file, hash| raise "Qualified runtime input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    Dir.mkdir(output)
    File.write(File.join(output,'input-lock.json'),JSON.pretty_generate(source:source,files:pins,protocol:protocol))
    label = 'Slayer single gadget request'
    GadgetComposition.progress(root,label,0,1) if root
    cases = [{id:'request',prompt:GadgetComposition.prompt(text,protocol),maxTokens:128}]
    reply = GadgetTransfer.native(binary, config.merge(cases: cases), output) do
      GadgetComposition.progress(root, label, 1, 1) if root
    end.fetch('request')
    verdict = {source:source,protocol:protocol,meaning:'unverified',rendered:false,raw:reply.fetch('text')}
    begin
      action = GadgetComposition.evaluate(reply,protocol:protocol,request:text)
      verdict.merge!(status:action.empty? ? 'no-change' : 'compiled',action:action,shape:true)
      unless action.empty?
        artifact = compile(validator,output,action,libraries)
        verdict.merge!(slayer_loaded:true,artifact:artifact)
      end
    rescue ArgumentError, JSON::ParserError, KeyError => error
      verdict.merge!(status:'rejected',error:error.message)
    end
    pins.each { |file, hash| raise "Qualified runtime input changed: #{file}" unless GadgetTransfer.hash(file) == hash }
    File.write(File.join(output,'completed.json'),JSON.pretty_generate(verdict))
    puts JSON.generate(verdict)
    verdict.fetch(:status)
  end
end

if $PROGRAM_NAME == __FILE__
  bytes = STDIN.read(8193)
  raise ArgumentError, 'Input exceeds the request budget' if bytes.bytesize > 8192
  input = JSON.parse(bytes,object_class:GadgetScene::UniqueKeys,max_nesting:4)
  raise ArgumentError, 'Expected one input object' unless input.is_a?(Hash)
  exit 2 if GadgetCompositionOne.run(input) == 'rejected'
end
