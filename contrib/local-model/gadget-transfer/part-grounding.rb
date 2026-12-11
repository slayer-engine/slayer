module GadgetPartGrounding
  module_function

  ID = '[a-z][a-z0-9-]{0,31}'.freeze
  BOUNDARY_LEFT = '(?<![A-Za-z0-9-])'.freeze
  BOUNDARY_RIGHT = '(?![A-Za-z0-9-])'.freeze
  ROLES = %w[part sample specimen piece].join('|').freeze
  MARKERS = %w[tag id named label labeled labelled].join('|').freeze

  def named(request, text)
    request.match?(/#{BOUNDARY_LEFT}#{Regexp.escape(text)}#{BOUNDARY_RIGHT}/)
  end

  def resolve(reported, template, request)
    return reported unless reported.is_a?(String) && template.is_a?(String)
    raise ArgumentError, 'Expected the original request to ground part IDs' unless request.is_a?(String)
    return reported if /\A#{ID}\z/.match?(reported) && named(request, reported)

    exact_template = "#{BOUNDARY_LEFT}#{Regexp.escape(template)}#{BOUNDARY_RIGHT}"
    leading = /#{BOUNDARY_LEFT}(#{ID})\s+(#{ROLES})\s+#{exact_template}/
    trailing = /#{exact_template}\s+(?:(?:#{ROLES})\s+)?(#{MARKERS})\s+(#{ID})#{BOUNDARY_RIGHT}/
    proposed = request.scan(leading).map do |name, role|
      name if reported == "#{name}-#{role}" || reported == "#{name} #{role}"
    end
    proposed.concat(request.scan(trailing).map do |marker, name|
      name if reported == "#{marker}-#{name}" || reported == "#{marker} #{name}"
    end)
    valid = proposed.compact.uniq
    valid.one? ? valid.first : reported
  end
end
