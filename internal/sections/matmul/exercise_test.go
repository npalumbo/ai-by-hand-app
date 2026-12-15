package matmul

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

	want := map[int][][]int{
		1:  {{15, 6}},
		2:  {{28}},
		3:  {{8, 10}, {12, 15}},
		4:  {{23}},
		5:  {{4}, {10}},
		6:  {{1, 2}, {3, 4}},
		7:  {{10, 1}, {12, 3}},
		8:  {{2, 1}, {4, 11}},
		9:  {{2, 7}, {14, -2}},
		10: {{2, 1, -1}, {3, -1, -4}, {3, 9, 6}},
		11: {{4, 1, 6}, {-1, -4, 9}, {4, 1, 2}},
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

		steps := ex.CellSteps()
		if len(steps) != ex.TotalCells() {
			t.Errorf("exercise %d: len(CellSteps()) = %d, want %d", ex.Number, len(steps), ex.TotalCells())
		}
		for _, st := range steps {
			if st.Value != expected[st.Row][st.Col] {
				t.Errorf("exercise %d cell (%d,%d): step value = %d, want %d",
					ex.Number, st.Row, st.Col, st.Value, expected[st.Row][st.Col])
			}
		}
	}

	// Verify non-commutativity demonstration between Exercise 7 (A·B) and Exercise 8 (B·A).
	if reflect.DeepEqual(exercises[6].Result(), exercises[7].Result()) {
		t.Error("expected Exercise 7 and Exercise 8 to demonstrate non-commutativity (A·B != B·A)")
	}
}

func TestValidationErrors(t *testing.T) {
	if err := (Exercise{
		Number: 1,
		A:      [][]int{{1, 2}},
		B:      [][]int{{3, 4}},
	}).Validate(); err == nil {
		t.Error("expected error for inner dimension mismatch (1×2 · 1×2)")
	}

	if err := (Exercise{
		Number: 2,
		A:      [][]int{{1, 2}, {3}},
		B:      [][]int{{1}, {2}},
	}).Validate(); err == nil {
		t.Error("expected error for ragged matrix A")
	}

	if err := (Exercise{
		Number: 3,
		A:      [][]int{{1, 2, 3, 4}},
		B:      [][]int{{1}, {2}, {3}, {4}},
	}).Validate(); err == nil {
		t.Error("expected error for dimension > MaxDim")
	}
}

func TestSectionUISmoke(t *testing.T) {
	app := fynetest.NewApp()
	defer app.Quit()

	sec := NewSection(DefaultExercises())
	obj := sec.BuildUI()
	win := fynetest.NewWindow(obj)
	defer win.Close()

	// Exercise 1: A = [[3]], B = [[5, 2]] => [[15, 6]]
	if sec.activeRow != 0 || sec.activeCol != 0 {
		t.Fatalf("expected initial cell (0,0), got (%d,%d)", sec.activeRow, sec.activeCol)
	}

	// Wrong answer on cell (0,0)
	sec.answerEntry.SetText("10")
	sec.checkCurrentCell()
	if sec.diagram.cellState[0][0] != CellIncorrect {
		t.Fatalf("expected CellIncorrect for wrong cell (0,0)")
	}

	// Correct answer on cell (0,0) => auto-advances to (0,1)
	sec.answerEntry.SetText("15")
	sec.checkCurrentCell()
	if sec.diagram.cellState[0][0] != CellCorrect {
		t.Fatalf("expected CellCorrect for right cell (0,0)")
	}
	if sec.activeRow != 0 || sec.activeCol != 1 {
		t.Fatalf("expected auto-advance to (0,1), got (%d,%d)", sec.activeRow, sec.activeCol)
	}

	// Correct answer on cell (0,1) => marks Exercise 1 solved
	sec.answerEntry.SetText("6")
	sec.checkCurrentCell()
	if !sec.solved[1] {
		t.Fatalf("expected Exercise 1 to be marked solved")
	}

	// Jump to Exercise 11 (3×3 · 3×3) and step through a cell
	sec.loadExercise(len(sec.exercises) - 1)
	fynetest.Tap(sec.nextStepBtn)
	if sec.stepCount != 1 {
		t.Fatalf("expected stepCount=1, got %d", sec.stepCount)
	}
	if sec.diagram.cellText[0][0] != "4" {
		t.Fatalf("expected cell (0,0) revealed as 4, got %q", sec.diagram.cellText[0][0])
	}
}
