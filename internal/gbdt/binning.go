package gbdt

import "sort"

const maxBins = 64

type binning struct {
	edges [][]float32
	codes [][]uint8
}

func newBinning(rows [][]float32) *binning {
	features := len(rows[0])
	b := &binning{edges: make([][]float32, features), codes: make([][]uint8, features)}
	for feature := range features {
		values := make([]float32, len(rows))
		for i, row := range rows {
			values[i] = row[feature]
		}
		edges := quantileEdges(values)
		codes := make([]uint8, len(rows))
		for i, row := range rows {
			codes[i] = uint8(sort.Search(len(edges), func(j int) bool { return row[feature] <= edges[j] }))
		}
		b.edges[feature], b.codes[feature] = edges, codes
	}
	return b
}

func quantileEdges(values []float32) []float32 {
	sorted := append([]float32(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	largest := sorted[len(sorted)-1]
	var edges []float32
	for bin := 1; bin < maxBins; bin++ {
		edge := sorted[bin*(len(sorted)-1)/maxBins]
		if edge < largest && (len(edges) == 0 || edge > edges[len(edges)-1]) {
			edges = append(edges, edge)
		}
	}
	return edges
}
