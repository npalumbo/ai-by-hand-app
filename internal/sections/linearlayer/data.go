package linearlayer

// DefaultExercises returns a progression of linear layer exercises (y = WX + b)
// from a single neuron (1→1) up to a 3→3 fully connected layer.
func DefaultExercises() []Exercise {
	return []Exercise{
		// Exercise 1: pure scaling with zero bias (1→1)
		{
			Number:  1,
			Concept: "Single neuron without bias (1→1)",
			W:       [][]int{{3}},
			B:       []int{0},
			X:       []int{4},
		},
		// Exercise 2: single neuron with positive bias (1→1)
		{
			Number:  2,
			Concept: "Single neuron with positive bias (1→1)",
			W:       [][]int{{2}},
			B:       []int{3},
			X:       []int{5},
		},
		// Exercise 3 (from the workbook screenshot): W=[3], b=[-1], X=[4] => y=[11]
		{
			Number:  3,
			Concept: "Single neuron with negative bias (1→1)",
			W:       [][]int{{3}},
			B:       []int{-1},
			X:       []int{4},
		},
		// Exercise 4: two inputs to one output neuron (2→1)
		{
			Number:  4,
			Concept: "Two inputs to one neuron (2→1)",
			W:       [][]int{{2, -1}},
			B:       []int{3},
			X:       []int{4, 5},
		},
		// Exercise 5: fan-out from one input to two outputs (1→2)
		{
			Number:  5,
			Concept: "One input to two outputs (1→2)",
			W: [][]int{
				{2},
				{-1},
			},
			B: []int{1, 4},
			X: []int{3},
		},
		// Exercise 6: 2→2 dense layer
		{
			Number:  6,
			Concept: "Dense 2→2 layer",
			W: [][]int{
				{1, 2},
				{-1, 3},
			},
			B: []int{1, -2},
			X: []int{2, 1},
		},
		// Exercise 7: dimensionality reduction (3→2)
		{
			Number:  7,
			Concept: "Dimensionality reduction (3→2)",
			W: [][]int{
				{1, 0, -1},
				{2, 1, 1},
			},
			B: []int{1, -3},
			X: []int{2, 3, 1},
		},
		// Exercise 8: dimensionality expansion (2→3)
		{
			Number:  8,
			Concept: "Dimensionality expansion (2→3)",
			W: [][]int{
				{1, 2},
				{0, -1},
				{3, 1},
			},
			B: []int{-1, 2, 0},
			X: []int{2, 3},
		},
		// Exercise 9: full 3→3 linear layer
		{
			Number:  9,
			Concept: "Full 3→3 linear layer",
			W: [][]int{
				{1, -1, 2},
				{0, 2, 1},
				{-1, 1, 1},
			},
			B: []int{1, -2, 3},
			X: []int{2, 1, -1},
		},
	}
}
