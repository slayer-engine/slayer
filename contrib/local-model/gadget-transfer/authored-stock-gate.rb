require_relative 'authoring-gate'

module AuthoredStockGate
  module_function

  PLAN = {
    family:'authored-stock-confirmation',groups:%w[drag-v8 coupled-turboprop],revision:GadgetTransfer::RELEASE,
    fixture:File.join(__dir__,'authored-stock-confirmation.json'),
    aliases:{
      'nhra-top-fuel-500.yaml'=>{'assembled'=>'strip-cover','cutaway'=>'block-section','exploded'=>'train-layout'},
      'double-mamba.yaml'=>{'assembled'=>'case-closed','cutaway'=>'shaft-section','exploded'=>'hardware-layout'}
    }
  }.freeze

  def freeze(input)
    root, gate = input.values_at('data_root','gate')
    selection = File.join(root,'runs/qwen35-gadget-coordinate-grounding-reference.20261130-a/independent-replay.json')
    proof = GadgetTransfer.json(selection)
    unless proof.values_at('protocol','raw_replies','by_status','complete_sequences') ==
           ['stock-coordinate-direct',30,{'accepted'=>30},10]
      raise 'Expected the exact open placement baseline'
    end
    families = GadgetTransfer.json(PLAN.fetch(:fixture)).group_by { |row| row.fetch('family') }
    unless families.keys.sort == PLAN.fetch(:groups).sort &&
           families.values.all? { |group| group.size == 3 && group.map { |row| row.fetch('source') }.uniq.size == 1 }
      raise 'Expected two complete authored families'
    end
    ExhibitAuthoringGate.freeze(input,plan:PLAN)
    policy_path = File.join(gate,'policy.json')
    policy = GadgetTransfer.json(policy_path)
    files = policy.fetch('files')
    stage = "#{gate}/source/"
    files.each do |file,digest|
      next unless file.start_with?("#{stage}manufacture/")
      relative = file.delete_prefix(stage)
      bytes, status = Open3.capture2('git','-C',GadgetTransfer::REPOSITORY,'show',"#{PLAN.fetch(:revision)}:#{relative}")
      unless status.success? && Digest::SHA256.hexdigest(bytes) == digest
        raise 'Staged sidecar differs from the accepted authored release'
      end
    end
    files[selection] = GadgetTransfer.hash(selection)
    policy['families'] = families.transform_values(&:size)
    File.write(policy_path,JSON.pretty_generate(policy))
  end

  def audit(input)
    root, gate, run = input.values_at('data_root','gate','audit')
    policy = GadgetTransfer.json(File.join(gate,'policy.json'))
    lock, proof, turns = %w[input-lock independent-replay turns].map { |file| GadgetTransfer.json(File.join(run,"#{file}.json")) }
    manifest = File.join(gate,'profiles.json')
    digest = GadgetTransfer.hash(manifest)
    claim_path = File.join(gate,'CONSUMED.json')
    claim = GadgetTransfer.json(claim_path)
    shared = File.join(root,'gates/.serial-confirmation-quarantine',"#{digest}.json")
    unless claim.values_at('attempt','consumed_manifest','manifest_sha256','training_eligible') == [run,manifest,digest,false] &&
           File.binread(claim_path) == File.binread(shared) &&
           lock.values_at('fixture','gate_family','protocol','training_eligible') == [manifest,PLAN.fetch(:family),'stock-exhibit',false] &&
           proof.fetch('planned_turns') == 18 && turns.size == 18
      raise 'Unexpected held-out authored placement audit'
    end
    groups = GadgetTransfer.json(manifest).group_by { |row| row.fetch('family') }
    rows = turns.group_by { |row| row.fetch('id') }
    families = groups.transform_values do |profiles|
      matched = profiles.map { |profile| rows.fetch(profile.fetch('id')) }
      accepted = matched.flatten.count { |row| row.fetch('status') == 'accepted' }
      complete = matched.count { |seq| seq.all? { |row| row.fetch('status') == 'accepted' } }
      {accepted:accepted,complete_sequences:complete,planned:9}
    end
    accepted = families.values.sum { |row| row.fetch(:accepted) }
    unless proof.fetch('by_status').fetch('accepted',0) == accepted &&
           policy.fetch('families') == groups.transform_values(&:size)
      raise 'Whole-family authored placement verdict differs'
    end
    result = {time:Time.now.utc.iso8601,manifest_sha256:digest,accepted:accepted,planned:18,
              by_family:families,raw_replies:proof.fetch('raw_replies'),verified_inputs:proof.fetch('verified_inputs'),
              passed:accepted==18,training_eligible:false}
    File.open(File.join(run,'family-comparison.json'),File::WRONLY|File::CREAT|File::EXCL) { |file| file.write(JSON.pretty_generate(result)) }
    puts JSON.generate(result)
  end
end

if $PROGRAM_NAME == __FILE__
  input = JSON.parse(STDIN.read(8193))
  raise ArgumentError, 'Expected absolute paths' unless input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
  case input.keys.sort
  when %w[data_root gate validator] then AuthoredStockGate.freeze(input)
  when %w[data_root gate output validator] then ExhibitAuthoringGate.run(input,plan:AuthoredStockGate::PLAN)
  when %w[audit data_root gate] then AuthoredStockGate.audit(input)
  else raise ArgumentError, 'Unexpected fresh stock authoring arguments'
  end
end
