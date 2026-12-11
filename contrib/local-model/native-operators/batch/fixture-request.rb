module SlayerFixtureRequest
 def self.text(item)
  return item.fetch('request') if item['request'].is_a?(String)
  prompt=item.fetch('prompt')
  found=prompt.scan(/Request: (.*?)<\|im_end\|>/m)
  raise ArgumentError,'Fixture lacks one unambiguous request envelope' unless found.size==1 && !found.first.first.empty?
  found.first.first
 end
end
