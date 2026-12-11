require "json"
require "net/http"

FIELDS = {
  "width"=>[64, 2048], "height"=>[64, 2048], "rays"=>[1, 8],
  "wide"=>[16, 100], "exposure"=>[0.01, 8]
}.freeze
OPS = %w[set add multiply].freeze

def action(field, op, value)
  {"field"=>field, "op"=>op, "value"=>value}
end

def apply(state, choice)
  raise ArgumentError, "Invalid action" unless choice.is_a?(Hash) && choice.keys.sort == %w[field op value]
  field, op, value = choice.values_at("field", "op", "value")
  low, high = FIELDS.fetch(field)
  unless OPS.include?(op) && value.is_a?(Numeric) && value.finite?
    raise ArgumentError, "Invalid operation or value"
  end
  old = state.fetch(field)
  updated = case op
            when "set" then value
            when "add" then old + value
            when "multiply" then old * value
            end
  unless updated.between?(low, high) && (!%w[width height rays].include?(field) || updated == updated.to_i)
    raise ArgumentError, "Result outside film limits"
  end
  updated = updated.to_i if %w[width height rays].include?(field)
  state.merge(field => updated)
end

def commands(index)
  case index % 4
  when 0
    increment = index % 3 == 0 ? 12 : 24
    [["Widen the field of view by #{increment} degrees and leave everything else alone.",
      action("wide","add",increment)],
     ["If the current field of view is at least 66 degrees, halve the current exposure. Otherwise increase exposure by 25 percent. Keep the field of view you just set.",
      ->(s) { action("exposure","multiply",s["wide"] >= 66 ? 0.5 : 1.25) }]]
  when 1
    [["Make the current frame width 25 percent larger. Keep its height.",
      action("width","multiply",1.25)],
     ["Take 90 pixels off the current frame height without changing the new width.",
      ->(_s) { action("height","add",-90) }]]
  when 2
    rays = index % 3 == 0 ? 2 : 3
    [["Use #{rays} rays along each pixel side. Keep the other settings.",
      action("rays","set",rays)],
     ["If you now have three rays per pixel side, cut exposure in half. Otherwise increase exposure by half. Keep the current ray count.",
      ->(s) { action("exposure","multiply",s["rays"] == 3 ? 0.5 : 1.5) }]]
  else
    increment = index % 3 == 0 ? 72 : 144
    [["Add #{increment} pixels to the current frame height without changing its width.",
      action("height","add",increment)],
     ["If the current frame height is 480 pixels or taller, use a 60 degree field of view. Otherwise use 36 degrees. Keep the new frame dimensions.",
      ->(s) { action("wide","set",s["height"] >= 480 ? 60 : 36) }]]
  end
end

def initial(scene, index)
  scene.fetch("film").merge("width"=>640 + 32 * (index % 8),
    "exposure"=>[0.4,0.6,0.8,1.0][index % 5 % 4])
end

def messages(scene, state, instruction)
  [
    {role:"system", content:"Return one JSON Slayer film edit with field, op and value. Fields: width and height in pixels, wide as field of view in degrees, rays along each pixel side, exposure as a multiplier. Operations: set replaces a value; add adds a signed amount; multiply uses a factor. Change only the requested field. The scene and camera stay fixed."},
    {role:"user", content:"Scene #{scene.fetch('id')}. Current film: #{JSON.generate(state)}. #{instruction}"}
  ]
end

def predict(http, model, messages)
  body = {
    model:model, temperature:0, seed:37, reasoning_effort:"none", max_tokens:100,
    messages:messages,
    response_format:{type:"json_schema",json_schema:{name:"film_edit",strict:true,schema:{
      type:"object",additionalProperties:false,required:%w[field op value],
      properties:{field:{enum:FIELDS.keys},op:{enum:OPS},value:{type:"number"}}
    }}}
  }
  req = Net::HTTP::Post.new("/v1/chat/completions")
  req["Content-Type"] = "application/json"
  req.body = JSON.generate(body)
  response = http.request(req)
  raise "Local model returned HTTP #{response.code}" unless response.is_a?(Net::HTTPSuccess)
  JSON.parse(response.body).fetch("choices").first.fetch("message").fetch("content")
end

model = ENV.fetch("SLAYER_SEQUENCE_MODEL", "qwen3:0.6b")
port = Integer(ENV.fetch("SLAYER_SEQUENCE_PORT", "11434"))
evaluate = ENV["SLAYER_SEQUENCE_EVAL"] == "1"
http = Net::HTTP.new("127.0.0.1", port, nil)
http.open_timeout = 5
http.read_timeout = 45

STDIN.each_line.with_index do |line, index|
  scene = JSON.parse(line)
  initial_state = initial(scene, index)
  expected_state = initial_state
  current_state = initial_state
  turns = commands(index).map do |instruction, spec|
    expected = spec.respond_to?(:call) ? spec.call(expected_state) : spec
    expected_state = apply(expected_state, expected)
    prompt = messages(scene, current_state, instruction)
    taught = spec.respond_to?(:call) ? spec.call(current_state) : spec
    row = {prompt:prompt, expected:taught, state_before:current_state}
    if evaluate
      content = predict(http, model, prompt)
      row[:response] = content
      begin
        proposed = JSON.parse(content)
        after = apply(current_state, proposed)
        row[:turn_pass] = after == apply(current_state, taught)
        row[:prediction] = proposed
        current_state = after
      rescue JSON::ParserError, KeyError, ArgumentError => error
        row[:turn_pass] = false
        row[:error] = error.message
      end
    else
      current_state = apply(current_state, taught)
    end
    row[:state_after] = current_state
    row[:reference_after] = expected_state
    row
  end
  record = scene.merge("initial"=>initial_state, "turns"=>turns,
    "final_match"=>current_state == expected_state && turns.all? { |turn| turn.fetch(:turn_pass, true) })
  puts JSON.generate(record)
  STDOUT.flush
end
