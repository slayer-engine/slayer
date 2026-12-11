require 'tmpdir'
require_relative 'serial-gate-quarantine'

Dir.mktmpdir('slayer-serial-quarantine') do |root|
  source = File.join(root, 'profiles.json')
  clone = File.join(root, 'copied-profiles.json')
  sealed = File.join(root, 'gates', 'unopened')
  FileUtils.mkdir_p(sealed)
  File.write(File.join(sealed, 'profiles.json'), 'unopened')
  raise 'Unopened fixtures entered the claimed registry' unless SerialGateQuarantine.manifests(root).empty?

  File.write(source, '{"profiles":["fixture"]}')
  FileUtils.cp(source, clone)
  hash = SerialGateQuarantine.manifest_hash(source)
  claim = SerialGateQuarantine.claim(root, source, hash, File.join(root, 'attempt'))
  raise 'Unexpected claim identity' unless File.basename(claim) == "#{hash}.json"
  raise 'Registry omitted claimed manifest' unless SerialGateQuarantine.manifests(root) == {File.realpath(source) => hash}

  begin
    SerialGateQuarantine.claim(root, clone, hash, File.join(root, 'duplicate'))
    raise 'A copied manifest was allowed to claim a second attempt'
  rescue ArgumentError => error
    raise unless error.message.include?('already been claimed')
  end

  File.write(source, '{"profiles":["drift"]}')
  begin
    SerialGateQuarantine.manifests(root)
    raise 'Changed manifest was accepted by the registry'
  rescue ArgumentError => error
    raise unless error.message.include?('manifest changed')
  end
end
puts 'Confirmation quarantine audit passed'
