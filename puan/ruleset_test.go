package puan

import (
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ourstudio-se/puan-sdk-go/internal/fake"
	"github.com/ourstudio-se/puan-sdk-go/internal/pldag"
	"github.com/ourstudio-se/puan-sdk-go/puanerror"
)

func Test_RuleSet_copy_shouldBeEqual(t *testing.T) {
	polyhedron := pldag.NewFakePolyhedron()
	dependentVariables := fake.New[[]string]()
	independentVariables := fake.New[[]string]()
	selectableVariables := fake.New[[]string]()
	preferredVariables := fake.New[[]string]()
	periodVariables := fake.New[[]TimeBoundVariable]()

	original := Ruleset{}
	original.polyhedron = polyhedron
	original.dependentVariables = dependentVariables
	original.selectableVariables = selectableVariables
	original.independentVariables = independentVariables
	original.preferredVariables = preferredVariables
	original.periodVariables = periodVariables
	ccopy := original.copy()

	assert.True(t, reflect.DeepEqual(original, ccopy))
}

func Test_RuleSet_copy_givenChangeToCopy_shouldNotChangeOriginal(t *testing.T) {
	polyhedron := pldag.NewFakePolyhedron()

	original := Ruleset{}
	original.polyhedron = polyhedron

	ccopy := original.copy()
	ccopy.polyhedron.AddEmptyColumn()

	assert.NotEqual(t, ccopy.polyhedron, original.polyhedron)
}

func Test_RuleSet_copy_givenChangeToOriginal_shouldNotChangeCopy(t *testing.T) {
	polyhedron := pldag.NewFakePolyhedron()

	original := Ruleset{}
	original.polyhedron = polyhedron

	ccopy := original.copy()
	original.polyhedron.AddEmptyColumn()

	assert.NotEqual(t, original.polyhedron, ccopy.polyhedron)
}

func Test_newRuleset_givenDependentVariablesAndColumnMismatch_shouldReturnError(t *testing.T) {
	aMatrix, err := NewSparseMatrix(nil, nil, nil, pldag.NewShape(0, 1))
	require.NoError(t, err)
	polyhedron, err := pldag.NewPolyhedron(aMatrix, nil)
	require.NoError(t, err)
	dependentVariables := []string{"x", "y"}

	_, err = newRuleset(polyhedron, nil, dependentVariables, nil, nil, nil)

	assert.ErrorIs(t, err, puanerror.InvalidArgument)
}

