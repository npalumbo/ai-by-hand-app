package main

import (
	"log"

	"ai-by-hand-app/internal/section"
	"ai-by-hand-app/internal/sections/dotproduct"
	"ai-by-hand-app/internal/sections/linearlayer"
	"ai-by-hand-app/internal/sections/matmul"
	"ai-by-hand-app/internal/ui"
)

func main() {
	dotExercises := dotproduct.DefaultExercises()
	if err := dotproduct.ValidateExercises(dotExercises); err != nil {
		log.Fatalf("invalid dot product exercises: %v", err)
	}

	matmulExercises := matmul.DefaultExercises()
	if err := matmul.ValidateExercises(matmulExercises); err != nil {
		log.Fatalf("invalid matrix multiplication exercises: %v", err)
	}

	linearExercises := linearlayer.DefaultExercises()
	if err := linearlayer.ValidateExercises(linearExercises); err != nil {
		log.Fatalf("invalid linear layer exercises: %v", err)
	}

	sections := []section.Section{
		dotproduct.NewSection(dotExercises),
		matmul.NewSection(matmulExercises),
		linearlayer.NewSection(linearExercises),
		// Register future sections here (e.g. activation, softmax, self-attention).
	}

	ui.Run(sections)
}
