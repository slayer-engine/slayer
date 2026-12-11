require 'json'
require 'bigdecimal'
module SequentialActionState
 CONTRACT_VERSION='target-state-v2-satisfied-noop'.freeze
 BOUNDS={'hip_breadth_ratio'=>[0.94,1.12],'shoulder_breadth_ratio'=>[0.91,1.10]}.freeze
 class UniqueActionHash < Hash
  def []=(key,value)
   raise JSON::ParserError,'Duplicate action key' if key?(key)
   super
  end
 end
 def self.decimal(current,value,op)
  left=BigDecimal(current.to_s);right=BigDecimal(value.to_s)
  case op
  when 'set';right
  when 'add';left+right
  when 'multiply';left*right
  else;raise ArgumentError,'Unsupported action operation'
  end
 end
 def self.apply(source,raw,contract)
  raise ArgumentError,'Invalid current controls' unless source.is_a?(Hash) && source.keys.sort==BOUNDS.keys.sort && source.all? { |k,v|v.is_a?(Numeric) && v.finite? && v.between?(*BOUNDS.fetch(k)) }
  raise ArgumentError,'Invalid action response' unless raw.is_a?(String) && raw.bytesize.between?(2,8192)
  object=JSON.parse(raw,object_class:UniqueActionHash,max_nesting:16)
  raise ArgumentError,'Action must be one JSON object' unless object.is_a?(Hash)
  result=source.dup
  if contract.fetch('kind')=='no-op'
   raise ArgumentError,'No-op query changed a control' unless object.empty?
   return result
  end
  raise ArgumentError,'Unknown turn contract' unless contract.fetch('kind')=='edit'
  # User-approved target-state semantics: no change is valid only at the exact target.
  if object.empty?
   field=contract.fetch('field')
   raise ArgumentError,'Unsupported satisfied-target field' unless source.key?(field)
   target=decimal(source.fetch(field),contract.fetch('value'),contract.fetch('operation'))
   raise ArgumentError,'Empty action leaves requested target unsatisfied' unless target==BigDecimal(source.fetch(field).to_s)
   return result
  end
  raise ArgumentError,'Action needs exactly field, op and value' unless object.keys.sort==%w[field op value]
  field=object.fetch('field');value=object.fetch('value');op=object.fetch('op')
  raise ArgumentError,'Unsupported field or numeric value' unless field==contract.fetch('field') && source.key?(field) && value.is_a?(Numeric) && value.finite?
  resolved=decimal(source.fetch(field),value,op)
  target=decimal(source.fetch(field),contract.fetch('value'),contract.fetch('operation'))
  raise ArgumentError,'Action did not reach exact requested target' unless resolved==target
  next_value=resolved.to_f
  raise ArgumentError,'Action outside supported bounds' unless next_value.finite? && next_value.between?(*BOUNDS.fetch(field))
  result[field]=next_value
  result
 end
end
