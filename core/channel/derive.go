package channel

import (
	"sort"
)

// FindClosestIDs 从 peerIDs 中选出与 selfID 异或距离最近的 k 个节点
// selfID: 自身节点 ID
// peerIDs: 候选节点 ID 列表
// k: 期望返回的节点数量（例如 64）
func FindClosestIDs(selfID []byte, peerIDs [][]byte, k int) [][]byte {
	if k <= 0 || len(peerIDs) == 0 {
		return nil
	}

	idLen := len(selfID)
	// 1. 过滤掉长度不合法的 ID，并复制切片避免修改外部传入的原始顺序
	validPeers := make([][]byte, 0, len(peerIDs))
	for _, id := range peerIDs {
		if len(id) == idLen {
			validPeers = append(validPeers, id)
		}
	}

	// 2. 按照与 selfID 的异或距离从小到大排序
	sort.Slice(validPeers, func(i, j int) bool {
		return compareXorDistance(selfID, validPeers[i], validPeers[j]) < 0
	})

	// 3. 截取前 k 个（如果总数不足 k，则返回全部）
	if len(validPeers) > k {
		return validPeers[:k]
	}
	return validPeers
}

// compareXorDistance 比较 dist(self, a) 与 dist(self, b) 的大小
// 返回值: -1 表示 a 更近, 1 表示 b 更近, 0 表示距离相等
func compareXorDistance(self, a, b []byte) int {
	for i := range self {
		distA := self[i] ^ a[i]
		distB := self[i] ^ b[i]
		if distA < distB {
			return -1
		}
		if distA > distB {
			return 1
		}
	}
	return 0
}