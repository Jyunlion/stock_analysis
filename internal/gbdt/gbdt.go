package gbdt

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

type Params struct {
	Trees           int
	Depth           int
	LearningRate    float64
	MinLeafSamples  int
	L2              float64
	RowFraction     float64
	FeatureFraction float64
	Seed            uint64
}

type Node struct {
	Feature   int
	Threshold float32
	Left      int
	Right     int
	Value     float64
}

type Tree struct{ Nodes []Node }

type Model struct {
	Features int
	Base     float64
	Trees    []Tree
	Gain     []float64
}

func (t Tree) predict(row []float32) float64 {
	at := 0
	for t.Nodes[at].Left > 0 {
		if row[t.Nodes[at].Feature] <= t.Nodes[at].Threshold {
			at = t.Nodes[at].Left
		} else {
			at = t.Nodes[at].Right
		}
	}
	return t.Nodes[at].Value
}

func (m *Model) Predict(row []float32) float64 {
	total := m.Base
	for _, tree := range m.Trees {
		total += tree.predict(row)
	}
	return total
}

type trainer struct {
	params    Params
	bins      *binning
	residuals []float64
	gain      []float64
	random    *rand.Rand
}

func Train(rows [][]float32, labels []float64, params Params) (*Model, error) {
	if err := validate(rows, labels, params); err != nil {
		return nil, err
	}
	features := len(rows[0])
	base := 0.0
	for _, label := range labels {
		base += label
	}
	base /= float64(len(labels))
	t := &trainer{
		params: params, bins: newBinning(rows), residuals: make([]float64, len(labels)),
		gain: make([]float64, features), random: rand.New(rand.NewPCG(params.Seed, 0)),
	}
	for i, label := range labels {
		t.residuals[i] = label - base
	}
	model := &Model{Features: features, Base: base, Gain: t.gain}
	for range params.Trees {
		tree := t.grow(t.sampleRows(), t.sampleFeatures(features))
		for i, row := range rows {
			t.residuals[i] -= tree.predict(row)
		}
		model.Trees = append(model.Trees, tree)
	}
	return model, nil
}

func validate(rows [][]float32, labels []float64, params Params) error {
	if len(rows) == 0 || len(rows) != len(labels) {
		return fmt.Errorf("got %d rows and %d labels", len(rows), len(labels))
	}
	for i, row := range rows {
		if len(row) == 0 || len(row) != len(rows[0]) {
			return fmt.Errorf("row %d has %d features, want %d", i, len(row), len(rows[0]))
		}
		for _, value := range row {
			if value != value {
				return fmt.Errorf("row %d contains NaN", i)
			}
		}
	}
	if params.Trees < 1 || params.Depth < 1 || params.MinLeafSamples < 1 || params.LearningRate <= 0 || params.L2 < 0 {
		return errors.New("invalid tree parameters")
	}
	if params.RowFraction <= 0 || params.RowFraction > 1 || params.FeatureFraction <= 0 || params.FeatureFraction > 1 {
		return errors.New("fractions must be in (0, 1]")
	}
	return nil
}

func (t *trainer) sampleRows() []int32 {
	picked := make([]int32, 0, len(t.residuals))
	for i := range t.residuals {
		if t.params.RowFraction == 1 || t.random.Float64() < t.params.RowFraction {
			picked = append(picked, int32(i))
		}
	}
	return picked
}

func (t *trainer) sampleFeatures(count int) []int {
	keep := max(1, int(float64(count)*t.params.FeatureFraction+0.5))
	return t.random.Perm(count)[:keep]
}

func (t *trainer) grow(rows []int32, features []int) Tree {
	tree := Tree{}
	t.addNode(&tree, rows, features, t.histogramsFor(rows, features, 0), 0)
	return tree
}

type histogram struct {
	sums   [maxBins]float64
	counts [maxBins]int
}