func Test_RuleSet_getWeightSelectionID_givenStandaloneSelection_shouldReturnSelectionID(
	t *testing.T,
) {
	want := uuid.New().String()
	selection := NewSelectionBuilder(want).Build()

	ruleset := Ruleset{}
	got, err := ruleset.getWeightSelectionID(selection)

	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

// nolint:lll
func Test_RuleSet_getWeightSelectionID_givenCompositeSelection_andRulesetNotPrepared_shouldReturnError(
	t *testing.T,
) {
	primaryID := uuid.New().String()
	subID := uuid.New().String()
	selection := NewSelectionBuilder(primaryID).
		WithSubSelectionID(subID).
		Build()

	ruleset := Ruleset{}

	_, err := ruleset.getWeightSelectionID(selection)

	assert.Error(t, err)
}

// nolint:lll
func Test_RuleSet_getWeightSelectionID_givenCompositeSelection_andRulesetPrepared_shouldReturnConstraintID(
	t *testing.T,
) {
	primaryID := uuid.New().String()
	subID := uuid.New().String()
	selection := NewSelectionBuilder(primaryID).
		WithSubSelectionID(subID).
		Build()

	creator := NewRulesetCreator()
	err := creator.AddPrimitives(primaryID, subID)
	require.NoError(t, err)

	// Primitives must be part of constraint for them
	// to be dependent variables in the ruleset
	or, err := creator.SetImply(primaryID, subID)
	require.NoError(t, err)

	err = creator.Assume(or)
	require.NoError(t, err)

	ruleset, err := creator.Create()
	require.NoError(t, err)

	err = ruleset.setCompositeSelectionConstraint(selection.IDs())
	require.NoError(t, err)

	got, err := ruleset.getWeightSelectionID(selection)

	assert.NoError(t, err)
	want := ruleset.dependentVariables[len(ruleset.dependentVariables)-1]
	assert.Equal(t, want, got)
}

// nolint:lll
func Test_RuleSet_setCompositeSelectionConstraint_givenConstraintDoesNotExist_shouldSetNewConstraint(
	t *testing.T,
) {
	primaryID := uuid.New().String()
	subID := uuid.New().String()

	creator := NewRulesetCreator()
	_ = creator.AddPrimitives(primaryID, subID)

	// need to create a constraint to have both primaryID and subID
	// as dependent variables in the Ruleset otherwise the new constraint
	// cannot be created
	_, _ = creator.SetImply(primaryID, subID)
	ruleset, _ := creator.Create()

	selection := NewSelectionBuilder(primaryID).WithSubSelectionID(subID).Build()

	err := ruleset.setCompositeSelectionConstraint(selection.IDs())

	assert.NoError(t, err)
	assert.Len(t, ruleset.dependentVariables, 5)
	assert.Len(t, ruleset.polyhedron.B(), 6)
	shape := ruleset.polyhedron.A().Shape()
	assert.Equal(t, 6, shape.NrOfRows())
	assert.Equal(t, 5, shape.NrOfColumns())
}

func Test_RuleSet_setCompositeSelectionConstraint_givenConstraintExists_shouldNotSetNewConstraint(
	t *testing.T,
) {
	primaryID := uuid.New().String()
	subID := uuid.New().String()

	creator := NewRulesetCreator()
	_ = creator.AddPrimitives(primaryID, subID)
	_, _ = creator.SetAnd(primaryID, subID)
	ruleset, _ := creator.Create()

	wantVariables := ruleset.dependentVariables
	wantPolyhedron := ruleset.polyhedron

	selection := NewSelectionBuilder(primaryID).WithSubSelectionID(subID).Build()

	err := ruleset.setCompositeSelectionConstraint(selection.IDs())

	assert.NoError(t, err)
	assert.Equal(t, wantVariables, ruleset.dependentVariables)
	assert.Equal(t, wantPolyhedron, ruleset.polyhedron)
}

func Test_RuleSet_constraintExists_givenVariablesExists_shouldReturnTrue(
	t *testing.T,
) {
	constraint, _ := pldag.NewAtLeastConstraint([]string{uuid.New().String()}, 1)

	polyhedron, err := pldag.NewPolyhedron(pldag.SparseMatrix{}, nil)
	require.NoError(t, err)

	ruleset := Ruleset{}
	ruleset.polyhedron = polyhedron
	ruleset.dependentVariables = []string{constraint.ID()}

	got := ruleset.constraintExists(constraint)

	assert.True(t, got)
}

func Test_newCompositeSelectionConstraint_shouldCreateConstraint(
	t *testing.T,
) {
	primaryID := uuid.New().String()
	subID := uuid.New().String()

	got, err := newCompositeSelectionConstraint([]string{primaryID, subID})

	want, _ := pldag.NewAtLeastConstraint([]string{primaryID, subID}, 2)
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func Test_newCompositeSelectionConstraint_shouldCreateConstraintWithoutDuplicates(
	t *testing.T,
) {
	primaryID := uuid.New().String()
	subID := "a"
	subID2 := "a"

	got, err := newCompositeSelectionConstraint([]string{primaryID, subID, subID2})

	want, _ := pldag.NewAtLeastConstraint([]string{primaryID, subID}, 2)
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func Test_RuleSet_newRow(
	t *testing.T,
) {
	id1 := uuid.New().String()
	id2 := uuid.New().String()
	value1 := fake.New[int]()
	value2 := fake.New[int]()
	coefficients := pldag.Coefficients{
		id1: value1,
		id2: value2,
	}

	ruleset := Ruleset{}
	ruleset.dependentVariables = []string{
		uuid.New().String(),
		id1,
		id2,
		uuid.New().String(),
	}

	got, err := ruleset.newRow(coefficients)

	assert.NoError(t, err)
	assert.Equal(t, []int{0, value1, value2, 0}, got)
}

func Test_RuleSet_setConstraint_shouldAddColumnOnExistingRows(t *testing.T) {
	primitiveID := uuid.New().String()
	constraint, _ := pldag.NewAtLeastConstraint([]string{primitiveID}, 1)

	aMatrix, err := NewSparseMatrix(nil, nil, nil, pldag.NewShape(0, 1))
	require.NoError(t, err)

	polyhedron, err := pldag.NewPolyhedron(aMatrix, nil)
	require.NoError(t, err)

	ruleset := Ruleset{}
	ruleset.polyhedron = polyhedron
	ruleset.dependentVariables = []string{primitiveID}

	err = ruleset.setConstraint(constraint)

	assert.NoError(t, err)
	assert.Equal(t, 2, ruleset.polyhedron.A().Shape().NrOfColumns())
}

func Test_RuleSet_setConstraint_shouldAddConstraintIDToVariables(t *testing.T) {
	primitiveID := uuid.New().String()
	constraint, _ := pldag.NewAtLeastConstraint([]string{primitiveID}, 1)

	aMatrix, err := NewSparseMatrix(nil, nil, nil, pldag.NewShape(0, 1))
	require.NoError(t, err)

	polyhedron, err := pldag.NewPolyhedron(aMatrix, nil)
	require.NoError(t, err)

	ruleset := Ruleset{}
	ruleset.polyhedron = polyhedron
	ruleset.dependentVariables = []string{primitiveID}

	err = ruleset.setConstraint(constraint)

	assert.NoError(t, err)
	assert.Equal(t, constraint.ID(), ruleset.dependentVariables[1])
}

func Test_RuleSet_setConstraint_shouldAddTwoRowsToPolyhedron(t *testing.T) {
	primitiveID := uuid.New().String()
	constraint, _ := pldag.NewAtLeastConstraint([]string{primitiveID}, 1)

	aMatrix, err := NewSparseMatrix(nil, nil, nil, pldag.NewShape(0, 1))
	require.NoError(t, err)

	polyhedron, err := pldag.NewPolyhedron(aMatrix, nil)
	require.NoError(t, err)

	ruleset := Ruleset{}
	ruleset.polyhedron = polyhedron
	ruleset.dependentVariables = []string{primitiveID}

	err = ruleset.setConstraint(constraint)

	assert.NoError(t, err)
	assert.Equal(t, 2, ruleset.polyhedron.A().Shape().NrOfRows())
}

func Test_RuleSet_setConstraint_shouldAddTwoBiases(t *testing.T) {
	primitiveID := uuid.New().String()
	constraint, _ := pldag.NewAtLeastConstraint([]string{primitiveID}, 1)

	aMatrix, err := NewSparseMatrix(nil, nil, nil, pldag.NewShape(0, 1))
	require.NoError(t, err)

	polyhedron, err := pldag.NewPolyhedron(aMatrix, nil)
	require.NoError(t, err)

	ruleset := Ruleset{}
	ruleset.polyhedron = polyhedron
	ruleset.dependentVariables = []string{primitiveID}

	err = ruleset.setConstraint(constraint)

	assert.NoError(t, err)
	assert.Len(t, ruleset.polyhedron.B(), 2)
}

// nolint:goconst
func Test_RuleSet_FindPeriodInSolution_givenSingleMatchingPeriod_shouldReturnPeriod(
	t *testing.T,
) {
	period1 := Period{
		from: newTestTime("2024-01-01T00:00:00Z"),
		to:   newTestTime("2024-01-31T00:00:00Z"),
	}
	period2 := Period{
		from: newTestTime("2024-02-01T00:00:00Z"),
		to:   newTestTime("2024-02-28T00:00:00Z"),
	}

	ruleset := &Ruleset{
		periodVariables: TimeBoundVariables{
			{variable: "period1", period: period1},
			{variable: "period2", period: period2},
		},
	}

	solution := Solution{
		"period1": 1,
		"period2": 0,
	}

	result, err := ruleset.FindPeriodInSolution(solution)

	assert.NoError(t, err)
	assert.Equal(t, period1, result)
}

func Test_RuleSet_FindPeriodInSolution_givenNoMatchingPeriod_shouldReturnError(
	t *testing.T,
) {
	period := Period{
		from: newTestTime("2024-01-01T00:00:00Z"),
		to:   newTestTime("2024-01-31T00:00:00Z"),
	}

	ruleset := &Ruleset{
		periodVariables: TimeBoundVariables{
			{variable: "period1", period: period},
		},
	}

	solution := Solution{
		"period1": 0,
	}

	_, err := ruleset.FindPeriodInSolution(solution)

	assert.Error(t, err)
}

func Test_RuleSet_FindPeriodInSolution_givenMultipleMatchingPeriods_shouldReturnError(
	t *testing.T,
) {
	period1 := Period{
		from: newTestTime("2024-01-01T00:00:00Z"),
		to:   newTestTime("2024-01-31T00:00:00Z"),
	}
	period2 := Period{
		from: newTestTime("2024-02-01T00:00:00Z"),
		to:   newTestTime("2024-02-28T00:00:00Z"),
	}

	ruleset := &Ruleset{
		periodVariables: TimeBoundVariables{
			{variable: "period1", period: period1},
			{variable: "period2", period: period2},
		},
	}

	solution := Solution{
		"period1": 1,
		"period2": 1,
	}

	_, err := ruleset.FindPeriodInSolution(solution)

	assert.Error(t, err)
}

func Test_validateVariables_givenNilVariables_shouldReturnError(t *testing.T) {
	err := validateVariables(nil, nil, nil, nil, nil)
	assert.Error(t, err)
}

func Test_validateVariables_givenEmptyVariables_shouldReturnError(t *testing.T) {
	err := validateVariables([]string{}, []string{}, []string{}, []string{}, []string{})
	assert.Error(t, err)
}

func Test_validateVariables_givenDependentAndIndependentOverlap_shouldReturnError(t *testing.T) {
	independent := fake.New[[]string]()
	dependent := append([]string{}, independent[0])

	err := validateVariables(nil, dependent, independent, nil, nil)
	assert.Error(t, err)
}

func Test_validateVariables_givenUniqueSelectable_shouldReturnError(t *testing.T) {
	independent := fake.New[[]string]()
	dependent := fake.New[[]string]()
	selectable := append([]string{}, uuid.New().String())

	err := validateVariables(selectable, dependent, independent, nil, nil)
	assert.Error(t, err)
}

func Test_validateVariables_givenUniquePreferred_shouldReturnError(t *testing.T) {
	independent := fake.New[[]string]()
	dependent := fake.New[[]string]()
	preferred := append([]string{}, uuid.New().String())

	err := validateVariables(nil, dependent, independent, preferred, nil)
	assert.Error(t, err)
}

func Test_validateVariables_givenUniquePeriod_shouldReturnError(t *testing.T) {
	independent := fake.New[[]string]()
	dependent := fake.New[[]string]()
	period := append([]string{}, uuid.New().String())

	err := validateVariables(nil, dependent, independent, nil, period)
	assert.Error(t, err)
}

func Test_RuleSet_isValidFromTime(t *testing.T) {
	timestamp := fake.New[time.Time]()
	before := timestamp.Add(-1 * time.Hour)
	after := timestamp.Add(1 * time.Hour)

	type testCase struct {
		name      string
		ruleset   Ruleset
		timestamp *time.Time
		want      bool
	}

	cases := []testCase{
		{
			name:      "given nil timestamp, should return true",
			ruleset:   Ruleset{},
			timestamp: nil,
			want:      true,
		},
		{
			name:      "given no timebound variables in ruleset, should return true",
			ruleset:   Ruleset{},
			timestamp: &timestamp,
			want:      true,
		},
		{
			name: "given timebound variables ending after timestamp, should return true",
			ruleset: Ruleset{
				periodVariables: TimeBoundVariables{
					{
						period: Period{
							to: after,
						},
					},
				},
			},
			timestamp: &timestamp,
			want:      true,
		},
		{
			name: "given timebound variables ending at timestamp, should return true",
			ruleset: Ruleset{
				periodVariables: TimeBoundVariables{
					{
						period: Period{
							to: timestamp,
						},
					},
				},
			},
			timestamp: &timestamp,
			want:      true,
		},
		{
			name: "given only timebound variables before timestamp, should return false",
			ruleset: Ruleset{
				periodVariables: TimeBoundVariables{
					{
						period: Period{
							to: before,
						},
					},
				},
			},
			timestamp: &timestamp,
			want:      false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.ruleset.isValidFromTime(tt.timestamp)
			assert.Equal(t, tt.want, got)
		})
	}
}

func Test_Ruleset_CategorizeSelections(t *testing.T) {
	independentID := fake.New[string]()
	dependentID := fake.New[string]()

	selections := Selections{
		NewSelectionBuilder(independentID).Build(),
		NewSelectionBuilder(dependentID).Build(),
	}

	ruleset := Ruleset{
		independentVariables: []string{independentID},
	}

	dependentSelections, independentSelections :=
		ruleset.CategorizeSelections(selections)

	assert.Len(t, dependentSelections, 1)
	assert.Equal(t, dependentID, dependentSelections[0].id)

	assert.Len(t, independentSelections, 1)
	assert.Equal(t, independentID, independentSelections[0].id)
}

func Test_independentSolutionValue(t *testing.T) {
	tests := []struct {
		name       string
		variableID string
		selections Selections
		want       int
	}{
		{
			name:       "given no selections, returns 0",
			variableID: "x",
			selections: Selections{},
			want:       0,
		},
		{
			name:       "given no matching selection, returns 0",
			variableID: "x",
			selections: Selections{
				NewSelectionBuilder("y").Build(),
			},
			want: 0,
		},
		{
			name:       "given add selection, returns 1",
			variableID: "x",
			selections: Selections{
				NewSelectionBuilder("x").WithAction(ADD).Build(),
			},
			want: 1,
		},
		{
			name:       "given remove selection, returns 0",
			variableID: "x",
			selections: Selections{
				NewSelectionBuilder("x").WithAction(REMOVE).Build(),
			},
			want: 0,
		},
		{
			name:       "given later add after remove, returns 1",
			variableID: "x",
			selections: Selections{
				NewSelectionBuilder("x").WithAction(REMOVE).Build(),
				NewSelectionBuilder("x").WithAction(ADD).Build(),
			},
			want: 1,
		},
		{
			name:       "given later remove after add, returns 0",
			variableID: "x",
			selections: Selections{
				NewSelectionBuilder("x").WithAction(ADD).Build(),
				NewSelectionBuilder("x").WithAction(REMOVE).Build(),
			},
			want: 0,
		},
		{
			name:       "given unrelated selections after matching, still uses matching action",
			variableID: "x",
			selections: Selections{
				NewSelectionBuilder("x").WithAction(ADD).Build(),
				NewSelectionBuilder("y").WithAction(REMOVE).Build(),
			},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := independentSolutionValue(tt.variableID, tt.selections)
			assert.Equal(t, tt.want, got)
		})
	}
}
