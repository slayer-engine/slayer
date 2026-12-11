module GadgetCoordinates
  module_function

  # Keep occurrences separate, including repeated values. Numeric candidate
  # labels refer to spans in this request and have no meaning on another turn.
  DECIMAL = /(?<![[:alnum:]_.+\-−])(?:(minus|negative|plus)[ \t]+)?([+\-−]?\d+(?:\.\d+)?)(?!(?:[[:alnum:]_+\-−]|\.\d))/i.freeze

  def literals(request)
    request.scan(DECIMAL).each_with_index.to_h do |(word, written), index|
      decimal = written.tr('−', '-')
      if word
        raise ArgumentError, 'Conflicting signs in a coordinate' if decimal.start_with?('-', '+')
        decimal = "-#{decimal}" if %w[minus negative].include?(word.downcase)
      end
      ["n#{index + 1}", decimal]
    end
  end

  def resolve(action, request)
    return action unless action['op'] == 'place'
    available = literals(request)
    converted = {}
    %w[east north].each do |axis|
      label = action[axis]
      unless label.is_a?(String) && available.key?(label)
        raise ArgumentError, 'Coordinate must reference a literal in this request'
      end
      number = BigDecimal(available.fetch(label))
      raise ArgumentError, 'Coordinate literal outside the authoring fixture' if number.abs > 32
      converted[axis] = number.to_f
    end
    action.to_h.merge(converted)
  end
end
