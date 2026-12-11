import Foundation

func batchGroups(lengths: [Int], capacity: Int) throws -> [[Int]] {
    guard [1,2,4,8].contains(capacity), !lengths.isEmpty,
          lengths.allSatisfy({(1...1024).contains($0)}) else {
        throw NSError(domain: "batch-plan", code: 1, userInfo: [NSLocalizedDescriptionKey: "Invalid batch lengths or capacity"])
    }
    var buckets: [Int: [Int]] = [:]
    for (index,length) in lengths.enumerated() {buckets[length,default:[]].append(index)}
    var groups: [[Int]] = []
    for length in buckets.keys.sorted() {
        let indices = buckets[length]!
        for start in stride(from:0,to:indices.count,by:capacity) {
            let end = min(start+capacity,indices.count)
            groups.append(Array(indices[start..<end]))
        }
    }
    return groups
}
