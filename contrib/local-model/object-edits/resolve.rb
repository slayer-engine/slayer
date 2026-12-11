require "json"

module ObjectEdit
  module_function

  def resolve(scene, action, objects)
    expected = %w[direction distance_m object_id]
    raise ArgumentError, "Unexpected move fields" unless action.is_a?(Hash) && action.keys.sort == expected
    direction = {"left" => -1, "right" => 1}.fetch(action.fetch("direction"))
    distance = action.fetch("distance_m")
    unless distance.is_a?(Numeric) && distance.finite? && distance > 0 && distance <= 2
      raise ArgumentError, "Move distance must be in (0, 2] metres"
    end
    entry = objects.fetch(action.fetch("object_id"))
    stage = scene.fetch("scene")
    camera = stage.fetch("cameras").fetch("front")
    eye = camera.fetch("location").fetch("at")
    aim = camera.fetch("orientation").fetch("look_at")
    # The fixture uses a fixed camera with world +Z up and world units in metres.
    dx, dy = (0..1).map { |i| aim[i] - eye[i] }
    length = Math.hypot(dx, dy)
    raise ArgumentError, "Camera has no horizontal direction" if length.zero?
    right = [dy / length, -dx / length, 0]

    location = stage.fetch("world").fetch(entry.fetch("kind")).fetch(entry.fetch("key")).fetch("middle")
    3.times { |i| location[i] += direction * distance * right[i] }
    scene
  end
end

if $PROGRAM_NAME == __FILE__
  original, objects, action = JSON.parse(STDIN.read)
  puts JSON.pretty_generate(ObjectEdit.resolve(original, action, objects))
end
