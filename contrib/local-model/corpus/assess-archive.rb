# Read exported examples on stdin from the render archive root.
require "json"
require "open3"
require "tempfile"
require "timeout"
require_relative 'training-eligibility'

# Bound a check that stalls while opening an old scene or external dataset.
def assess(renderer, file)
  Open3.popen2e({"GOMAXPROCS" => "2"}, renderer, "assess", file) do |input, output, process|
    input.close
    begin
      log = Timeout.timeout(20) { output.read }
      return [log, process.value.success?]
    rescue Timeout::Error
      begin
        Process.kill("KILL", process.pid)
      rescue Errno::ESRCH
        # The process exited while the timer fired.
      end
      process.join
      return ["assessment timed out", false]
    end
  end
end

archive = File.expand_path(".")
slayer = File.expand_path("../../..", __dir__)
renderer = ENV.fetch("SLAYER_BIN", File.join(slayer, "bin", "slayer"))
abort "Slayer binary is unavailable" unless File.executable?(renderer)
abort "Run from the render archive root, which contains frames/" unless Dir.exist?("frames")
abort "Set SLAYER_CACHE to the shared cache path" unless ENV["SLAYER_CACHE"]

examples = STDIN.each_line.map { |line| JSON.parse(line) }.uniq { |row| row.fetch("id") }
jobs = Queue.new
examples.each { |row| jobs << row }
workers = 2.times.map do
  Thread.new do
    while (row = (jobs.pop(true) rescue nil))
      begin
        excluded=[row['reference'],row['source_recipe']].compact.any?{|p|SlayerTrainingEligibility.excluded?(p,root:archive)}
      rescue ArgumentError=>error
        puts JSON.generate(id:row.fetch('id'),accepted:false,reason:error.message)
        next
      end
      if excluded
        puts JSON.generate(id:row.fetch('id'),accepted:false,reason:'training_excluded')
        next
      end
      target = row.fetch("target").dup
      target["scene"] = target.fetch("scene").dup
      if (set = target.fetch("scene")["set"])
        namespace, path = set.split("/", 2)
        root = {"archive" => archive, "slayer" => slayer}.fetch(namespace)
        absolute = File.expand_path(path, root)
        raise "Set escapes its namespace" unless absolute.start_with?(root + "/")
        if namespace=='archive' && SlayerTrainingEligibility.excluded?(absolute,root:archive)
          puts JSON.generate(id:row.fetch('id'),accepted:false,reason:'training_excluded')
          next
        end
        target.fetch("scene")["set"] = absolute
      end
      target["$schema"] = "https://github.com/janearc/slayer/schemas/job-v1.json"
      Tempfile.create(["slayer-archive-", ".yaml"]) do |file|
        file.write(JSON.generate(target))
        file.flush
        output, accepted = assess(renderer, file.path)
        warning = output.lines.find { |line| line.include?("will not draw") } || output.lines.last
        record = {id: row.fetch("id"), accepted: accepted}
        record[:reason] = warning.strip if !accepted && warning
        puts JSON.generate(record)
      end
    end
  end
end
workers.each(&:value)
