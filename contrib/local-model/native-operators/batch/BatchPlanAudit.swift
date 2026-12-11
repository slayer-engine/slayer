import Foundation

@main struct BatchPlanAudit {
    static func main() throws {
        let lengths = [5, 3, 5, 3, 3]
        guard try batchGroups(lengths: lengths, capacity: 2) == [[1,3],[4],[0,2]],
              try batchGroups(lengths: lengths, capacity: 1) == [[1],[3],[4],[0],[2]] else {
            throw NSError(domain: "audit", code: 1, userInfo: [NSLocalizedDescriptionKey: "Stable complete grouping failed"])
        }
        for (values, capacity) in [([0],2),([1025],2),([],2),([3],3)] {
            var refused = false
            do { _ = try batchGroups(lengths: values, capacity: capacity) }
            catch { refused = true }
            guard refused else { fatalError("Invalid grouping accepted") }
        }
        for count in 1...96 {
            let values = (0..<count).map { 240 + ($0 % 7) }
            for capacity in [1,2,4,8] {
                let groups = try batchGroups(lengths: values, capacity: capacity)
                guard groups.flatMap({$0}).sorted() == Array(0..<count),
                      groups.allSatisfy({ !$0.isEmpty && $0.count <= capacity && Set($0.map {values[$0]}).count == 1 }) else {
                    fatalError("Lost, duplicated or mixed-length rows")
                }
            }
        }
        print("PASS: stable equal-length grouping, bounds and complete row preservation")
    }
}
