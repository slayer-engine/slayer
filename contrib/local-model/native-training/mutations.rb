source = File.dirname(__FILE__)
out = File.expand_path('../../../bin/native-training-audits', source)
mutations = {
 'loss-normalizer' => ['LossObjective.swift',
  'normalizer.map { MLXArray($0) } ?? tokenCount', 'tokenCount'],
 'loss-mask' => ['LossObjective.swift',
  'let retained = mask', 'let retained = MLXArray.ones(like: mask)'],
 'constraint-pass' => ['UpdateConstraint.swift',
  'frozenKeys.contains(key)', 'false'],
 'constraint-all' => ['UpdateConstraint.swift',
  'frozenKeys.contains(key)', 'true'],
}
mutations.each do |name, (file, original, changed)|
 text = File.read(File.join(source, file))
 raise "Mutation target missing: #{name}" unless text.scan(original).size == 1
 File.write(File.join(out, name + '.swift'), text.sub(original, changed))
end
