package gbdt

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

func params() Params {
	return Params{Trees: 150, Depth: 3, LearningRate: 0.1, MinLeafSamples: 20, L2: 1, RowFraction: 0.8, FeatureFraction: 1, Seed: 7}
}

func interactionData(count int, seed uint64) ([][]float32, []float64) {
	random := rand.New(rand.NewPCG(seed, 1))
	rows, labels := make([][]float32, count), make([]float64, count)
	for i := range rows {
		rows[i] = []float32{random.Float32(), random.Float32(), random.Float32()}
		if (rows[i][0] > 0.5) == (rows[i][1] > 0.3) {
			labels[i] = 1
		}
	}
	return rows, labels
}

func train(rows [][]float32, labels []float64, options Params) (*Model, error) {
	data, err := NewData(rows)
	if err != nil {
		return nil, err
	}
	return Train(data, labels, options)
}

func TestLearnsInteractionOnUnseenRows(t *testing.T) {
	rows, labels := interactionData(4000, 1)
	model, err := train(rows, labels, params())
	if err != nil {
		t.Fatal(err)
	}
	unseen, want := interactionData(1000, 2)
	total := 0.0
	for i, prediction := range model.Predict(unseen) {
		total += (prediction - want[i]) * (prediction - want[i])
	}
	if mse := total / 1000; mse > 0.05 {
		t.Fatalf("mse = %v", mse)
	}
	if model.Gain[2] > model.Gain[0]/10 || model.Gain[2] > model.Gain[1]/10 {
		t.Fatalf("noise feature gained too much: %v", model.Gain)
	}
}

func TestSameSeedGivesSameModel(t *testing.T) {
	rows, labels := interactionData(500, 1)
	first, _ := train(rows, labels, params())
	second, _ := train(rows, labels, params())
	if !reflect.DeepEqual(first, second) {
		t.Fatal("training is not reproducible")
	}
}

func TestConstantFeaturesPredictMean(t *testing.T) {
	rows, labels := make([][]float32, 100), make([]float64, 100)
	for i := range rows {
		rows[i], labels[i] = []float32{1}, float64(i%2)
	}
	options := params()
	options.RowFraction = 1
	model, err := train(rows, labels, options)
	if err != nil || math.Abs(model.Predict([][]float32{{1}})[0]-0.5) > 1e-9 {
		t.Fatalf("%v %v", model, err)
	}
}

func TestRejectsBadInput(t *testing.T) {
	nan := float32(math.NaN())
	for name, rows := range map[string][][]float32{"empty": {}, "ragged": {{1, 2}, {1}}, "nan": {{1}, {nan}}} {
		if _, err := train(rows, make([]float64, len(rows)), params()); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := train([][]float32{{1}, {2}}, []float64{1}, params()); err == nil {
		t.Error("label count mismatch accepted")
	}
	bad := params()
	bad.RowFraction = 0
	if _, err := train([][]float32{{1}}, []float64{1}, bad); err == nil {
		t.Error("zero row fraction accepted")
	}
}
