require_relative 'run'

input = JSON.parse(STDIN.read(8193))
abort 'Expected absolute validator and run paths' unless
  input.keys.sort == %w[run validator] && input.values.all? { |path| path.is_a?(String) && path.start_with?('/') }
out, validator = input.values_at('run', 'validator')
lock, completion, decisions = %w[input-lock.json completed.json turns.json].map do |name|
  GadgetTransfer.json(File.join(out, name))
end
pins = lock.fetch('files')
raise 'Validator is absent from the lock' unless pins.key?(validator)
pins.each { |path, digest| raise "Changed pilot input: #{path}" unless GadgetTransfer.hash(path) == digest }
raise 'Unexpected scope' unless !lock.fetch('head_enabled') && !lock.fetch('training_eligible')
fixture = lock.fetch('fixture', GadgetTransfer::FIXTURE)
source_root = lock.fetch('source_root', GadgetTransfer::REPOSITORY)
profiles = GadgetTransfer.profiles(validator, fixture: fixture, source_root: source_root)
planned = profiles.size * 3
raise 'Missing fixture from the input lock' unless pins.key?(fixture) && completion.fetch('planned') == planned
protocol = lock.fetch('protocol', 'baseline')
total = 0
3.times do |index|
  directory = File.join(out, "turn-#{index + 1}")
  reached = profiles.select { |_, item| item[:current] }
  raw_path = File.join(directory, 'raw.jsonl')
  records = if reached.empty?
              raise 'Model saw a blocked prompt' if File.exist?(raw_path)
              {}
            else
              request = GadgetTransfer.json(File.join(directory, 'request.json'))
              ready = reached.map do |id, item|
                message = item.fetch(:source).fetch('turns').fetch(index).fetch('request')
                {'id' => id, 'prompt' => GadgetTransfer.prompt(item.fetch(:current).last, item.fetch(:choices), message, protocol),
                 'maxTokens' => 96}
              end
              rows = File.readlines(raw_path).map { |line| JSON.parse(line) }
              raise 'Unexpected raw wave' unless request.fetch('cases') == ready && request.fetch('variants') == [{'name' => 'disabled'}] &&
                GadgetTransfer.json(File.join(directory, 'terminal.json')).values_at('exitstatus', 'termsig') == [0, nil] &&
                rows.map { |row| row.fetch('caseID') } == reached.keys
              total += rows.size
              rows.to_h { |row| [row.fetch('caseID'), row] }
            end
  profiles.each do |id, item|
    receipt = decisions.find { |row| row.values_at('id', 'turn') == [id, index + 1] }
    raise 'Missing verification row' unless receipt
    if item[:current].nil?
      raise 'Failed sequence did not block subsequent turns' unless receipt.fetch('status') == 'blocked'
      next
    end
    bytes, state = item.fetch(:current)
    target = item.fetch(:source).fetch('turns').fetch(index).fetch('target')
    accepted = begin
      action = GadgetScene.parse_action(records.fetch(id))
      raise ArgumentError, 'Placement is outside this protocol' if action['op'] == 'place' && !GadgetTransfer::PLACEMENT_PROTOCOLS.include?(protocol)
      when_view = protocol == 'view-label' || (protocol == 'view-or-recipe' && action['field'] == 'view')
      effective = when_view ? GadgetScene.bind_view(action, item.fetch(:choices)) : action
      effective = GadgetScene.bind_selector(action, item.fetch(:choices)) if protocol == 'single-selector' || GadgetTransfer::PLACEMENT_PROTOCOLS.include?(protocol)
      effective = GadgetCoordinates.resolve(effective, item.fetch(:source).fetch('turns').fetch(index).fetch('request')) if protocol == 'stock-coordinate-refs'
      after, applied = GadgetScene.apply(effective, bytes, state, item.fetch(:choices))
      desired = state.transform_values(&:dup)
      if target['op'] == 'place'
        entity, recipe, east, north = target.values_at('thing', 'recipe', 'east', 'north')
        desired[entity] = {'recipe' => recipe, 'east' => east, 'north' => north}
      elsif !target.empty?
        entity, field, op, value = target.values_at('thing', 'field', 'op', 'value')
        if op == 'add'
          value = (BigDecimal(desired.fetch(entity).fetch(field).to_s) + BigDecimal(value.to_s)).to_f
        end
        desired.fetch(entity)[field] = value
      end
      observed = GadgetScene.load_scene(validator, item.fetch(:origin), after)
      applied == desired && observed == desired && (!target.empty? || action.empty?)
    rescue ArgumentError, KeyError, JSON::ParserError
      false
    end
    if accepted
      raise 'Accepted artifact differs from native replay' unless receipt.fetch('status') == 'accepted' &&
        File.binread(receipt.fetch('candidate_file')) == after
      item[:current] = [after, observed]
    else
      raise 'Failed turn was not preserved as a failure' unless receipt.fetch('status') == 'failed'
      item[:current] = nil
    end
  end
end
counts = decisions.group_by { |row| row.fetch('status') }.transform_values(&:size)
complete = profiles.count { |_, item| item[:current] }
raise 'Terminal totals differ' unless decisions.size == planned && completion.fetch('by_status') == counts &&
                                    completion.fetch('complete_sequences') == complete
report = {
  time: Time.now.utc.iso8601, protocol: protocol, raw_replies: total, planned_turns: decisions.size,
  verified_inputs: pins.size, by_status: counts, complete_sequences: complete
}
File.open(File.join(out, 'independent-replay.json'), File::WRONLY | File::CREAT | File::EXCL) do |file|
  file.write(JSON.pretty_generate(report))
end
puts JSON.generate(report)
