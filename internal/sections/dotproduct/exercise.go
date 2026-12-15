package dotproduct

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinVectorLen = 1
	MaxVectorLen = 3
	MaxExercises = 17
)

var subscripts = []string{"₁", "₂", "₃"}

// Exercise defines a single dot-product exercise for two equal-length vectors a and b.
type Exercise struct {
	Number int
	A      []int
	B      []int
}

// Step represents one multiply-accumulate step of the dot product calculation.
type Step struct {
	Index      int // 0-based element index
	AVal       int
	BVal       int
	Product    int    // AVal * BVal
	RunningSum int    // Cumulative sum through Index
	TermExpr   string // e.g. "a₁·b₁ = 5 × 3 = 15"
	SumExpr    string // e.g. "15" or "6 + 4 = 10"
}

// Validate ensures both vectors have matching lengths within [MinVectorLen, MaxVectorLen].
func (e Exercise) Validate() error {
	if len(e.A) != len(e.B) {
		return fmt.Errorf("exercise %d: vector lengths mismatch (len(a)=%d, len(b)=%d)", e.Number, len(e.A), len(e.B))
	}
	if len(e.A) < MinVectorLen || len(e.A) > MaxVectorLen {
		return fmt.Errorf("exercise %d: vector length %d out of supported range [%d..%d]", e.Number, len(e.A), MinVectorLen, MaxVectorLen)
	}
	return nil
}

// Len returns the dimensionality of the vectors.
func (e Exercise) Len() int {
	return len(e.A)
}

// Result computes the exact dot product a · b.
func (e Exercise) Result() int {
	sum := 0
	for i := range e.A {
		if i < len(e.B) {
			sum += e.A[i] * e.B[i]
		}
	}
	return sum
}

// Steps returns the ordered multiply-accumulate steps for this exercise.
func (e Exercise) Steps() []Step {
	n := len(e.A)
	if len(e.B) < n {
		n = len(e.B)
	}

	steps := make([]Step, 0, n)
	running := 0
	var productParts []string

	for i := 0; i < n; i++ {
		aVal, bVal := e.A[i], e.B[i]
		prod := aVal * bVal
		running += prod
		productParts = append(productParts, formatSignedTerm(prod, i == 0))

		sub := subscript(i)
		termExpr := fmt.Sprintf("a%s·b%s = %s × %s = %d", sub, sub, formatFactor(aVal), formatFactor(bVal), prod)

		sumExpr := fmt.Sprintf("%d", running)
		if i > 0 {
			sumExpr = fmt.Sprintf("%s = %d", strings.Join(productParts, " "), running)
		}

		steps = append(steps, Step{
			Index:      i,
			AVal:       aVal,
			BVal:       bVal,
			Product:    prod,
			RunningSum: running,
			TermExpr:   termExpr,
			SumExpr:    sumExpr,
		})
	}
	return steps
}

// SymbolicFormula returns the general dot-product expression for this exercise's dimension
// (e.g. "a₁·b₁ + a₂·b₂ + a₃·b₃").
func (e Exercise) SymbolicFormula() string {
	n := e.Len()
	if n == 0 {
		return ""
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		sub := subscript(i)
		parts[i] = fmt.Sprintf("a%s·b%s", sub, sub)
	}
	return strings.Join(parts, " + ")
}

// ValidateExercises validates a full exercise list for Section 1.
func ValidateExercises(exercises []Exercise) error {
	if len(exercises) == 0 {
		return errors.New("dot product section requires at least one exercise")
	}
	if len(exercises) > MaxExercises {
		return fmt.Errorf("too many exercises: got %d, max is %d", len(exercises), MaxExercises)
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
