# Run from the render archive root. Emit candidates for PNGs in frames/*.
require "date"
require "json"
require "yaml"
require_relative 'training-eligibility'

def recipe(file)
  document = YAML.safe_load(File.read(file), permitted_classes: [Date, Time], aliases: true)
  return unless document.is_a?(Hash)

  picture = document.dig("outputs", "picture") if document["outputs"].is_a?(Hash)
  return unless picture.is_a?(String) ||
                document["scene"].is_a?(Hash) ||
                document["shots"].is_a?(Array)

  {path: file, picture: picture}
rescue Psych::Exception, ArgumentError
  nil
end

def declared_image(recipe, folder)
  return unless recipe[:picture]

  File.expand_path(recipe[:picture], File.expand_path(folder))
end

root = File.expand_path(".")
abort "Run from the render archive root, which contains frames/" unless Dir.exist?("frames")
Dir.glob("frames/*").sort.each do |folder|
  next unless File.directory?(folder) && !File.symlink?(folder)

  files = Dir.children(folder).sort.map { |name| File.join(folder, name) }
  files.select! { |file| File.file?(file) && !File.symlink?(file) && File.size?(file) }
  images = files.select do |file|
    File.extname(file).downcase == ".png" && !File.basename(file).start_with?("icon-")
  end
  next if images.empty?
  begin
    excluded=SlayerTrainingEligibility.excluded?(folder,root:root)
    reason='training_eligible_false'
  rescue ArgumentError=>error
    excluded=true;reason=error.message
  end
  if excluded
    images.each{|image|puts JSON.generate(image:image,status:'training_excluded',recipes:[],reason:reason)}
    next
  end

  recipes = files.select { |file| %w[.yaml .yml].include?(File.extname(file).downcase) }
                .map { |file| recipe(file) }.compact
  images.each do |image|
    exact = recipes.select { |entry| declared_image(entry, folder) == File.join(root, image) }
    same_stem = recipes.select do |entry|
      File.basename(entry.fetch(:path), ".*") == File.basename(image, ".*")
    end
    state, matches =
      if !exact.empty?
        ["declared_output", exact]
      elsif !same_stem.empty?
        ["matching_basename", same_stem]
      elsif images.length == 1 && recipes.length == 1
        ["single_adjacent_recipe", recipes]
      elsif recipes.empty?
        ["no_adjacent_recipe", []]
      else
        ["ambiguous", recipes]
      end
    puts JSON.generate(image: image, status: state, recipes: matches.map { |entry| entry[:path] })
  end
end
