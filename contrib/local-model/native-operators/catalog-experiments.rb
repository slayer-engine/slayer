require 'json'
require 'digest'
require 'time'
require 'open3'
require 'tempfile'

def write_catalog(path, bytes)
 Tempfile.create('.slayer-catalog-', File.dirname(path)) do |file|
  file.write(bytes)
  file.close
  File.chmod(File.stat(path).mode & 0o777,file.path) if File.exist?(path)
  File.rename(file.path,path)
 end
end
root=ENV.fetch('MLX_DATA_ROOT')
raise 'MLX_DATA_ROOT must be absolute' unless root.start_with?('/')
repo=ENV.fetch('MLX_SOURCE_CHECKOUT',root+'/source/slayer-local-runtime')
extra=JSON.parse(ENV.fetch('MLX_EXTRA_SOURCE_CHECKOUTS','[]'))
unless extra.is_a?(Array) && [repo,*extra].all? { |path|path.is_a?(String) && path.start_with?('/') }
 raise 'Expected an absolute source checkout and a JSON array of absolute extra checkouts'
end
sources=[repo,*extra].uniq.map do |path|
 head,status=Open3.capture2('git','-C',path,'rev-parse','HEAD')
 raise "Source HEAD failed: #{path}" unless status.success?
 branch,status=Open3.capture2('git','-C',path,'symbolic-ref','--quiet','--short','HEAD')
 {checkout:path,commit:head.strip,branch:status.success? ? branch.strip : nil}
end
revisions=sources.map { |source|source.fetch(:commit) }.uniq
artifact=->(path) { {path:path,bytes:File.size(path),sha256:Digest::SHA256.file(path).hexdigest} }
runs=Dir.glob("#{root}/runs/{qwen35,qwen3}-*").select { |p|File.directory?(p) }.sort.map do |p|
 files=Dir.glob("#{p}/**/*",File::FNM_DOTMATCH).select { |f|File.file?(f) && !File.symlink?(f) }
 important=files.select { |f|File.basename(f).match?(/\A(?:RESULTS\.md|README\.md|recipe\.json|metrics\.json|timings\.json|independent-[a-z-]+\.json|paired-[a-z-]+\.json|repeated-(?:benchmark|comparison)\.json|adapter-integrity\.json|provenance\.json|selected-candidate\.json|policy\.json|selection\.json|candidate-freeze\.json|.*-lock\.json|gate-build-status\.json|gate-result\.json|round-summary\.json|coverage\.json|protected-integrity\.json|checkpoint-comparison\.json|runtime-parity\.json|(?:.*-)?completed\.json|.*started\.json|calibration-replay\.json|task-head-gate-policy\.json|gate-handoff\.json|supplement-policy\.json|.*score\.json|.*summary\.json|.*sha256(?:\.json)?|.*manifest\.json|.*decision\.json|.*decisions\.json)\z/) && File.size(f)<2_000_000 }
 {name:File.basename(p),path:p,file_count:files.size,total_bytes:files.sum { |f|File.size(f) },indexed_receipts:important.sort.map { |f|artifact.call(f) },adapters:files.select { |f|File.basename(f)=='adapters.safetensors' }.sort.map { |f|artifact.call(f) }}
