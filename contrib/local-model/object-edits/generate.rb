require "json"
require_relative "resolve"

FAMILIES = [
  ["instrument-bench", "train", [0,-10,1], "spheres", "red sensor", "blue beacon"],
  ["survey-yard",      "train", [8,-8,1],  "boxes",   "red marker", "blue crate"],
  ["sample-room",      "train", [-8,-8,2], "spheres", "red sample", "blue probe"],
  ["courtyard",        "valid", [9,0,2],   "boxes",   "red cabinet", "blue kiosk"],
  ["relay-stage",      "test",  [-9,0,1],  "spheres", "red relay", "blue repeater"],
  ["harbour-stage",    "test",  [8,8,2],   "boxes",   "red buoy", "blue locker"]
].freeze

FORMS = [
  "Move the %s %s metres to the %s in the shot.",
  "Shift the %s by %s m toward screen %s. Keep the camera fixed.",
  "In this view, put the %s %s metres farther %s. Leave everything else alone.",
  "Nudge the %s %s m to the %s as seen by the camera."
].freeze

def geometry(kind, material, point)
  shape = {material:material, middle:point, source:"eye"}
  kind == "boxes" ? shape.merge(size:[1.3, 1.3, 1.3]) : shape.merge(radius:0.65)
end

def fixture(family, eye, kind, tags)
  dx, dy = -eye[0], -eye[1]
  length = Math.hypot(dx, dy)
  side = [dy / length, -dx / length]
  points = [-1.75, 1.75].map { |x| [side[0] * x, side[1] * x, 1] }
  {
    "$schema": "https://github.com/janearc/slayer/schemas/ecosystem-v2.json",
    scene: {
      name: family, film: {width:320,height:192,rays:1,wide:55},
      cameras:{front:{location:{at:eye},orientation:{look_at:[0,0,1]}}},
      world: {
        materials:{
          red:{glow:{srgb_linear:[1.2,0.02,0.02]},source:"eye"},
          blue:{glow:{srgb_linear:[0.02,0.04,1.2]},source:"eye"}
        },
        sky:{
          horizon:{srgb_linear:[0.03,0.03,0.03]},zenith:{srgb_linear:[0.03,0.03,0.03]},
          ground:{srgb_linear:[0.03,0.03,0.03]},source:"eye"
        },
        kind => tags.zip(%w[red blue], points).to_h { |name, paint, point| [name, geometry(kind, paint, point)] }
      }
    }
  }
end

FAMILIES.each do |family, split, eye, kind, red, blue|
  tags = [red, blue]
  scene = JSON.parse(JSON.generate(fixture(family, eye, kind, tags)))
  entries = %w[instrument-bench sample-room harbour-stage].include?(family) ? tags.reverse : tags
  objects = entries.each_with_index.to_h { |label, index| ["O#{index + 1}", {"label"=>label,"key"=>label,"kind"=>kind}] }
  %w[O1 O2].each do |id|
    %w[left right].each do |direction|
      distances = split == "train" ? [0.5, 1, 1.5, 2] : [0.75, 1.25]
      distances.each_with_index do |distance, index|
        action = {"object_id"=>id,"direction"=>direction,"distance_m"=>distance}
        catalogue = objects.to_h { |key, spec| [key, spec.fetch("label")] }
        prompt = format(FORMS[(index + id[-1].to_i) % FORMS.length],
          catalogue.fetch(id), distance, direction)
        if split == "test"
          prompt = "Can you slide the #{catalogue.fetch(id)} toward the #{direction} of the image by #{distance} metres?"
        end
        messages = [
          {role:"system",content:"Return one Slayer object move as JSON with object_id, direction (left or right), and distance_m. Camera and other objects stay fixed. Scene #{family}. Object catalog #{JSON.generate(catalogue)}."},
          {role:"user",content:prompt},
          {role:"assistant",content:JSON.generate(action)}
        ]
        expected = ObjectEdit.resolve(JSON.parse(JSON.generate(scene)), action, objects)
        puts JSON.generate(id:[family,id,direction,distance].join("-"),family:family,
          split:split,scene:scene,objects:objects,expected:expected,action:action,messages:messages)
      end
    end
  end
end
