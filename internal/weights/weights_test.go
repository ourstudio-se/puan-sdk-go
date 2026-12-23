package weights

import (
	"math"
	"testing"

	"github.com/go-faker/faker/v4/pkg/options"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ourstudio-se/puan-sdk-go/internal/fake"
)

func Test_concat_noSharedVariables(t *testing.T) {
	w1 := Weights{
		"x": 1,
		"y": 2,
	}

	w2 := Weights{
		"z": 3,
	}

	expected := Weights{
		"x": 1,
		"y": 2,
		"z": 3,
	}

	actual := w1.concat(w2)
	assert.Equal(t, expected, actual)
}

func Test_concat_withSharedVariables(t *testing.T) {
	w1 := Weights{
		"x": 1,
		"y": 2,
	}

	w2 := Weights{
		"x": 3,
	}

	expected := Weights{
		"x": 3,
		"y": 2,
	}

	actual := w1.concat(w2)
	assert.Equal(t, expected, actual)
}

func Test_weights_sum(t *testing.T) {
	w := Weights{
		"x": 1,
		"y": 2,
		"z": -4,
	}

	actual := w.sum()
	expected := -1
	assert.Equal(t, expected, actual)
}

func Test_Weights_maxObjectiveValue_positiveWeightsLarger(t *testing.T) {
	weights := Weights{
		"a": 2,
		"b": 3,
		"c": -1,
	}

	got, err := weights.maxObjectiveValue()

	require.NoError(t, err)
	assert.Equal(t, 5, got)
}

func Test_Weights_maxObjectiveValue_negativeWeightsLarger(t *testing.T) {
	weights := Weights{
		"a": -2,
		"b": -4,
		"c": 3,
	}

	got, err := weights.maxObjectiveValue()

	require.NoError(t, err)
	assert.Equal(t, 6, got)
}

func Test_calculatedNotSelectedWeights_shouldReturnWeights(t *testing.T) {
	notSelectedVariables := []string{"x", "y", "z"}
	actual := calculatedNotSelectedWeights(notSelectedVariables)
	expected := Weights{
		"x": -2,
		"y": -2,
		"z": -2,
	}

	assert.Equal(t, expected, actual)
}

func Test_calculatedNotSelectedWeights_givenNoVariables_shouldReturnEmptyWeights(t *testing.T) {
	var notSelectedVariables []string
	actual := calculatedNotSelectedWeights(notSelectedVariables)
	expected := Weights{}

	assert.Equal(t, expected, actual)
}

func Test_calculatePreferredWeights_shouldReturnPreferredWeights(t *testing.T) {
	preferredIDs := []string{"x", "y", "z"}
	notSelectedSum := -10

	actual := calculatePreferredWeights(preferredIDs, notSelectedSum)
	expected := Weights{
		"x": -9,
		"y": -9,
		"z": -9,
	}

	assert.Equal(t, expected, actual)
}

func Test_calculatePreferredWeights_givenNoPreferredIDs_shouldReturnEmptyWeights(t *testing.T) {
	notSelectedSum := 0
	actual := calculatePreferredWeights(nil, notSelectedSum)
	expected := Weights{}

	assert.Equal(t, expected, actual)
}

func Test_calculateSelectedWeights_oneSelected_shouldReturnWeights(t *testing.T) {
	selections := Selections{
		{
			id:     "a",
			action: ADD,
		},
	}
	notSelectedSum := -2
	preferredWeightsSum := -1

	actual, err := calculateSelectedWeights(selections, notSelectedSum, preferredWeightsSum, 0)

	assert.NoError(t, err)
	expected := Weights{
		"a": 4,
	}
	assert.Equal(t, expected, actual)
}

func Test_calculateSelectedWeights_twoSelected_shouldReturnWeights(t *testing.T) {
	selections := Selections{
		{
			id:     "a",
			action: ADD,
		},
		{
			id:     "b",
			action: ADD,
		},
	}
	notSelectedSum := -4
	preferredWeightsSum := -2

	actual, err := calculateSelectedWeights(selections, notSelectedSum, preferredWeightsSum, 0)

	assert.NoError(t, err)
	expected := Weights{
		"a": 7,
		"b": 14,
	}
	assert.Equal(t, expected, actual)
}

