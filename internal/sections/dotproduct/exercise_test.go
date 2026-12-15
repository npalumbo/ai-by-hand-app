package dotproduct

import (
	"testing"

	fynetest "fyne.io/fyne/v2/test"
)

func TestExerciseResultAndSteps(t *testing.T) {
	tests := []struct {
		name        string
		ex          Exercise
		wantResult  int
		wantFormula string
		wantSums    []int
	}{
		{
			name:        "exercise 1 len 1",
			ex:          Exercise{Number: 1, A: []int{5}, B: []int{3}},
			wantResult:  15,
			wantFormula: "a₁·b₁",
			wantSums:    []int{15},
		},
		{
			name:        "len 2 positive",
			ex:          Exercise{Number: 2, A: []int{2, 4}, B: []int{3, 1}},
			wantResult:  10,
			wantFormula: "a₁·b₁ + a₂·b₂",
			wantSums:    []int{6, 10},
		},
		{
			name:        "len 3 with negatives",
			ex:          Exercise{Number: 3, A: []int{1, -2, 3}, B: []int{4, 5, 2}},
			wantResult:  0,
			wantFormula: "a₁·b₁ + a₂·b₂ + a₃·b₃",
			wantSums:    []int{4, -6, 0},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.ex.Validate(); err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if got := tc.ex.Result(); got != tc.wantResult {
				t.Errorf("Result() = %d, want %d", got, tc.wantResult)
			}
			if got := tc.ex.SymbolicFormula(); got != tc.wantFormula {
				t.Errorf("SymbolicFormula() = %q, want %q", got, tc.wantFormula)
			}

			steps := tc.ex.Steps()
			if len(steps) != len(tc.wantSums) {
				t.Fatalf("len(Steps()) = %d, want %d", len(steps), len(tc.wantSums))
			}
			for i, wantSum := range tc.wantSums {
				if steps[i].RunningSum != wantSum {
					t.Errorf("step %d RunningSum = %d, want %d", i, steps[i].RunningSum, wantSum)
				}
			}
		})
	}
}

func TestValidation(t *testing.T) {
	if err := ValidateExercises(DefaultExercises()); err != nil {
		t.Fatalf("DefaultExercises should be valid: %v", err)
	}

	if err := (Exercise{Number: 1, A: []int{1, 2}, B: []int{1}}).Validate(); err == nil {
		t.Error("expected error for mismatched vector lengths")
	}

	if err := (Exercise{Number: 1, A: []int{}, B: []int{}}).Validate(); err == nil {
		t.Error("expected error for empty vectors")
	}

	if err := (Exercise{Number: 1, A: []int{1, 2, 3, 4}, B: []int{1, 2, 3, 4}}).Validate(); err == nil {
		t.Error("expected error for length > 3")
	}

	tooMany := make([]Exercise, MaxExercises+1)
	for i := range tooMany {
		tooMany[i] = Exercise{Number: i + 1, A: []int{1}, B: []int{1}}
	}
	if err := ValidateExercises(tooMany); err == nil {
		t.Errorf("expected error for > %d exercises", MaxExercises)
	}
}

func TestSectionUISmoke(t *testing.T) {
	app := fynetest.NewApp()
	defer app.Quit()

	sec := NewSection(DefaultExercises())
	obj := sec.BuildUI()
	win := fynetest.NewWindow(obj)
	defer win.Close()

	// Exercise 1: a = [5], b = [3] => 15
	fynetest.Tap(sec.nextStepBtn)
	if sec.stepCount != 1 {
		t.Fatalf("expected stepCount=1, got %d", sec.stepCount)
	}
	if sec.diagram.resultText != "15" {
		t.Fatalf("expected diagram resultText=15, got %q", sec.diagram.resultText)
	}

	// Check wrong answer then correct answer
	sec.answerEntry.SetText("12")
	sec.checkAnswer()
	if sec.diagram.resultState != ResultIncorrect {
		t.Fatalf("expected ResultIncorrect for wrong answer")
	}

	sec.answerEntry.SetText("15")
	sec.checkAnswer()
	if sec.diagram.resultState != ResultCorrect {
		t.Fatalf("expected ResultCorrect for right answer")
	}
	if !sec.solved[1] {
		t.Fatalf("expected exercise 1 to be marked solved")
	}

	// Advance to Exercise 2 (len 2) and Exercise 3 (len 3)
	fynetest.Tap(sec.nextExBtn)
	if sec.currentIdx != 1 || sec.currentExercise().Len() != 2 {
		t.Fatalf("expected exercise 2 (len 2), got idx=%d len=%d", sec.currentIdx, sec.currentExercise().Len())
	}

	fynetest.Tap(sec.nextExBtn)
	if sec.currentIdx != 2 || sec.currentExercise().Len() != 3 {
		t.Fatalf("expected exercise 3 (len 3), got idx=%d len=%d", sec.currentIdx, sec.currentExercise().Len())
	}
}
