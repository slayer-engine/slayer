#!/bin/zsh
set -eu
ruby <<'RUBY'
require 'json'
require 'open3'
root = File.expand_path('bin/native-training-audits')
results = %w[loss-good loss-normalizer loss-mask constraint-good constraint-pass constraint-all].map do |name|
 stdout, stderr, status = Open3.capture3(File.join(root, name))
 File.write(File.join(root, name + '.log'), stdout + stderr)
 expected = name.end_with?('-good') ? status.success? :
  !status.success? && stderr.include?('FAIL:')
 raise "Unexpected audit outcome: #{name}: #{stdout} #{stderr}" unless expected
 {name: name, exit: status.exitstatus, expected: expected}
end
File.write(File.join(root, 'results.json'), JSON.pretty_generate(results))
puts 'Two native gradient audits passed; four injected faults were detected.'
RUBY
