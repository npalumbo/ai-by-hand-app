package dotproduct

// DefaultExercises returns the exercises for Section 1 (Dot Product).
// Add up to 17 exercises here, with vectors A and B of equal length (1 to 3 elements).
func DefaultExercises() []Exercise {
	return []Exercise{
		// Exercise 1 (from the workbook screenshot): a = [5], b = [3] => a · b = 15
		{
			Number: 1,
			A:      []int{5},
			B:      []int{3},
		},
		// Sample Exercise 2 (2-element vectors): replace or extend up to 17 exercises
		{
			Number: 2,
			A:      []int{2, 4},
			B:      []int{3, 1},
		},
		// Sample Exercise 3 (3-element vectors): replace or extend up to 17 exercises
		{
			Number: 3,
			A:      []int{1, -2, 3},
			B:      []int{4, 5, 2},
		},
	}
}
