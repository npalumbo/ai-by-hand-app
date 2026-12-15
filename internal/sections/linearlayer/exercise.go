package linearlayer

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinDim = 1
	MaxDim = 3
)

var subscripts = []string{"₁", "₂", "₃"}

// Exercise defines a single linear layer forward pass: y = [W | b] · [X | 1] = WX + b.
// W has shape (outDim × inDim), B has length outDim, and X has length inDim.
type Exercise struct {
	Number  int
	Concept string
	W       [][]int
	B       []int
	X       []int
}

// NeuronStep describes the computation of one output neuron y[Index].
type NeuronStep struct {
	Index       int    // 0-based output neuron index
	Value       int    // Final output value y[Index]
	DotSum      int    // WX component before adding bias
	Bias        int    // B[Index]
	FullSummary string // e.g. "y₁ = (3×4) + (-1×1) = 12 - 1 = 11"
}

// OutDim returns the number of output neurons (rows of W / length of y).
func (e Exercise) OutDim() int { return len(e.W) }

// InDim returns the number of input features (columns of W / length of X).
func (e Exercise) InDim() int { return len(e.X) }

// ShapeSummary returns a concise layer shape label, e.g. "in: 1 → out: 1   |   W (1×1), b (1), X (1) → y (1)".
func (e Exercise) ShapeSummary() string {
	return fmt.Sprintf("in: %d → out: %d   |   W (%d×%d), b (%d), X (%d) → y (%d)",
		e.InDim(), e.OutDim(), e.OutDim(), e.InDim(), e.OutDim(), e.InDim(), e.OutDim())
}

// Validate ensures W, B, and X have consistent dimensions within [MinDim, MaxDim].
func (e Exercise) Validate() error {
	outDim := len(e.W)
	if outDim < MinDim || outDim > MaxDim {
		return fmt.Errorf("exercise %d: outDim=%d out of range [%d..%d]", e.Number, outDim, MinDim, MaxDim)
	}
	inDim := len(e.X)
	if inDim < MinDim || inDim > MaxDim {
		return fmt.Errorf("exercise %d: inDim=%d out of range [%d..%d]", e.Number, inDim, MinDim, MaxDim)
	}
	if len(e.B) != outDim {
		return fmt.Errorf("exercise %d: len(b)=%d does not match outDim=%d", e.Number, len(e.B), outDim)
	}
	for r, row := range e.W {
		if len(row) != inDim {
			return fmt.Errorf("exercise %d: W row %d has length %d, want inDim=%d", e.Number, r, len(row), inDim)
		}
	}
	return nil
}

// Result computes the output vector y = WX + b.
func (e Exercise) Result() []int {
	out := make([]int, e.OutDim())
	for i := 0; i < e.OutDim(); i++ {
		out[i] = e.NeuronStepAt(i).Value
	}
	return out
}

// NeuronStepAt computes the detailed step for output neuron i.
func (e Exercise) NeuronStepAt(i int) NeuronStep {
	inDim := e.InDim()
	dot := 0
	pairParts := make([]string, 0, inDim+1)
	termParts := make([]string, 0, inDim+1)

	for j := 0; j < inDim; j++ {
		wVal := e.W[i][j]
		xVal := e.X[j]
		prod := wVal * xVal
		dot += prod
		pairParts = append(pairParts, fmt.Sprintf("(%s×%s)", formatFactor(wVal), formatFactor(xVal)))
		termParts = append(termParts, formatSignedTerm(prod, j == 0))
	}

	bias := e.B[i]
	total := dot + bias
	pairParts = append(pairParts, fmt.Sprintf("(%s×1)", formatFactor(bias)))
	termParts = append(termParts, formatSignedTerm(bias, false))

	label := "y"
	if e.OutDim() > 1 {
		label = "y" + subscript(i)
	}

	full := fmt.Sprintf("%s = %s = %s = %d",
		label,
		strings.Join(pairParts, " + "),
		strings.Join(termParts, " "),
		total,
	)

	return NeuronStep{
		Index:       i,
		Value:       total,
		DotSum:      dot,
		Bias:        bias,
		FullSummary: full,
	}
}

// Steps returns the ordered calculation steps for every output neuron y₁..yₘ.
func (e Exercise) Steps() []NeuronStep {
	steps := make([]NeuronStep, 0, e.OutDim())
	for i := 0; i < e.OutDim(); i++ {
		steps = append(steps, e.NeuronStepAt(i))
	}
	return steps
}

// ValidateExercises validates a full slice of linear layer exercises.
func ValidateExercises(exercises []Exercise) error {
	if len(exercises) == 0 {
		return errors.New("linear layer section requires at least one exercise")
	}
	for _, ex := range exercises {
		if err := ex.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func subscript(i int) string {
	if i >= 0 && i < len(subscripts) {
		return subscripts[i]
	}
	return fmt.Sprintf("_%d", i+1)
}

func formatFactor(v int) string {
	if v < 0 {
		return fmt.Sprintf("(%d)", v)
	}
	return fmt.Sprintf("%d", v)
}

func formatSignedTerm(v int, first bool) string {
	if first {
		return fmt.Sprintf("%d", v)
	}
	if v < 0 {
		return fmt.Sprintf("- %d", -v)
	}
	return fmt.Sprintf("+ %d", v)
}
