require 'json';require_relative 'control-scene'
def check(value,message);raise 'FAIL: '+message unless value;end
scene=JSON.parse(File.read(ENV.fetch('MLX_RENDER_SCENE_TEMPLATE')));original=Marshal.load(Marshal.dump(scene))
controls={'hip_breadth_ratio'=>0.979,'shoulder_breadth_ratio'=>1.039}
mapped=SlayerControlScene.from_controls(scene,controls);expected=Marshal.load(Marshal.dump(scene))
expected.fetch('scene').fetch('recipes').fetch('specimen').fetch('human').fetch('proportions').merge!('hip-breadth'=>0.979,'shoulder-breadth'=>1.039)
check(mapped==expected,'only correct Slayer fields change');check(scene==original,'source remains unchanged');check(mapped.object_id!=scene.object_id,'independent scene copy')
[controls.merge('hip_breadth_ratio'=>1.13),controls.merge('hip_breadth_ratio'=>Float::NAN),controls.merge('extra'=>1),controls.reject{|k,v|k=='shoulder_breadth_ratio'}].each do |bad|
 refused=false;begin;SlayerControlScene.from_controls(scene,bad);rescue ArgumentError;refused=true;end
 check(refused,'invalid controls must refuse')
end
puts 'PASS: schema field mapping, protected state and bounds'
