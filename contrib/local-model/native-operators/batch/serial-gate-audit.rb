require_relative 'serial-gate'
require_relative 'create-serial-gate'

def refused(message)
  yield
rescue ArgumentError => error
  raise unless error.message.include?(message)
else
  raise 'Invalid gate evidence accepted'
end

training = {'cases' => 600, 'fixes' => ['one'], 'regressions' => []}
open = {'cases' => 96, 'parent_accepted' => 96, 'candidate_accepted' => 96, 'regressions' => []}
SerialReadoutGate.ready!('training-replay' => training, 'open-actions' => open)
refused('entry criteria') do
  SerialReadoutGate.ready!('training-replay' => training, 'open-actions' => open.merge('candidate_accepted' => 95))
end
refused('entry criteria') do
  SerialReadoutGate.ready!('training-replay' => training.merge('regressions' => ['one']), 'open-actions' => open)
end

profiles = SerialGateFixtures.profiles
first = profiles.first
source = first.fetch('source')
turn = first.fetch('turns').first.fetch('contract')
record = {
  'completed' => true, 'completionKind' => 'model-eos', 'routedToNoop' => false,
  'tokens' => [1], 'modelGeneratedTokens' => [1],
  'text' => JSON.generate(field: turn.fetch('field'), op: turn.fetch('operation'), value: turn.fetch('value'))
}
scored = SerialReadoutGate.result(first, 0, source, record)
raise 'Signed edit must be accepted' unless scored.fetch('status') == 'accepted'
raise 'Accepted state must change only the requested control' unless
  scored.fetch('actual_after').values_at(SerialGateFixtures::HIP, SerialGateFixtures::SHOULDER) == [0.982, 0.996]
blocked = SerialReadoutGate.result(first, 1, nil, nil)
raise 'A missing accepted state must block the next turn' unless blocked.fetch('status') == 'blocked' && blocked['actual_after'].nil?

candidate = profiles.flat_map do |profile|
  profile.fetch('turns').each_with_index.map do |turn_spec, index|
    {'profile' => profile.fetch('id'), 'turn' => index + 1, 'source' => profile.fetch('source'),
     'request' => turn_spec.fetch('request'), 'contract' => turn_spec.fetch('contract'), 'status' => 'accepted'}
  end
end
parent = candidate.map(&:dup)
parent[0]['status'] = 'failed'
(1..4).each { |i| parent[i].merge!('status' => 'blocked', 'source' => nil) }
result = SerialReadoutGate.combine(parent, candidate)
raise 'Blocked parent turns must keep the denominator without inflating fixes' unless
  result.values_at(:passed, :planned_turns_per_arm, :same_source_pairs, :matched_fixes) ==
    [true, 60, 56, [[first.fetch('id'), 1]]]
regression = candidate.map(&:dup)
regression[5]['status'] = 'failed'
raise 'One lost candidate turn must fail the gate' if SerialReadoutGate.combine(parent, regression).fetch(:passed)
refused('identities') { SerialReadoutGate.combine(parent, candidate.reverse) }
puts 'Verified replay entry, accepted state, blocked turns, matched fixes, and candidate rejection.'
