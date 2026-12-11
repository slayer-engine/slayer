require "json"

require 'tmpdir'
require 'fileutils'
require_relative 'serial-compare'

reference_path, run_path = JSON.parse(STDIN.read).values_at('reference', 'run')
reference = SerialStudy.json(reference_path)
completed_chunk = File.join(run_path, 'chunk-0')
cases = SerialStudy.cases(reference).first(32)
head = SerialStudy.json(File.join(completed_chunk, 'request.json')).fetch('head')
instruction = File.read(reference.fetch('instruction'))
expectations = SerialStudy.requests(cases, instruction)
template = SerialStudy.template(reference, head)

def expect_refusal(message)
  yield
rescue ArgumentError => error
  raise unless error.message.include?(message)
else
  raise "Accepted invalid evidence: #{message}"
end

Dir.mktmpdir('serial-pair-audit') do |temporary|
  chunk = File.join(temporary, 'chunk')
  FileUtils.cp_r(completed_chunk, chunk)
  records = SerialStudy.read_chunk(chunk, template, expectations)
  raise 'Expected 32 genuine completed records' unless records.size == 32
  score = SerialStudy.score(cases.first, records.fetch(cases.first.fetch('id')))
  raise 'First saved response should pass' unless score.fetch('passed')

  path = File.join(chunk, 'request.json')
  original_request = File.read(path)
  changed = JSON.parse(original_request)
  changed.fetch('cases').first['prompt'] += ' '
  File.write(path, JSON.generate(changed))
  expect_refusal('request mismatch') { SerialStudy.read_chunk(chunk, template, expectations) }
  File.write(path, original_request)

  raw = File.join(chunk, 'raw.jsonl')
  lines = File.readlines(raw)
  File.write(raw, (lines[0...-2] + [lines.first, lines.last]).join)
  expect_refusal('record IDs differ') { SerialStudy.read_chunk(chunk, template, expectations) }
  File.write(raw, lines.join)

  altered = JSON.parse(lines.first)
  altered.fetch('record')['headSHA256'] = '0' * 64
  File.write(raw, ([JSON.generate(altered) + "\n"] + lines.drop(1)).join)
  expect_refusal('head mismatch') { SerialStudy.read_chunk(chunk, template, expectations) }
  File.write(raw, lines.join)

  File.write(File.join(chunk, 'terminal.json'), '{"exitstatus":124,"termsig":null}')
  expect_refusal('native process did not complete') { SerialStudy.read_chunk(chunk, template, expectations) }
end

policy = {'source_commit' => 'example'}
scores = [{'dataset' => 'training-replay', 'passed' => true}]
completion = {'source_commit' => 'example', 'promoted' => false, 'passed' => true,
              'by_dataset' => {'training-replay' => {'cases' => 1, 'accepted' => 1}}}
SerialStudy.verify_completion(completion, policy, scores, 'audit')
completion.fetch('by_dataset').fetch('training-replay')['accepted'] = 0
expect_refusal('Completion totals') { SerialStudy.verify_completion(completion, policy, scores, 'audit') }
puts 'Verified a completed chunk and refused altered prompts, IDs, head identity, native status, and totals.'