end
road=ENV['MLX_SOURCE_ROAD']
raise 'The source road must be absolute' if road && !road.start_with?('/')
history_origin=road ? ['git','--git-dir',road] : ['git','-C',repo]
history,status=Open3.capture2(*history_origin,'log','--topo-order','--date=iso-strict','--format=%H%x09%aI%x09%s',*revisions,'--','contrib/local-model','cmd/refine-human')
raise 'Source history failed; verify that each checkout revision is present in the selected source road' unless status.success?
write_catalog("#{root}/slayer-source-history.txt",history)
renderroot=ENV.fetch('MLX_RENDER_ROOT')
prefix=ENV.fetch('MLX_RENDER_PREFIX')
raise 'Expected absolute render root and nonempty literal prefix' unless renderroot.start_with?('/') && !prefix.empty?
render_pattern=Regexp.new(Regexp.escape(prefix)+'(?:qwen|lookbook|heard|caprica-corpus|catalog|object-edit|sequential|human|self-refinement|refined)')
renderdirs=Dir.children(renderroot).grep(render_pattern).sort.map do |n|
 p="#{renderroot}/#{n}";files=Dir.glob("#{p}/**/*").select { |f|File.file?(f) }
 {path:p,png_count:files.count { |f|File.extname(f)=='.png' },recipes:files.select { |f|%w[recipe.txt recipe.md provenance.md provenance.json].include?(File.basename(f)) }.map { |f|artifact.call(f) },yaml_paths:files.select { |f|%w[.yaml .yml].include?(File.extname(f)) }}
end
x={generated_at:Time.now.utc.iso8601,scope:'Inventory of preserved local Slayer-model experiment artifacts. Raw files and per-run reports remain authoritative. Related render directories do not establish authorship. No filesystem timestamp is used as experimental chronology.',source_checkout:repo,source_commit:sources.first.fetch(:commit),source_worktrees:sources,source_history:artifact.call("#{root}/slayer-source-history.txt"),legacy_preservation:artifact.call("#{root}/legacy-qwen06/preservation.json"),runs:runs,renders:renderdirs,base_integrity_receipt:artifact.call("#{root}/runs/qwen35-contrastive-ablation.2ugNwN/final-weight-integrity.json")}
x[:gates]=Dir.glob("#{root}/gates/{qwen35,qwen3}-*").select { |path| File.directory?(path) }.sort.map do |folder|
 evidence=%w[policy.json sealed.json CONSUMED.json independent-exclusion-check.json].map { |file| File.join(folder,file) }
 {path:folder,consumed:File.file?(File.join(folder,'CONSUMED.json')),receipts:evidence.select { |file| File.file?(file) }.map { |file| artifact.call(file) }}
end
reasoned="#{root}/runs/qwen35-reasoned-repair.bIVzG1"
x[:provenance_anomalies]=[{
 id:'reused-initial-controller-raw-transcript',
 run:reasoned,
 status:'Original raw content unavailable at this filename; later lens-trial content preserved',
 reused_path:"#{reasoned}/choose-mask.raw.txt",
 current_content_sha256:Digest::SHA256.file("#{reasoned}/choose-mask.raw.txt").hexdigest,
 current_content_role:'Lens-observation proposal restoring layer31.mlp only; do not attribute to initial two-group proposal',
 initial_prompt:"#{reasoned}/choose-mask.txt",
 initial_parsed_proposal:"#{reasoned}/model-selected/proposal.json",
 lens_prompt:"#{reasoned}/choose-mask-with-lens.txt",
 lens_parsed_proposal:"#{reasoned}/model-selected-lens/proposal.json",
 correction_raw:"#{reasoned}/choose-mask-repair.raw.txt",
 corrected_proposal:"#{reasoned}/model-selected-repaired/proposal.json",
 audit_rule:'Parsed initial proposal and its prompt remain evidence of that recorded decision; the later raw file cannot reconstruct or corroborate the initial completion.'
}]
x[:provenance_anomalies].each do |item|
 item[:evidence_artifacts]=item.values.select { |v|v.is_a?(String) && v.start_with?('/') && File.file?(v) }.uniq.map { |p|artifact.call(p) }
 item[:writer_script]=artifact.call("#{reasoned}/choose-mask.sh")
end
write_catalog("#{root}/slayer-experiment-ledger.json",JSON.pretty_generate(x))
puts JSON.generate(runs:runs.size,indexed_receipts:runs.sum { |r|r[:indexed_receipts].size },adapter_snapshots:runs.sum { |r|r[:adapters].size },render_folders:renderdirs.size,history_commits:history.lines.size)
