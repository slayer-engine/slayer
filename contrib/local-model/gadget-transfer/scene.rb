require 'bigdecimal'
require 'json'
require 'open3'
require 'psych'

module GadgetScene
  class UniqueKeys < Hash
    def []=(key, value)
      raise JSON::ParserError, "Duplicate action key #{key}" if key?(key)
      super
    end
  end

  module_function

  def load_scene(validator, origin, bytes)
    output, error, status = Open3.capture3(validator, stdin_data: JSON.generate(origin: origin, scene: bytes))
    raise ArgumentError, "Slayer read rejected this scene: #{error.strip}" unless status.success?
    JSON.parse(output)
  end

  def document(bytes)
    Psych.safe_load(bytes)
  end

  def recipes(bytes)
    document(bytes).fetch('scene').fetch('recipes').transform_values do |recipe|
      recipe.fetch('gadget-assembly').fetch('component')
    end
  end

  def parse_action(reply)
    unless reply.values_at('completed', 'completionKind', 'routedToNoop') == [true, 'model-eos', false]
      raise ArgumentError, 'Expected a complete decoder answer'
    end
    raw = reply.fetch('text')
    raise ArgumentError, 'Expected a small JSON object' unless raw.bytesize.between?(2, 512)
    parsed = JSON.parse(raw, object_class: UniqueKeys, max_nesting: 3)
    raise ArgumentError, 'Expected a JSON object' unless parsed.is_a?(Hash)
    parsed
  end

  def bind_view(action, choices)
    return action unless %w[recipe view].include?(action['field'])

    unless action.keys.sort == %w[field op thing value] && action.values_at('field', 'op') == %w[view set]
      raise ArgumentError, 'Expected a view-label action'
    end
    matches = choices.keys.select { |id| choices.fetch(id) == action.fetch('value') }
    raise ArgumentError, 'View label must resolve to exactly one recipe' unless matches.size == 1
    action.transform_keys(&:to_s).merge('field' => 'recipe', 'value' => matches.first)
  end

  def bind_selector(action, choices)
    return action unless action['field'] == 'recipe'
    unless action.keys.sort == %w[field op thing value] && action.fetch('op') == 'set'
      raise ArgumentError, 'Expected one named recipe or view selector'
    end

  action.to_h.merge('value' => recipe_id(action.fetch('value'), choices))
end

def recipe_id(selector, choices)
  matches = choices.keys.select { |id| id == selector || choices.fetch(id) == selector }
  raise ArgumentError, 'Selector must resolve to one existing recipe' unless matches.size == 1
  matches.first
  end

  def destination(action, state, choices)
    unless action.keys.sort == %w[field op thing value]
      raise ArgumentError, 'Expected exactly thing, field, op and value'
    end
    name, field, op, value = action.values_at('thing', 'field', 'op', 'value')
    raise ArgumentError, 'Unknown exhibit' unless state.key?(name)
    if field == 'recipe'
      raise ArgumentError, 'Expected set and an existing recipe ID' unless op == 'set' && choices.key?(value)
      return value
    end
    unless %w[east north].include?(field) && %w[set add].include?(op) &&
           value.is_a?(Numeric) && value.finite?
      raise ArgumentError, 'Expected a finite coordinate and supported operation'
    end
    desired = BigDecimal(value.to_s)
    desired += BigDecimal(state.fetch(name).fetch(field).to_s) if op == 'add'
    raise ArgumentError, 'Move exceeds the one-unit pilot bound' if (desired - BigDecimal(state.fetch(name).fetch(field).to_s)).abs > 1
    desired
  end

  def place(action, bytes, state, choices)
    raise ArgumentError, 'Expected exactly op, thing, recipe, east and north' unless action.keys.sort == %w[east north op recipe thing]
    name, selector, east, north = action.values_at('thing', 'recipe', 'east', 'north')
    unless name.is_a?(String) && name.match?(/\A[a-z][a-z0-9-]{0,31}\z/) && !state.key?(name)
      raise ArgumentError, 'Expected a new exhibit ID'
    end
    unless [east, north].all? { |coordinate| coordinate.is_a?(Numeric) && coordinate.finite? && coordinate.abs <= 32 }
      raise ArgumentError, 'Coordinates outside the authoring fixture'
    end
    recipe = recipe_id(selector, choices)
    prior = document(bytes)
    rows = prior.fetch('scene').fetch('set').fetch('things')
    raise ArgumentError, 'Exhibit already exists' if rows.key?(name)
    block = /^    things:\n(?:      [a-z][a-z0-9-]*: \{[^\n]+\}\n)+/
    raise ArgumentError, 'Expected one inline exhibit list' unless bytes.scan(block).size == 1
    line = "      #{name}: {recipe: #{recipe}, seed: 1, complexity: quick, east: #{BigDecimal(east.to_s).to_s('F')}, north: #{BigDecimal(north.to_s).to_s('F')}}\n"
    changed = bytes.sub(block) { |stanzas| stanzas + line }
    placement = {'recipe' => recipe, 'east' => east, 'north' => north}
    rows[name] = placement.merge('seed' => 1, 'complexity' => 'quick')
    raise ArgumentError, 'Placement modified protected scene structure' unless document(changed) == prior
    [changed, state.merge(name => placement)]
  end

  def apply(action, bytes, state, choices)
    return [bytes, state] if action.empty?
    return place(action, bytes, state, choices) if action['op'] == 'place'

    name, field = action.values_at('thing', 'field')
    value = destination(action, state, choices)
    scalar = value.is_a?(BigDecimal) ? value.to_s('F') : value
    entry = /^      #{Regexp.escape(name)}: \{[^\n]+\}$/
    key = /([\{,]#{field == 'recipe' ? '\\s*' : '\\s+'}#{Regexp.escape(field)}: )[^,}]+/
    raise ArgumentError, 'Expected one existing inline exhibit stanza' unless bytes.scan(entry).size == 1
    changed = bytes.sub(entry) do |line|
      raise ArgumentError, 'Expected one explicitly authored field' unless line.scan(key).size == 1
      line.sub(key) { "#{$1}#{scalar}" }
    end
    expected = document(bytes)
    next_state = state.transform_values(&:dup)
    typed = value.is_a?(BigDecimal) ? value.to_f : value
    expected.fetch('scene').fetch('set').fetch('things').fetch(name)[field] = typed
    next_state.fetch(name)[field] = typed
    raise ArgumentError, 'Edit changed protected scene structure' unless document(changed) == expected
    [changed, next_state]
  end
end
