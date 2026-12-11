require "json"
require "open3"
require_relative "resolve"

def prompt(example)
  turns = example.fetch("messages").take(2).map do |message|
    "<|im_start|>#{message.fetch('role')}\n#{message.fetch('content')}<|im_end|>\n"
  end
  turns.join + "<|im_start|>assistant\n<think>\n\n</think>\n\n"
end

tool = ENV.fetch("SLAYER_EVAL_TOOL")
model = ENV.fetch("SLAYER_EVAL_MODEL")
home = ENV.fetch("SLAYER_EVAL_RUN")
examples = File.readlines(File.join(home, "examples.jsonl")).map { |line| JSON.parse(line) }
held_out = examples.select { |row| row.fetch("split") == "test" }

%w[base tuned].each do |mode|
  adapter = File.join(home, mode == "tuned" ? "adapter" : "no-adapter")
  held_out.each do |example|
    id = example.fetch("id")
    stem = File.join(home, "#{id}.#{mode}")
    if ENV["SLAYER_SCORE_ONLY"] == "1"
      output = File.read(stem + ".response.txt")
    else
      File.write(stem + ".prompt.txt", prompt(example))
      output, status = Open3.capture2e(tool, "lora", "eval",
        "--model", model, "--adapter", adapter, "--prompt", "@#{stem}.prompt.txt",
        "--temperature", "0", "--max-tokens", "96", "--quiet")
      File.write(stem + ".response.txt", output)
      raise "Model run failed for #{id}" unless status.success?
    end
    payload = output.lines.drop_while { |line| !line.start_with?("Trainable parameters:") }.drop(1).join.strip
    fenced = payload.match(/\A```(?:json)?[ \t]*\r?\n(.*)\r?\n```[ \t]*\z/m)
    payload = fenced[1].strip if fenced
    record = {id:id, family:example.fetch("family"), mode:mode, valid:false, exact:false}
    begin
      action = JSON.parse(payload)
      expected_action = example.fetch("action")
      record[:core_correct] = action.is_a?(Hash) && action.select { |key, _| expected_action.key?(key) } == expected_action
      initial = JSON.parse(JSON.generate(example.fetch("scene")))
      edited = ObjectEdit.resolve(initial, action, example.fetch("objects"))
      record.merge!(valid:true, bare_json:fenced.nil?, exact:edited == example.fetch("expected"), action:action)
      File.write(stem + ".scene.yaml", JSON.pretty_generate(edited))
    rescue JSON::ParserError, ArgumentError, KeyError => error
      record[:error] = error.class.name
    end
    puts JSON.generate(record)
    STDOUT.flush
  end
end
