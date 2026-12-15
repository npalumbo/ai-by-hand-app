package linearlayer

import (
	"reflect"
	"testing"

	fynetest "fyne.io/fyne/v2/test"
)

func TestDefaultExercisesValidAndResults(t *testing.T) {
	exercises := DefaultExercises()
	if err := ValidateExercises(exercises); err != nil {
		t.Fatalf("DefaultExercises should be valid: %v", err)
	}

	want := map[int][]int{
		1: {12},
		2: {13},
		3: {11},
		4: {6},
		5: {7, 1},
		6: {5, -1},
		7: {2, 5},
		8: {7, -1, 9},
		9: {0, -1, 1},
	}

	for _, ex := range exercises {
		got := ex.Result()
		expected, ok := want[ex.Number]
		if !ok {
			t.Fatalf("missing expected result for exercise %d", ex.Number)
		}
		if !reflect.DeepEqual(got, expected) {
			t.Errorf("exercise %d (%s): Result() = %v, want %v", ex.Number, ex.Concept, got, expected)
		}

		steps := ex.Steps()
		if len(steps) != ex.OutDim() {
			t.Errorf("exercise %d: len(Steps()) = %d, want %d", ex.Number, len(steps), ex.OutDim())
		}
		for i, st := range steps {
			if st.Value != expected[i] {
				t.Errorf("exercise %d output %d: step value = %d, want %d", ex.Number, i, st.Value, expected[i])
			}
		}
	}
}

func TestValidationErrors(t *testing.T) {
	if err := (Exercise{
		Number: 1,
		W:      [][]int{{1, 2}},
		B:      []int{0, 1}, // wrong bias len
		X:      []int{1, 2},
	}).Validate(); err == nil {
		t.Error("expected error for mismatched bias length")
	}

	if err := (Exercise{
		Number: 2,
		W:      [][]int{{1, 2}},
		B:      []int{0},
		X:      []int{1}, // wrong X len
	}).Validate(); err == nil {
		t.Error("expected error for W columns vs X length mismatch")
	}

	if err := (Exercise{
		Number: 3,
		W:      [][]int{{1, 2, 3, 4}},
		B:      []int{0},
		X:      []int{1, 2, 3, 4},
	}).Validate(); err == nil {
		t.Error("expected error for inDim > MaxDim")
	}
}

func TestSectionUISmoke(t *testing.T) {
	app := fynetest.NewApp()
	defer app.Quit()

	sec := NewSection(DefaultExercises())
	obj := sec.BuildUI()
	win := fynetest.NewWindow(obj)
	defer win.Close()

	// Jump to Exercise 3 (screenshot): W=[[3]], b=[-1], X=[4] => y=[11]
	sec.loadExercise(2)
	sec.answerEntry.SetText("10")
	sec.checkCurrentOutput()
	if sec.diagram.outState[0] != CellIncorrect {
		t.Fatalf("expected CellIncorrect for wrong answer 10")
	}

	sec.answerEntry.SetText("11")
	sec.checkCurrentOutput()
	if sec.diagram.outState[0] != CellCorrect {
		t.Fatalf("expected CellCorrect for right answer 11")
	}
	if !sec.solved[3] {
		t.Fatalf("expected Exercise 3 to be marked solved")
	}

	// Jump to Exercise 6 (2→2) and test auto-advance + stepping
	sec.loadExercise(5)
	sec.answerEntry.SetText("5")
	sec.checkCurrentOutput()
	if sec.activeOut != 1 {
		t.Fatalf("expected auto-advance to output neuron 1, got %d", sec.activeOut)
	}

	sec.answerEntry.SetText("-1")
	sec.checkCurrentOutput()
	if !sec.solved[6] {
		t.Fatalf("expected Exercise 6 to be marked solved")
	}

	// Jump to Exercise 9 (3→3) and step through output neurons
	sec.loadExercise(len(sec.exercises) - 1)
	fynetest.Tap(sec.nextStepBtn)
	if sec.stepCount != 1 || sec.diagram.outText[0] != "0" {
		t.Fatalf("expected stepCount=1 and y1=0, got stepCount=%d text=%q", sec.stepCount, sec.diagram.outText[0])
	}
}
