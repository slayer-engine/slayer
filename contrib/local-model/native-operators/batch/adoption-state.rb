module SlayerBatchAdoptionState
 WITHDRAWN=['582a1a8fe9895155042b4e0fe0ded48224634b26e48a7fcefe8bd0656faef530'].freeze
 def self.ensure_available!(binary_sha256,capacity)
  valid=binary_sha256.is_a?(String) && binary_sha256.match?(/\A[0-9a-f]{64}\z/) && [1,2,4,8].include?(capacity)
  raise ArgumentError,'Invalid runtime identity or batch capacity' unless valid
  raise ArgumentError,'Batch adoption withdrawn: larger replay found seven serial-valid regressions' if capacity>1 && WITHDRAWN.include?(binary_sha256)
  true
 end
end
