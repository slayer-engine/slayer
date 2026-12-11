require_relative 'compose'
require_relative 'rotary-gate'

def exactly(reply, protocol, request, target)
  candidate = GadgetComposition.evaluate(reply, protocol: protocol, request: request)
  candidate == target ? candidate : nil
rescue ArgumentError, JSON::ParserError, KeyError
  nil
end

input = JSON.parse(STDIN.read(8193))
unless input.keys.sort == %w[output run validator] && input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
  raise ArgumentError, 'Expected absolute output, run and validator paths'
end
output, run, validator = input.values_at('output','run','validator')
source = RotaryGate.checked_commit
lock, review, runtime, scored = %w[input-lock independent-replay request scored].map do |name|
  GadgetTransfer.json(File.join(run,"#{name}.json"))
end
raw = File.readlines(File.join(run,'raw.jsonl')).map { |line| JSON.parse(line) }
pins = lock.fetch('files')
fixture = GadgetTransfer.json(lock.fetch('fixture'))
requests = runtime.fetch('cases')
unless lock.fetch('protocol') == 'part-map' && pins.key?(validator) &&
       [fixture.size,requests.size,raw.size,scored.size].uniq == [review.fetch('replies')]
  raise 'Expected independently audited compact responses and exact fixture'
end
%w[input-lock.json independent-replay.json request.json scored.json raw.jsonl].each do |name|
  file = File.join(run,name)
  pins[file] = GadgetTransfer.hash(file)
end
pins.each { |file, hash| raise "Changed archived generation input: #{file}" unless GadgetTransfer.hash(file) == hash }
Dir.mkdir(output)
scenes = File.join(output,'scenes')
libraries = File.join(scenes,'libraries')
FileUtils.mkdir_p(libraries)
GadgetComposition::TEMPLATES.values.map(&:first).uniq.each do |file|
  archived = File.join(run,'scenes','libraries',file)
  destination = File.join(libraries,file)
  FileUtils.cp(archived,destination)
  raise 'Staged library changed' unless GadgetTransfer.hash(destination) == pins.fetch(archived)
end
cases = fixture.zip(requests,raw,scored).map do |entry, saved, reply, prior|
  id, request, target = entry.values_at('id','request','target')
  frozen_prompt = GadgetComposition.prompt(request,'grounded-map')
  unless [saved.fetch('id'),reply.fetch('caseID'),prior.fetch('id')].all? { |value| value == id } &&
         saved.fetch('prompt') == frozen_prompt && prior.fetch('actual') == reply.fetch('text')
    raise 'Posterior grounding altered native generation inputs'
  end
  target = GadgetComposition.canonical(target)
  baseline = exactly(reply,'part-map',request,target)
  recovered = exactly(reply,'grounded-map',request,target)
  raise 'Historical ungrounded score changed' unless !baseline.nil? == prior.fetch('accepted')
  artifact = if recovered && !recovered.empty?
               compiled = GadgetComposition.materialize(recovered,File.join(scenes,"model-#{id}"),validator)
               reference = File.join(run,'scenes',"reference-#{id}.assembly.yaml")
               raise 'Grounded assembly differs from the independent reference' unless File.binread(reference) == File.binread(compiled.fetch(:assembly))
               compiled
             end
  {id:id,raw:reply.fetch('text'),accepted_before:!baseline.nil?,accepted_now:!recovered.nil?,
   effective_action:recovered, artifact:artifact, generated_tokens:reply.fetch('modelGeneratedTokens').size}
end
repairs = cases.select { |row| !row.fetch(:accepted_before) && row.fetch(:accepted_now) }.map { |row| row.fetch(:id) }
regressions = cases.select { |row| row.fetch(:accepted_before) && !row.fetch(:accepted_now) }.map { |row| row.fetch(:id) }
pins.each { |file, hash| raise "Changed archived generation input: #{file}" unless GadgetTransfer.hash(file) == hash }
File.write(File.join(output,'scored.json'),JSON.pretty_generate(cases))
report = {source:source, archived_run:run, cases:cases.size, accepted_before:cases.count { |row| row.fetch(:accepted_before) },
          accepted_now:cases.count { |row| row.fetch(:accepted_now) }, repairs:repairs, regressions:regressions,
          used_existing_native_replies:true,prompt_bytes_unchanged:true,training_eligible:false,inputs:pins}
File.write(File.join(output,'completed.json'),JSON.pretty_generate(report))
puts JSON.generate(report.reject { |key,_| key == :inputs })