func (t *trainer) histogramsFor(rows []int32, features []int, depth int) []histogram {
	if !t.splittable(rows, depth) {
		return nil
	}
	histograms := make([]histogram, len(features))
	for i, feature := range features {
		h, codes := &histograms[i], t.bins.codes[feature]
		for _, row := range rows {
			code := codes[row]
			h.sums[code] += t.residuals[row]
			h.counts[code]++
		}
	}
	return histograms
}

func (t *trainer) splittable(rows []int32, depth int) bool {
	return depth < t.params.Depth && len(rows) >= 2*t.params.MinLeafSamples
}

func (t *trainer) childHistograms(parent []histogram, left, right []int32, features []int, depth int) (leftHistograms, rightHistograms []histogram) {
	small, large := left, right
	if len(left) > len(right) {
		small, large = right, left
	}
	if !t.splittable(large, depth) {
		return nil, nil
	}
	smallHistograms := t.histogramsFor(small, features, depth)
	if smallHistograms == nil {
		if len(left) > len(right) {
			return t.histogramsFor(large, features, depth), nil
		}
		return nil, t.histogramsFor(large, features, depth)
	}
	largeHistograms := parent
	for i := range largeHistograms {
		for bin := range maxBins {
			largeHistograms[i].sums[bin] -= smallHistograms[i].sums[bin]
			largeHistograms[i].counts[bin] -= smallHistograms[i].counts[bin]
		}
	}
	if len(left) > len(right) {
		return largeHistograms, smallHistograms
	}
	return smallHistograms, largeHistograms
}

func (t *trainer) addNode(tree *Tree, rows []int32, features []int, histograms []histogram, depth int) int {
	sum := 0.0
	for _, row := range rows {
		sum += t.residuals[row]
	}
	index := len(tree.Nodes)
	tree.Nodes = append(tree.Nodes, Node{Value: t.params.LearningRate * sum / (float64(len(rows)) + t.params.L2)})
	if histograms == nil {
		return index
	}
	best := t.bestSplit(histograms, features, len(rows), sum)
	if best.gain <= 1e-12 {
		return index
	}
	t.gain[best.feature] += best.gain
	left, right := t.partition(rows, best)
	leftHistograms, rightHistograms := t.childHistograms(histograms, left, right, features, depth+1)
	leftIndex := t.addNode(tree, left, features, leftHistograms, depth+1)
	rightIndex := t.addNode(tree, right, features, rightHistograms, depth+1)
	tree.Nodes[index] = Node{Feature: best.feature, Threshold: t.bins.edges[best.feature][best.bin], Left: leftIndex, Right: rightIndex}
	return index
}

type split struct {
	feature int
	bin     int
	gain    float64
}

func (t *trainer) bestSplit(histograms []histogram, features []int, count int, sum float64) split {
	best := split{}
	for i, feature := range features {
		if candidate := t.scan(&histograms[i], feature, count, sum); candidate.gain > best.gain {
			best = candidate
		}
	}
	return best
}

func (t *trainer) scan(h *histogram, feature, count int, sum float64) split {
	best := split{feature: feature}
	parent := sum * sum / (float64(count) + t.params.L2)
	leftSum, leftCount := 0.0, 0
	for bin := range len(t.bins.edges[feature]) {
		leftSum += h.sums[bin]
		leftCount += h.counts[bin]
		rightCount := count - leftCount
		if leftCount < t.params.MinLeafSamples || rightCount < t.params.MinLeafSamples {
			continue
		}
		rightSum := sum - leftSum
		gain := leftSum*leftSum/(float64(leftCount)+t.params.L2) + rightSum*rightSum/(float64(rightCount)+t.params.L2) - parent
		if gain > best.gain {
			best.bin, best.gain = bin, gain
		}
	}
	return best
}

func (t *trainer) partition(rows []int32, at split) (left, right []int32) {
	codes := t.bins.codes[at.feature]
	for _, row := range rows {
		if int(codes[row]) <= at.bin {
			left = append(left, row)
		} else {
			right = append(right, row)
		}
	}
	return left, right
}