func Test_calculateSelectedWeights_twoSelected_withRemoveAction(t *testing.T) {
	selections := Selections{
		{
			id:     "a",
			action: ADD,
		},
		{
			id:     "b",
			action: REMOVE,
		},
	}
	notSelectedSum := -4
	preferredWeightsSum := -2

	actual, err := calculateSelectedWeights(selections, notSelectedSum, preferredWeightsSum, 0)

	assert.NoError(t, err)
	expected := Weights{
		"a": 7,
		"b": -14,
	}
	assert.Equal(t, expected, actual)
}

func Test_calculateSelectedWeights_noSelection_shouldReturnEmptyWeights(t *testing.T) {
	notSelectedSum := -1
	preferredWeightsSum := -1

	actual, err := calculateSelectedWeights(nil, notSelectedSum, preferredWeightsSum, 0)

	assert.NoError(t, err)
	assert.Equal(t, Weights{}, actual)
}

func Test_calculateSelectedWeights_givenSelectionsPreferredWeightsAndPeriodWeight(
	t *testing.T,
) {
	selections := Selections{
		{
			id:     "a",
			action: ADD,
		},
		{
			id:     "b",
			action: ADD,
		},
	}
	notSelectedSum := -4
	preferredWeightsSum := -2
	minPeriodWeight := -8

	actual, err := calculateSelectedWeights(
		selections,
		notSelectedSum,
		preferredWeightsSum,
		minPeriodWeight,
	)

	assert.NoError(t, err)
	expected := Weights{
		"a": 15,
		"b": 30,
	}
	assert.Equal(t, expected, actual)
}

func Test_calculateWeights(t *testing.T) {
	primitives := []string{"a", "b", "c"}
	preferredIDs := []string{"e"}
	selections := Selections{
		{
			id:     "a",
			action: ADD,
		},
	}

	actual, err := Calculate(primitives, selections, preferredIDs, nil)

	assert.NoError(t, err)
	expected := Weights{
		"a": 8,
		"b": -2,
		"c": -2,
		"e": -3,
	}
	assert.Equal(t, expected, actual)
}

func Test_Calculate_givenManyPeriodsAndManySelections_shouldBeBelowSaturationLimit(t *testing.T) {
	selectableIDs := fake.New[[]string](
		func(oo *options.Options) {
			oo.RandomMinSliceSize = 300
			oo.RandomMaxSliceSize = 300
		},
	)
	preferredIDs := fake.New[[]string](
		func(oo *options.Options) {
			oo.RandomMinSliceSize = 30
			oo.RandomMaxSliceSize = 30
		},
	)
	periodIDs := fake.New[[]string](
		func(oo *options.Options) {
			oo.RandomMinSliceSize = 30
			oo.RandomMaxSliceSize = 30
		},
	)

	selected := Selections{
		{
			id:     fake.New[string](),
			action: ADD,
		},
		{
			id:     fake.New[string](),
			action: ADD,
		},
		{
			id:     fake.New[string](),
			action: ADD,
		},
		{
			id:     fake.New[string](),
			action: ADD,
		},
	}

	actual, err := Calculate(selectableIDs, selected, preferredIDs, periodIDs)

	require.NoError(t, err)
	assert.False(t, actual.AboveSaturationLimit())
}

func Test_abs(t *testing.T) {
	theories := []struct {
		input    int
		expected int
	}{
		{input: 1, expected: 1},
		{input: -1, expected: 1},
		{input: 0, expected: 0},
	}

	for _, theory := range theories {
		actual := abs(theory.input)
		assert.Equal(t, theory.expected, actual)
	}
}

func Test_Weights_maxWeight(t *testing.T) {
	theories := []struct {
		weights  Weights
		expected int
	}{
		{
			weights: Weights{
				"a": 1,
				"b": 2,
			},
			expected: 2,
		},
		{
			weights: Weights{
				"a": -1,
				"b": -2,
			},
			expected: 2,
		},
		{
			weights: Weights{
				"a": -2,
				"b": 1,
			},
			expected: 2,
		},
	}

	for _, theory := range theories {
		actual := theory.weights.maxWeight()
		assert.Equal(t, theory.expected, actual)
	}
}

