package matmul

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

// Exercise defines a single matrix multiplication exercise A · B.
// Matrix A has shape (m × k) and matrix B has shape (k × n), producing A · B of shape (m × n).
type Exercise struct {
	Number  int
	Concept string // Short description of the aspect being practiced (e.g. "Identity matrix")
	A       [][]int
	B       [][]int
}

// CellStep represents the calculation of a single output cell (Row, Col) of A · B.
type CellStep struct {
	Row         int    // 0-based row in A and A·B
	Col         int    // 0-based column in B and A·B
	Value       int    // Computed dot product of row Row of A and col Col of B
	PairExpr    string // e.g. "(1×2) + (2×4)"
	SumExpr     string // e.g. "2 + 8 = 10" or "15"
	FullSummary string // e.g. "(row 1 of A) · (col 2 of B) = (3×2) = 6"
}

// RowsA returns m (number of rows in A and A·B).
func (e Exercise) RowsA() int { return len(e.A) }

// InnerDim returns k (number of columns in A / rows in B).
func (e Exercise) InnerDim() int {
	if len(e.A) == 0 {
		return 0
	}
	return len(e.A[0])
}

// ColsB returns n (number of columns in B and A·B).
func (e Exercise) ColsB() int {
	if len(e.B) == 0 {
		return 0
	}
	return len(e.B[0])
}

// TotalCells returns the total number of output cells m × n.
func (e Exercise) TotalCells() int {
	return e.RowsA() * e.ColsB()
}

// ShapeSummary returns a human-readable dimension equation, e.g. "A (1×1) · B (1×2)  →  A · B (1×2)".
func (e Exercise) ShapeSummary() string {
	return fmt.Sprintf("A (%d×%d) · B (%d×%d)  →  A · B (%d×%d)",
		e.RowsA(), e.InnerDim(), e.InnerDim(), e.ColsB(), e.RowsA(), e.ColsB())
}

// Validate checks that A and B are well-formed rectangular matrices with matching inner dimensions
// within [MinDim, MaxDim].
func (e Exercise) Validate() error {
	m := len(e.A)
	if m < MinDim || m > MaxDim {
		return fmt.Errorf("exercise %d: rows(A)=%d out of range [%d..%d]", e.Number, m, MinDim, MaxDim)
	}
	k := len(e.A[0])
	if k < MinDim || k > MaxDim {
		return fmt.Errorf("exercise %d: cols(A)=%d out of range [%d..%d]", e.Number, k, MinDim, MaxDim)
	}
	for r, row := range e.A {
		if len(row) != k {
			return fmt.Errorf("exercise %d: A row %d has length %d, want %d", e.Number, r, len(row), k)
		}
	}

	if len(e.B) != k {
		return fmt.Errorf("exercise %d: inner dimension mismatch (cols(A)=%d, rows(B)=%d)", e.Number, k, len(e.B))
	}
	n := len(e.B[0])
	if n < MinDim || n > MaxDim {
		return fmt.Errorf("exercise %d: cols(B)=%d out of range [%d..%d]", e.Number, n, MinDim, MaxDim)
	}
	for r, row := range e.B {
		if len(row) != n {
			return fmt.Errorf("exercise %d: B row %d has length %d, want %d", e.Number, r, len(row), n)
		}
	}
	return nil
}

// Result computes the exact product matrix A · B of shape (m × n).
func (e Exercise) Result() [][]int {
	m, k, n := e.RowsA(), e.InnerDim(), e.ColsB()
	res := make([][]int, m)
	for r := 0; r < m; r++ {
		res[r] = make([]int, n)
		for c := 0; c < n; c++ {
			sum := 0
			for i := 0; i < k; i++ {
				sum += e.A[r][i] * e.B[i][c]
			}
			res[r][c] = sum
		}
	}
	return res
}

// CellStepAt computes the detailed dot-product step for output cell (row, col).
func (e Exercise) CellStepAt(row, col int) CellStep {
	k := e.InnerDim()
	sum := 0
	pairParts := make([]string, 0, k)
	prodParts := make([]string, 0, k)

	for i := 0; i < k; i++ {
		aVal := e.A[row][i]
		bVal := e.B[i][col]
		prod := aVal * bVal
		sum += prod

		pairParts = append(pairParts, fmt.Sprintf("(%s×%s)", formatFactor(aVal), formatFactor(bVal)))
		prodParts = append(prodParts, formatSignedTerm(prod, i == 0))
	}

	pairExpr := strings.Join(pairParts, " + ")
	sumExpr := fmt.Sprintf("%d", sum)
	if k > 1 {
		sumExpr = fmt.Sprintf("%s = %d", strings.Join(prodParts, " "), sum)
	}

	var full string
	if k == 1 {
		full = fmt.Sprintf("(r%s of A) · (c%s of B) = %s = %d",
			subscript(row), subscript(col), pairExpr, sum)
	} else {
		full = fmt.Sprintf("(r%s of A) · (c%s of B) = %s = %s",
			subscript(row), subscript(col), pairExpr, sumExpr)
	}

	return CellStep{
		Row:         row,
		Col:         col,
		Value:       sum,
		PairExpr:    pairExpr,
		SumExpr:     sumExpr,
		FullSummary: full,
	}
}

// CellSteps returns all output cell steps in row-major order.
func (e Exercise) CellSteps() []CellStep {
	m, n := e.RowsA(), e.ColsB()
	steps := make([]CellStep, 0, m*n)
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			steps = append(steps, e.CellStepAt(r, c))
		}
	}
	return steps
}

// ValidateExercises validates a slice of matrix multiplication exercises.
func ValidateExercises(exercises []Exercise) error {
	if len(exercises) == 0 {
		return errors.New("matrix multiplication section requires at least one exercise")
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
