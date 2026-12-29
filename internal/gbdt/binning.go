package gbdt

import (
	"slices"
	"sort"
)

const maxBins = 64

type binning struct {
	features int
	edges    [][]float32
	codes    []uint8
}

func (b *binning) row(i int32) []uint8 {
	start := int(i) * b.features
	return b.codes[start : start+b.features]
}

func newBinning(rows [][]float32) *binning {
	features := len(rows[0])
	b := &binning{features: features, edges: make([][]float32, features), codes: make([]uint8, features*len(rows))}
	values := make([]float32, len(rows))
	for feature := range features {
		for i, row := range rows {
			values[i] = row[feature]
		}
		edges := quantileEdges(values)
		for i, value := range values {
			b.codes[i*features+feature] = uint8(sort.Search(len(edges), func(j int) bool { return value <= edges[j] }))
		}
		b.edges[feature] = edges
	}
	return b
}

func quantileEdges(values []float32) []float32 {
	sorted := slices.Clone(values)
	slices.Sort(sorted)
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
