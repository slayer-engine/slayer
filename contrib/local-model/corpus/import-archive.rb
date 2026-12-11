# Run from the render archive root. Read discovery records on stdin.
require "date"
require "json"
require "yaml"
require "digest"
require "zlib"
require_relative 'training-eligibility'

class ArchiveImport
  ROOT = File.expand_path(".")
  REPO = File.expand_path("../../..", __dir__)
  JOB_KEYS = %w[scene camera film renderer print shortcuts take at].freeze

  def self.load_yaml(file)
    YAML.safe_load(File.read(file), permitted_classes: [Date, Time], aliases: false)
  end

  def self.set_reference(path, recipe)
    absolute = File.expand_path(path, File.dirname(File.join(ROOT, recipe)))
    [[ROOT, "archive"], [REPO, "slayer"]].each do |root, namespace|
      if absolute.start_with?(root + "/") && File.file?(absolute)
        return ["#{namespace}/#{absolute.delete_prefix(root + "/")}", absolute]
      end
    end
    # Historical jobs can refer to a temporary checkout of a published set.
    relative = path[%r{(?:^|/)((?:doc/examples|sets)/[^\\]+[.]ya?ml)$}, 1]
    published = relative && File.expand_path(relative, REPO)
    if published && published.start_with?(REPO + "/") && File.file?(published)
      raise ArgumentError, "historical_checkout_needs_replay"
    end
    raise ArgumentError, "missing_local_set"
  end

  def self.portable?(value)
    case value
    when Hash then value.all? { |key, item| key.is_a?(String) && portable?(item) }
    when Array then value.all? { |item| portable?(item) }
    when String then !value.match?(%r{\A(?:/|~[\x2f]|file:|\$|[A-Za-z]:[\\/])})
    when Numeric, TrueClass, FalseClass, NilClass then true
    else false
    end
  end

  def self.label(value)
    value.to_s.tr("_-", " ").gsub(/[[:space:]]+/, " ").strip
  end

  def self.ordered(value)
    case value
    when Hash then value.keys.sort.to_h { |key| [key, ordered(value[key])] }
    when Array then value.map { |item| ordered(item) }
    else value
    end
  end

  def self.build(row, recipe)
    document = load_yaml(File.join(ROOT, recipe))
    scene = document["scene"] if document.is_a?(Hash)
    raise ArgumentError, "unsupported_job" unless scene.is_a?(Hash)
    target = document.select { |key, _| JOB_KEYS.include?(key) }
    if scene["set"].is_a?(String)
      key, local_file = set_reference(scene.fetch("set"), recipe)
      raise ArgumentError, 'training_excluded' if local_file.start_with?(ROOT+'/') && SlayerTrainingEligibility.excluded?(local_file,root:ROOT)
      source = load_yaml(local_file)
      name = source.dig("scene", "name") if source.is_a?(Hash) && source["scene"].is_a?(Hash)
      subject = label(name || File.basename(local_file, ".*"))
      family = "set:" + subject.downcase
      target["scene"] = scene.merge("set" => key)
    elsif scene["named"].is_a?(String)
      stage = scene.dig("with", "stage", "kind") if scene["with"].is_a?(Hash) &&
                                                  scene["with"]["stage"].is_a?(Hash)
      subject = label([scene["named"], stage].compact.join(" "))
      family = "named:" + subject.downcase
    else
      raise ArgumentError, "unsupported_job"
    end
    raise ArgumentError, "nonportable_job" unless portable?(target)

    stage = scene.dig("with", "stage") if scene["with"].is_a?(Hash)
    camera = target.dig("camera", "name") if target["camera"].is_a?(Hash)
    film = target["film"]
    description = "Render a still of #{subject}"
    description += " from the #{label(camera)} camera" if camera
    if film.is_a?(Hash) && film["width"] && film["height"]
      description += " at #{film['width']} by #{film['height']} pixels"
    end
    if stage.is_a?(Hash) && stage["eye"].is_a?(Array) && stage["look"].is_a?(Array)
      description += " with the eye at #{stage['eye'].join(', ')} looking at #{stage['look'].join(', ')}"
    end
    if film.is_a?(Hash)
      description += " with #{film['rays']} rays along each pixel side" if film["rays"]
      description += " at exposure #{film['exposure']}" if film["exposure"]
    end
    split = case Zlib.crc32(family) % 10
            when 0 then "test"
            when 1 then "valid"
            else "train"
            end
    id = Digest::SHA256.hexdigest(JSON.generate(ordered(target)))[0, 16]
    {
      id: id, family: family, split: split, target: target,
      reference: row.fetch("image"), source_recipe: recipe,
      prompt_origin: "job_metadata",
      messages: [
        {role: "system", content: "Return one structured Slayer job. Scene references are relative to the named archive or Slayer root. The runner controls outputs."},
        {role: "user", content: description + "."},
        {role: "assistant", content: JSON.generate(target)}
      ]
    }
  end

  def self.process(row)
    return row.merge('disposition'=>'training_excluded') if row['status']=='training_excluded' || SlayerTrainingEligibility.excluded?(row.fetch('image'),root:ROOT) || row.fetch('recipes').any?{|p|SlayerTrainingEligibility.excluded?(p,root:ROOT)}
    image_status = row.fetch("status")
    unless image_status == "declared_output" && row.fetch("recipes").length == 1
      return row.merge("disposition" => "needs_pair_verification")
    end

    row.merge("disposition" => "exported", "example" => build(row, row["recipes"].first))
  rescue Psych::Exception, SystemCallError
    row.merge("disposition" => "parse_or_read_error")
  rescue ArgumentError => error
    row.merge("disposition" => error.message)
  end
end

abort "Run from the render archive root, which contains frames/" unless Dir.exist?("frames")
STDIN.each_line do |line|
  puts JSON.generate(ArchiveImport.process(JSON.parse(line)))
end
