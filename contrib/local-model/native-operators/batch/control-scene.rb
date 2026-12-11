module SlayerControlScene
 BOUNDS={'hip_breadth_ratio'=>[0.94,1.12],'shoulder_breadth_ratio'=>[0.91,1.10]}.freeze
 FIELDS={'hip_breadth_ratio'=>'hip-breadth','shoulder_breadth_ratio'=>'shoulder-breadth'}.freeze
 def self.from_controls(scene,controls)
  valid=controls.is_a?(Hash) && controls.keys.sort==BOUNDS.keys.sort && controls.all?{|key,value|value.is_a?(Numeric) && value.finite? && value.between?(*BOUNDS.fetch(key))}
  raise ArgumentError,'Invalid actual human controls' unless valid
  result=Marshal.load(Marshal.dump(scene))
  proportions=result.fetch('scene').fetch('recipes').fetch('specimen').fetch('human').fetch('proportions')
  raise ArgumentError,'Missing source human proportion' unless FIELDS.values.all?{|key|proportions.key?(key)}
  FIELDS.each{|key,target|proportions[target]=controls.fetch(key)}
  result
 rescue KeyError,TypeError=>e
  raise ArgumentError,'Invalid authored source human scene: '+e.message
 end
end
