require 'json'
module SlayerTrainingEligibility
 def self.excluded?(path,root:)
  root=File.expand_path(root);absolute=File.expand_path(path,root)
  raise ArgumentError,'outside_archive' unless absolute==root || absolute.start_with?(root+'/')
  directory=File.directory?(absolute) ? absolute : File.dirname(absolute)
  loop do
   metadata=File.join(directory,'provenance.json')
   if File.file?(metadata)
    begin
     value=JSON.parse(File.read(metadata))
    rescue JSON::ParserError
     raise ArgumentError,'invalid_training_provenance'
    end
    raise ArgumentError,'invalid_training_provenance' unless value.is_a?(Hash)
    return true if value['training_eligible']==false
   end
   break if directory==root
   directory=File.dirname(directory)
  end
  false
 end
end
