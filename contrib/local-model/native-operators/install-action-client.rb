require 'json'
require 'digest'
require 'open3'
require 'fileutils'
require 'time'

code = File.expand_path(__dir__)
repo = File.expand_path('../../..', code)
input = JSON.parse(STDIN.read(8193))
keys = %w[data_root output rebuild_proof runtime_dir]
unless input.is_a?(Hash) && input.keys.sort == keys && input.values.all? { |x| x.is_a?(String) && x.start_with?('/') }
  raise 'Expected absolute data_root, runtime_dir, rebuild_proof and output'
end
dirty, status = Open3.capture2('git', '-C', repo, 'status', '--porcelain')
raise 'Commit caller source before deployment' unless status.success? && dirty.empty?
head, status = Open3.capture2('git', '-C', repo, 'rev-parse', 'HEAD')
raise 'Caller commit unavailable' unless status.success?
data = input.fetch('data_root')
runtime = input.fetch('runtime_dir')
output = input.fetch('output')
raise 'Deployment already exists; choose a new named directory' if File.exist?(output)
sha = ->(f) { Digest::SHA256.file(f).hexdigest }
profile = JSON.parse(File.read(code + '/clients/actions/profile.json'))
evaluation = data + '/' + profile.fetch('evaluation')
stream = data + '/' + profile.fetch('stream_reference')
proof = JSON.parse(File.read(input.fetch('rebuild_proof')))
build = JSON.parse(File.read(runtime + '/build-provenance.json'))
frozen = JSON.parse(File.read(runtime + '/source-freeze-bounded-stream.json'))
binary = runtime + '/bounded-stream'
unless proof.fetch('passed') && proof.fetch('fresh_gates_replayed') == false &&
       proof.fetch('operator_source_commit') == build.fetch('source_commit') &&
       frozen.fetch('program_sha256') == sha.call(binary)
  raise 'Rebuilt runtime comparison missing/mismatched'
end
unless proof.fetch('checks').any? { |x| x.fetch('program') == 'bounded-stream' && x.fetch('records') == 6 && x.fetch('all_nonvolatile_fields_exact') }
  raise 'Rebuilt stream lacks exact execution comparison'
end
freeze = JSON.parse(File.read(evaluation + '/operator-freeze.json'))
unless freeze.fetch('head_sha256') == profile.fetch('head_sha256') && freeze.fetch('adapter_sha256') == profile.fetch('adapter_sha256')
  raise 'Wrong trained operator profile'
end
instruction = evaluation + '/definition-instruction.txt'
locks = JSON.parse(File.read(evaluation + '/input-lock.json')).fetch('files')
raise 'Qualified instruction changed' unless sha.call(instruction) == locks.fetch('definition-instruction.txt')
audit_out, audit_err, audit_status = Open3.capture3('ruby', code + '/clients/actions/boundary-mutations.rb')
raise 'Caller boundary audit failed: ' + audit_err unless audit_status.success?
audit = JSON.parse(audit_out)
raise 'Caller boundary audit incomplete' unless audit.fetch('passed') && audit.fetch('results').size == 4

FileUtils.mkdir_p(File.dirname(output))
Dir.mkdir(output)
Dir.mkdir(output + '/client')
files = %w[human_action_request.rb action-state.rb ready_operator.rb ready.rb run.rb README.md]
files.each { |f| FileUtils.cp(code + '/clients/actions/' + f, output + '/client/' + f) }
FileUtils.cp(code + '/clients/actions/human-action', output + '/human-action')
File.chmod(0755, output + '/human-action')
FileUtils.cp(instruction, output + '/client/instruction.txt')
File.write(output + '/client/mutation-summary.json', JSON.pretty_generate(audit))
File.write(output + '/operator-freeze.json', JSON.pretty_generate(freeze))
proofs = [evaluation + '/decision.json', evaluation + '/render-verification.json',
          evaluation + '/render-published.json', stream + '/decision.json',
          input.fetch('rebuild_proof'), runtime + '/build-provenance.json']
source = {
  data_root: data, evaluation: evaluation, stream_root: stream, backend: binary,
  backend_sha256: sha.call(binary), base: data + '/' + profile.fetch('model'),
  rebuild_proof: input.fetch('rebuild_proof'), proof_files: proofs.to_h { |f| [f, sha.call(f)] },
  caller_source_commit: head.strip, operator_source_commit: build.fetch('source_commit')
}
File.write(output + '/source.json', JSON.pretty_generate(source))
tracked = %w[human-action source.json operator-freeze.json] + files.map { |f| 'client/' + f } +
          %w[client/instruction.txt client/mutation-summary.json]
File.write(output + '/client/input-lock.json', JSON.pretty_generate(time: Time.now.utc.iso8601,
  files: tracked.to_h { |f| [f, sha.call(output + '/' + f)] }))
File.write(output + '/deployment.json', JSON.pretty_generate(time: Time.now.utc.iso8601,
  caller_source_commit: head.strip, operator_source_commit: build.fetch('source_commit'),
  model_or_alias_changed: false, source_home_required: false))
puts JSON.generate(deployed: output, source_commit: head.strip, operator_source_commit: build.fetch('source_commit'))
