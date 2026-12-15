package matmul

// DefaultExercises returns a progression of matrix multiplication exercises
// covering shapes from 1×1 up to 3×3 and key properties (outer/inner products,
// matrix-vector transformation, identity, non-commutativity, and rectangular matrices).
func DefaultExercises() []Exercise {
	return []Exercise{
		// Exercise 1 (from the workbook screenshot): (1×1) · (1×2) = (1×2)
		{
			Number:  1,
			Concept: "Scaling a row vector (1×1 · 1×2)",
			A: [][]int{
				{3},
			},
			B: [][]int{
				{5, 2},
			},
		},
		// Exercise 2: simplest 1×1 · 1×1 scalar multiplication
		{
			Number:  2,
			Concept: "1×1 scalar product",
			A: [][]int{
				{4},
			},
			B: [][]int{
				{7},
			},
		},
		// Exercise 3: outer product (2×1 · 1×2 → 2×2)
		{
			Number:  3,
			Concept: "Outer product (column × row → 2×2)",
			A: [][]int{
				{2},
				{3},
			},
			B: [][]int{
				{4, 5},
			},
		},
		// Exercise 4: inner / dot product (1×2 · 2×1 → 1×1)
		{
			Number:  4,
			Concept: "Inner product (row × column → 1×1)",
			A: [][]int{
				{2, 3},
			},
			B: [][]int{
				{4},
				{5},
			},
		},
		// Exercise 5: matrix-vector multiplication (2×2 · 2×1 → 2×1)
		{
			Number:  5,
			Concept: "Matrix–vector product (linear transformation)",
			A: [][]int{
				{1, 2},
				{3, 4},
			},
			B: [][]int{
				{2},
				{1},
			},
		},
		// Exercise 6: identity matrix (A · I = A)
		{
			Number:  6,
			Concept: "Identity matrix (A · I = A)",
			A: [][]int{
				{1, 2},
				{3, 4},
			},
			B: [][]int{
				{1, 0},
				{0, 1},
			},
		},
		// Exercise 7: general 2×2 with zero and negative entries
		{
			Number:  7,
			Concept: "General 2×2 product (A · B)",
			A: [][]int{
				{1, 2},
				{0, 3},
			},
			B: [][]int{
				{2, -1},
				{4, 1},
			},
		},
		// Exercise 8: same two matrices as Exercise 7 in reversed order (B · A ≠ A · B)
		{
			Number:  8,
			Concept: "Non-commutativity (reversed order from Ex. 7)",
			A: [][]int{
				{2, -1},
				{4, 1},
			},
			B: [][]int{
				{1, 2},
				{0, 3},
			},
		},
		// Exercise 9: rectangular contraction (2×3 · 3×2 → 2×2)
		{
			Number:  9,
			Concept: "Rectangular contraction (2×3 · 3×2 → 2×2)",
			A: [][]int{
				{1, 2, 0},
				{3, -1, 2},
			},
			B: [][]int{
				{2, 1},
				{0, 3},
				{4, -1},
			},
		},
		// Exercise 10: rectangular expansion (3×2 · 2×3 → 3×3)
		{
			Number:  10,
			Concept: "Rectangular expansion (3×2 · 2×3 → 3×3)",
			A: [][]int{
				{1, 0},
				{2, -1},
				{0, 3},
			},
			B: [][]int{
				{2, 1, -1},
				{1, 3, 2},
			},
		},
		// Exercise 11: full 3×3 matrix multiplication
		{
			Number:  11,
			Concept: "Full 3×3 matrix multiplication",
			A: [][]int{
				{1, 0, 2},
				{-1, 3, 1},
				{2, 1, 0},
			},
			B: [][]int{
				{2, 1, 0},
				{0, -1, 2},
				{1, 0, 3},
			},
		},
	}
}
