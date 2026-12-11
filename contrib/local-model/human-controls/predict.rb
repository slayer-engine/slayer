require "json"
require "net/http"
require "yaml"

# Generate a Slayer scene from a bounded local model response.
# A failed candidate is never written as a scene.
root = File.expand_path("../../..", __dir__)
schema = JSON.parse(File.read(File.join(root, "set/ecosystem-v2.schema.json")))
defs = schema.fetch("$defs")
controls = defs.fetch("humanControls").fetch("properties")
side = defs.fetch("humanChestSide").fetch("properties")
schema = {
  type: "object", additionalProperties: false,
  required: %w[stature_m reference_chart_diameter_mm],
  properties: {
    "stature_m" => controls.fetch("stature"),
    "reference_chart_diameter_mm" => {
      type: "number", minimum: side.fetch("areola-radius").fetch("minimum") * 2000,
      maximum: side.fetch("areola-radius").fetch("maximum") * 2000
    }
  }
}

def valid_controls?(values, schema)
  properties = schema.fetch(:properties)
  return false unless values.is_a?(Hash) && values.keys.sort == properties.keys.sort

  properties.all? do |key, bounds|
    minimum, maximum = bounds.transform_keys(&:to_sym).values_at(:minimum, :maximum)
    values[key].is_a?(Numeric) && values[key].between?(minimum, maximum)
  end
end

target = JSON.parse($stdin.read)
expected = target.reject { |key, _| key == "brief" }
if expected.empty?
  brief = target.fetch("brief")
else
  abort("Target outside the constructor range") unless valid_controls?(expected, schema)
  brief = target.fetch("brief") do
    "Make the adult #{expected.fetch('stature_m')} metres tall " \
      "with a shared reference chart diameter of #{expected.fetch('reference_chart_diameter_mm')} millimetres."
  end
end
model = ENV.fetch("SLAYER_HUMAN_MODEL", "qwen3:0.6b")
request = Net::HTTP::Post.new("/api/chat", "Content-Type" => "application/json")
request.body = JSON.generate(
  model: model, think: false, stream: false, format: schema,
  options: {temperature: 0, num_predict: 96},
  messages: [
    {role: "system", content: "Extract two numbers from the request as JSON. stature_m is height in metres. reference_chart_diameter_mm is diameter in millimetres. Keep the units in the request."},
    {role: "user", content: brief}
  ]
)
http = Net::HTTP.new("127.0.0.1", Integer(ENV.fetch("SLAYER_HUMAN_PORT", "11434")), nil)
http.open_timeout = 5
http.read_timeout = 60
response = http.request(request)
abort("Local Qwen request failed: #{response.code}") unless response.is_a?(Net::HTTPSuccess)
answer = JSON.parse(JSON.parse(response.body).fetch("message").fetch("content"))
valid = valid_controls?(answer, schema)
matched = valid && expected.all? { |key, value| (answer[key] - value).abs <= 1e-8 } unless expected.empty?
warn JSON.generate(model: model, brief: brief, expected: expected, actual: answer, valid: valid, matched: matched)
abort("Candidate was invalid or missed the requested values") if !valid || matched == false

scene = YAML.safe_load(File.read(File.join(ENV.fetch("SLAYER_SETS"), "bioforms/adult-human-controls.yaml")))
studio = scene.fetch("scene")
human = studio.fetch("recipes").fetch("specimen").fetch("human")
human["stature"] = answer.fetch("stature_m")
human.fetch("chest").fetch("common")["areola-radius"] = answer.fetch("reference_chart_diameter_mm") / 2000.0
puts YAML.dump(scene)
