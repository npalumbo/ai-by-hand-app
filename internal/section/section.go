package section

import "fyne.io/fyne/v2"

// Section represents a self-contained interactive topic in the app
// (e.g. Dot Product, Matrix Multiplication, Softmax).
type Section interface {
	ID() string
	Title() string
	Subtitle() string
	BuildUI() fyne.CanvasObject
}
