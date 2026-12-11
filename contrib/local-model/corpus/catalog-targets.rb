# Read a prepared archive batch on stdin. Write a scene catalog and chat rows.
require "json"
require "digest"

def ordered(value)
  case value
  when Hash then value.keys.sort.to_h { |key| [key, ordered(value.fetch(key))] }
  when Array then value.map { |item| ordered(item) }
  else value
  end
end

def scene_id(scene)
  "scene-" + Digest::SHA256.hexdigest(JSON.generate(ordered(scene)))[0, 10]
end

def description(row, scene)
  family = row.fetch("family").split(":", 2).last
  set = scene["set"]
  return family unless set

  leaf = File.basename(set, ".*").tr("_-", " ")
  [family, leaf].uniq.join(" / ")
end

rows = JSON.parse(STDIN.read).fetch("examples")
raise ArgumentError, "Need at least two scene choices" if rows.length < 2
catalog = rows.to_h do |row|
  scene = row.fetch("target").fetch("scene")
  [scene_id(scene), {label:description(row, scene), scene:scene}]
end
training_ids = rows.select { |row| row["split"] == "train" }.map do |row|
  scene_id(row.fetch("target").fetch("scene"))
end.uniq
examples = rows.map do |row|
  job = row.fetch("target")
  id = scene_id(job.fetch("scene"))
  answer = job.reject { |key, _| key == "scene" }.merge("scene_id" => id)
  distractors = (training_ids.sort - [id]).reject { |key| catalog[key][:label] == catalog[id][:label] }
  offset = Digest::SHA256.hexdigest(row.fetch("id"))[0, 8].to_i(16)
  choice_ids = ([id] + distractors.rotate(offset).take(3)).sort
  options = choice_ids.to_h { |key| [key, catalog.fetch(key).fetch(:label)] }
  messages = row.fetch("messages").map(&:dup)
  messages[0]["content"] = "Return one Slayer job as JSON. Select a scene_id from the catalog. Keep any requested camera and film settings. Scene catalog: #{JSON.generate(options)}."
  messages[2]["content"] = JSON.generate(answer)
  row.merge("target"=>answer, "messages"=>messages)
end
puts JSON.generate(catalog: catalog, examples: examples)
