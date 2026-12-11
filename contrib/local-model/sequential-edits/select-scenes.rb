require "date"
require "digest"
require "json"
require "open3"
require "tempfile"
require "timeout"
require "yaml"
require "zlib"

def assess(renderer, target)
  Tempfile.create(["sequence", ".yaml"]) do |file|
    file.write(JSON.generate(target))
    file.flush
    Open3.popen2e({"GOMAXPROCS"=>"1"}, renderer, "assess", file.path) do |input, output, process|
      input.close
      begin
        Timeout.timeout(8) { output.read }
        process.value.success?
      rescue Timeout::Error
        begin
          Process.kill("KILL", process.pid)
        rescue Errno::ESRCH
        end
        process.join
        false
      end
    end
  end
end

def family(file)
  parts = file.split("/")
  stem = File.basename(file, ".yaml")
  return "caprica" if file.match?(/caprica|fresno|system-book/i)
  return "moonlake" if file.match?(/moon[-_]?lake/i)
  return "heard" if file.match?(/heard/i)
  return "golden-hour" if file.match?(/golden[-_]?hour/i)
  return parts[1] if parts.length > 2

  stem.split("-").first(2).join("-")
end

root = File.expand_path("../../..", __dir__)
renderer = ENV.fetch("SLAYER_BIN", File.join(root, "bin", "slayer"))
abort "Slayer binary is unavailable" unless File.executable?(renderer)
abort "Set SLAYER_CACHE to the shared cache path" unless ENV["SLAYER_CACHE"]
files, result = Open3.capture2e("git", "-C", root, "ls-files", "-z", "sets/*.yaml")
abort files unless result.success?
seen = {}
items = files.split("\0").map do |file|
  absolute = File.join(root, file)
  next unless File.file?(absolute)
  contents = File.read(absolute)
  digest = Digest::SHA256.hexdigest(contents)
  next if seen[digest]
  seen[digest] = true
  document = YAML.safe_load(contents, permitted_classes:[Date, Time], aliases:true)
  scene = document["scene"] if document.is_a?(Hash)
  next unless scene.is_a?(Hash) && scene["cameras"].is_a?(Hash) && !scene["cameras"].empty?
  group = family(file)
  tag = Zlib.crc32(group) % 10
  {path:file, id:"scene-#{digest[0,10]}", family:group,
   split:tag == 0 ? "test" : (tag == 1 ? "valid" : "train"),
   title:scene["name"] || File.basename(file, ".yaml"), camera:scene["cameras"].keys.first,
   film:{width:640,height:360,rays:1,wide:48,exposure:0.8}}
rescue Psych::Exception, SystemCallError
  nil
end
# Interleave families before validation so a large collection cannot take the set.
groups = items.compact.group_by { |row| row.fetch(:family) }.sort_by { |group, _| Digest::SHA256.hexdigest(group) }
pending = groups.map(&:last)
count = 0
while pending.any? { |rows| !rows.empty? } && count < 200
  round = pending.map(&:shift).compact
  round.each_slice(3) do |batch|
    verified = batch.map do |row|
      Thread.new do
        target = {
          "$schema"=>"https://github.com/janearc/slayer/schemas/job-v1.json",
          scene:{set:File.join(root,row.fetch(:path))}, camera:{name:row.fetch(:camera)},
          film:row.fetch(:film), renderer:"cpu"
        }
        assess(renderer, target) ? row : nil
      end
    end.map(&:value).compact
    verified.each do |row|
      break if count == 200
      puts JSON.generate(row)
      STDOUT.flush
      count += 1
    end
    break if count == 200
  end
end
warn "Selected #{count} assessed scene sets from #{items.compact.length} authored candidates"
exit(count == 200 ? 0 : 1)
