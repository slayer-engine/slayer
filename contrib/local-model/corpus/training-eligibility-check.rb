require 'json';require 'tmpdir';require 'fileutils';require_relative 'training-eligibility'
def check(value,message);raise 'FAIL: '+message unless value;end
Dir.mktmpdir('slayer-training-eligibility') do |root|
 ordinary=root+'/ordinary';held=root+'/held';child=held+'/child';bad=root+'/bad'
 [ordinary,child,bad].each{|p|FileUtils.mkdir_p(p)}
 check(!SlayerTrainingEligibility.excluded?(ordinary+'/image.png',root:root),'ordinary archive remains eligible')
 File.write(held+'/provenance.json',JSON.generate(training_eligible:false))
 check(SlayerTrainingEligibility.excluded?(held+'/image.png',root:root),'explicit heldout folder refuses')
 File.write(child+'/provenance.json',JSON.generate(training_eligible:true))
 check(SlayerTrainingEligibility.excluded?(child+'/image.png',root:root),'child true cannot override ancestor false')
 File.write(bad+'/provenance.json','{broken')
 refused=false;begin;SlayerTrainingEligibility.excluded?(bad+'/image.png',root:root);rescue ArgumentError=>e;refused=e.message=='invalid_training_provenance';end
 check(refused,'malformed provenance fails closed')
 refused=false;begin;SlayerTrainingEligibility.excluded?(root+'/../outside/image.png',root:root);rescue ArgumentError=>e;refused=e.message=='outside_archive';end
 check(refused,'archive namespace cannot be escaped')
end
puts 'PASS: ordinary, heldout, inherited deny, malformed metadata and archive boundary'
