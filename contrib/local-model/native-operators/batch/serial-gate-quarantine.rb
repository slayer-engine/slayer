require 'digest'
require 'fileutils'
require 'json'
require 'time'

module SerialGateQuarantine
  module_function

  def directory(root)
    File.join(root, 'gates', '.serial-confirmation-quarantine')
  end

  def manifest_hash(path)
    Digest::SHA256.file(path).hexdigest
  end

  def claim(root, manifest, expected_hash, attempt)
    unless expected_hash.match?(/\A[0-9a-f]{64}\z/) && manifest_hash(manifest) == expected_hash
      raise ArgumentError, 'Confirmation manifest changed before claiming it'
    end

    registry = directory(root)
    FileUtils.mkdir_p(registry)
    path = File.join(registry, "#{expected_hash}.json")
    File.open(path, File::WRONLY | File::CREAT | File::EXCL) do |file|
      file.write(JSON.pretty_generate(
        time: Time.now.utc.iso8601, consumed_manifest: File.realpath(manifest),
        manifest_sha256: expected_hash, attempt: attempt, training_eligible: false
      ))
    end
    path
  rescue Errno::EEXIST
    raise ArgumentError, 'This confirmation manifest has already been claimed'
  end

  def manifests(root)
    Dir.glob(File.join(directory(root), '*.json')).sort.to_h do |claim|
      receipt = JSON.parse(File.read(claim))
      path = receipt.fetch('consumed_manifest')
      hash = receipt.fetch('manifest_sha256')
      unless File.basename(claim) == "#{hash}.json" && receipt.fetch('training_eligible') == false &&
             manifest_hash(path) == hash
        raise ArgumentError, "Claimed confirmation manifest changed: #{path}"
      end
      [path, hash]
    end
  end
end