func Test_absSum_givenAllowedWeightsSize(t *testing.T) {
	theories := []struct {
		terms    []int
		expected int
	}{
		{
			terms:    []int{},
			expected: 0,
		},
		{
			terms:    []int{0, 0, 0},
			expected: 0,
		},
		{
			terms:    []int{-1, -2, -3},
			expected: 6,
		},
		{
			terms:    []int{1, 2, 3},
			expected: 6,
		},
		{
			terms:    []int{-1, 2, -3},
			expected: 6,
		},
	}

	for _, theory := range theories {
		actual, err := absSum(theory.terms...)

		assert.NoError(t, err)
		assert.Equal(t, theory.expected, actual)
	}
}

func Test_absSum_givenTooLargeWeights_shouldReturnError(t *testing.T) {
	terms := []int{math.MaxInt, 1}

	_, err := absSum(terms...)

	assert.Error(t, err)
}

func Test_calculatePeriodWeights(t *testing.T) {
	theories := []struct {
		name           string
		periodIDs      []string
		notSelectedSum int
		preferredSum   int
		want           Weights
	}{
		{
			name:      "no periodIDs should return empty Weights",
			periodIDs: []string{},
			want:      Weights{},
		},
		{
			name:      "zero notSelectedSum and preferredSum",
			periodIDs: []string{"a", "b"},
			want: Weights{
				"a": 0,
				"b": -1,
			},
		},
		{
			name:           "non-zero positive notSelectedSum",
			periodIDs:      []string{"a", "b"},
			notSelectedSum: 1,
			want: Weights{
				"a": 0,
				"b": -2,
			},
		},
		{
			name:           "non-zero negative notSelectedSum",
			periodIDs:      []string{"a", "b"},
			notSelectedSum: -1,
			want: Weights{
				"a": 0,
				"b": -2,
			},
		},
		{
			name:           "non-zero preferredSum and notSelectedSum",
			periodIDs:      []string{"a", "b"},
			notSelectedSum: -1,
			preferredSum:   -2,
			want: Weights{
				"a": 0,
				"b": -4,
			},
		},
		{
			name:           "many periods should have linear steps",
			periodIDs:      []string{"p1", "p2", "p3", "p4"},
			notSelectedSum: -1,
			preferredSum:   -2,
			want: Weights{
				"p1": 0,
				"p2": -4,
				"p3": -8,
				"p4": -12,
			},
		},
	}
	for _, tt := range theories {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculatePeriodWeights(
				tt.periodIDs,
				tt.notSelectedSum,
				tt.preferredSum,
			)

			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Weights_AboveSaturationLimit(t *testing.T) {
	tests := []struct {
		name    string
		weights Weights
		want    bool
	}{
		{
			name: "single weight below limit, returns false",
			weights: Weights{
				"a": 10,
			},
			want: false,
		},
		{
			name: "single weight at limit, returns false",
			weights: Weights{
				"a": WEIGHTS_SATURATION_LIMIT,
			},
			want: false,
		},
		{
			name: "positive sum at limit, returns false",
			weights: Weights{
				"a": WEIGHTS_SATURATION_LIMIT - 10,
				"b": 10,
			},
			want: false,
		},
		{
			name: "single weight above limit, returns true",
			weights: Weights{
				"a": WEIGHTS_SATURATION_LIMIT + 1,
			},
			want: true,
		},
		{
			name: "positive sum above limit, returns true",
			weights: Weights{
				"a": WEIGHTS_SATURATION_LIMIT - 1,
				"b": 10,
			},
			want: true,
		},
		{
			name: "single negative weight above limit, returns true",
			weights: Weights{
				"a": -WEIGHTS_SATURATION_LIMIT - 1,
			},
			want: true,
		},
		{
			name: "negative sum above limit, returns true",
			weights: Weights{
				"a": -WEIGHTS_SATURATION_LIMIT + 1,
				"b": -10,
			},
			want: true,
		},
		{
			name: "positive and negative weights at limit, returns false",
			weights: Weights{
				"a": -WEIGHTS_SATURATION_LIMIT,
				"b": WEIGHTS_SATURATION_LIMIT,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.weights.AboveSaturationLimit()
			assert.Equal(t, tt.want, got)
		})
	}
}
