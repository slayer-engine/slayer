require 'json';require_relative 'action-state'
module HumanActionRequest
 def self.checked_source(value)
  validated=SequentialActionState.apply(value,'{}',{'kind'=>'no-op'})
  validated.each_with_object({}) { |(key,item),plain|plain[key]=item }
 end
 def self.build(raw,instruction)
  raise ArgumentError,'Expected a bounded UTF-8 request object' unless raw.is_a?(String) && raw.valid_encoding? && raw.bytesize.between?(2,8192)
  object=JSON.parse(raw,object_class:SequentialActionState::UniqueActionHash,max_nesting:4)
  raise ArgumentError,'Request needs exactly source and request' unless object.is_a?(Hash) && object.keys.sort==%w[request source]
  source=checked_source(object.fetch('source'));request=object.fetch('request')
  raise ArgumentError,'Expected plain request text, at most4096UTF-8bytes, without chat control tokens' unless request.is_a?(String) && request.bytesize.between?(1,4096) && !request.strip.empty? && !request.include?('<|')
  header=instruction.end_with?("\n") ? instruction : instruction+"\n"
  prompt="<|im_start|>system\n#{header}<|im_end|>\n<|im_start|>user\nCurrent controls: #{JSON.generate(source.sort.to_h)}\nBounds: #{JSON.generate(SequentialActionState::BOUNDS.sort.to_h)}\nRequest: #{request}<|im_end|>\n<|im_start|>assistant\n<think>\n\n</think>\n\n"
  {source:source,request:request,prompt:prompt}
 end
 def self.reply(record,source)
  source=checked_source(source)
  raise ArgumentError,'Incomplete or malformed native reply' unless record.is_a?(Hash) && record['completed']==true && record['text'].is_a?(String) && record['tokens'].is_a?(Array) && record['modelGeneratedTokens'].is_a?(Array)
  generated=record.fetch('modelGeneratedTokens');text=record.fetch('text');kind=record.fetch('completionKind')
  if kind=='task-head-noop'
   raise ArgumentError,'Invalid readout completion accounting' unless text=='{}' && generated.empty? && record['routedToNoop']==true
   return {action:{},proposed_controls:source,semantic_contract_verified:false}
  end
  raise ArgumentError,'Expected original model EOS' unless kind=='model-eos' && record['routedToNoop']==false && generated==record.fetch('tokens')
  action=JSON.parse(text,object_class:SequentialActionState::UniqueActionHash,max_nesting:4)
  raise ArgumentError,'Model action must be an object' unless action.is_a?(Hash)
  contract=action.empty? ? {'kind'=>'no-op'} : {'kind'=>'edit','field'=>action.fetch('field'),'operation'=>action.fetch('op'),'value'=>action.fetch('value')}
  proposed=SequentialActionState.apply(source,text,contract)
  {action:action,proposed_controls:proposed,semantic_contract_verified:false}
 end
end
