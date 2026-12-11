require "json"
require "pty"
require "tempfile"

# Run native MLX on a PTY so progress is flushed even if the caller logs stdout.
# The progress file is SLAYER_TRAINING_PROGRESS when set; otherwise it is
# training.json in MLX_DATA_ROOT, the shared training data directory.
def publish(path, progress)
  directory = File.dirname(path)
  Tempfile.create(".training-progress-", directory) do |file|
    file.write(JSON.generate(progress.merge(updated_at: Time.now.to_i)) + "\n")
    file.close
    File.rename(file.path, path)
  end
end

data_root = ENV["MLX_DATA_ROOT"]
abort "Set SLAYER_TRAINING_PROGRESS or MLX_DATA_ROOT" unless data_root || ENV["SLAYER_TRAINING_PROGRESS"]
path = File.expand_path(ENV.fetch("SLAYER_TRAINING_PROGRESS") { File.join(data_root, "training.json") })
total = Integer(ENV.fetch("SLAYER_TRAINING_STEPS"))
abort "SLAYER_TRAINING_STEPS must be positive" unless total.positive?
abort "Supply the MLX trainer command" if ARGV.empty?
progress = {name: ENV.fetch("SLAYER_TRAINING_NAME", "MLX"), phase: "train",
            done: 0, total: total}
publish(path, progress)
next_heartbeat = Process.clock_gettime(Process::CLOCK_MONOTONIC) + 10
buffer = +""
status = nil
begin
  reader, writer, pid = PTY.spawn(*ARGV)
  writer.close
  loop do
    if IO.select([reader], nil, nil, 1)
      begin
        chunk = reader.readpartial(4096)
      rescue EOFError, Errno::EIO
        break
      end
      STDOUT.write(chunk)
      STDOUT.flush
      buffer << chunk
      while (newline = buffer.index("\n"))
        line = buffer.slice!(0..newline)
        match = line.match(/\AIteration (\d+): training loss \S+, iterations\/sec (\d+(?:\.\d+)?)/)
        next unless match

        done, rate = Integer(match[1]), Float(match[2])
        next unless done.between?(progress[:done], total)

        progress[:done] = done
        progress[:steps_per_second] = rate
        progress[:eta_seconds] = ((total - done) / rate).ceil if rate.positive?
        publish(path, progress)
      end
    end
    now = Process.clock_gettime(Process::CLOCK_MONOTONIC)
    if now >= next_heartbeat
      publish(path, progress)
      next_heartbeat = now + 10
    end
  end
  _, status = Process.wait2(pid)
  if status.success?
    progress[:done] = total
    progress[:eta_seconds] = 0
    publish(path, progress)
  end
ensure
  reader.close if reader && !reader.closed?
  File.unlink(path) if !status&.success? && File.exist?(path)
end
exit(status.exitstatus || 128 + status.termsig)
