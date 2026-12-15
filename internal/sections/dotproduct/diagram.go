package dotproduct

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// ResultState controls the visual styling of the a · b result cell.
type ResultState int

const (
	ResultNeutral ResultState = iota
	ResultCorrect
	ResultIncorrect
	ResultRevealed
)

var (
	colorCardBg       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colorCardBorder   = color.NRGBA{R: 224, G: 226, B: 230, A: 255}
	colorCellBg       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colorCellBorder   = color.NRGBA{R: 90, G: 95, B: 105, A: 255}
	colorActiveBg     = color.NRGBA{R: 219, G: 234, B: 254, A: 255}
	colorActiveBorder = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	colorDoneBg       = color.NRGBA{R: 241, G: 245, B: 249, A: 255}
	colorPeachBg      = color.NRGBA{R: 252, G: 228, B: 214, A: 255}
	colorCorrectBg    = color.NRGBA{R: 217, G: 242, B: 224, A: 255}
	colorCorrectBdr   = color.NRGBA{R: 22, G: 163, B: 74, A: 255}
	colorWrongBg      = color.NRGBA{R: 254, G: 226, B: 226, A: 255}
	colorWrongBdr     = color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	colorInk          = color.NRGBA{R: 45, G: 50, B: 58, A: 255}
	colorAnnotation   = color.NRGBA{R: 100, G: 116, B: 139, A: 255}
	colorPlaceholder  = color.NRGBA{R: 156, G: 163, B: 175, A: 255}
)

const (
	cellSize    float32 = 56
	cellGap     float32 = 4
	resultGap   float32 = 16
	labelHeight float32 = 24
	labelWidth  float32 = 28
	annotWidth  float32 = 28
	annotGap    float32 = 8
	cardPad     float32 = 24
)

// DiagramWidget renders the workbook-style dot product grid:
// vector a vertically above the result cell, vector b horizontally to its left,
// and the peach a · b result box at their intersection.
type DiagramWidget struct {
	widget.BaseWidget

	exercise    Exercise
	activeIndex int // 0-based active element pair, or -1 if none
	resultText  string
	resultState ResultState
}

// NewDiagramWidget creates a new dot-product diagram widget for the given exercise.
func NewDiagramWidget(ex Exercise) *DiagramWidget {
	d := &DiagramWidget{
		exercise:    ex,
		activeIndex: -1,
		resultText:  "?",
		resultState: ResultNeutral,
	}
	d.ExtendBaseWidget(d)
	return d
}

// SetExercise resets the diagram to display a new exercise.
func (d *DiagramWidget) SetExercise(ex Exercise) {
	d.exercise = ex
	d.activeIndex = -1
	d.resultText = "?"
	d.resultState = ResultNeutral
	d.Refresh()
}

// SetActiveIndex highlights pair (a[idx], b[idx]). Pass -1 to clear highlighting.
func (d *DiagramWidget) SetActiveIndex(idx int) {
	d.activeIndex = idx
	d.Refresh()
}

// SetResult updates the displayed text and highlight state inside the a · b box.
func (d *DiagramWidget) SetResult(text string, state ResultState) {
	if text == "" {
		text = "?"
	}
	d.resultText = text
	d.resultState = state
	d.Refresh()
}

// CreateRenderer implements fyne.Widget.
func (d *DiagramWidget) CreateRenderer() fyne.WidgetRenderer {
	cardBg := canvas.NewRectangle(colorCardBg)
	cardBg.StrokeColor = colorCardBorder
	cardBg.StrokeWidth = 1.5
	cardBg.CornerRadius = 10

	aLabel := newLabel("a")
	bLabel := newLabel("b")
	resLabel := newLabel("a · b")

	r := &diagramRenderer{
		widget:   d,
		cardBg:   cardBg,
		aLabel:   aLabel,
		bLabel:   bLabel,
		resLabel: resLabel,
		resBox:   newBox(colorPeachBg, colorCellBorder),
		resText:  newCellText("?"),
	}

	objects := []fyne.CanvasObject{cardBg, aLabel, bLabel, resLabel, r.resBox, r.resText}
	for i := 0; i < MaxVectorLen; i++ {
		r.aBoxes[i] = newBox(colorCellBg, colorCellBorder)
		r.aTexts[i] = newCellText("")
		r.aAnnots[i] = newAnnotation("a" + subscript(i))
		r.bBoxes[i] = newBox(colorCellBg, colorCellBorder)
		r.bTexts[i] = newCellText("")
		r.bAnnots[i] = newAnnotation("b" + subscript(i))
		objects = append(objects, r.aBoxes[i], r.aTexts[i], r.aAnnots[i], r.bBoxes[i], r.bTexts[i], r.bAnnots[i])
	}
	r.objects = objects
	r.sync()
	return r
}

type diagramRenderer struct {
	widget *DiagramWidget

	cardBg   *canvas.Rectangle
	aLabel   *canvas.Text
	bLabel   *canvas.Text
	resLabel *canvas.Text

	aBoxes  [MaxVectorLen]*canvas.Rectangle
	aTexts  [MaxVectorLen]*canvas.Text
	aAnnots [MaxVectorLen]*canvas.Text
	bBoxes  [MaxVectorLen]*canvas.Rectangle
	bTexts  [MaxVectorLen]*canvas.Text
	bAnnots [MaxVectorLen]*canvas.Text

	resBox  *canvas.Rectangle
	resText *canvas.Text

	objects []fyne.CanvasObject
}

func (r *diagramRenderer) MinSize() fyne.Size {
	// Size the card to comfortably fit up to MaxVectorLen (3) elements without jumping.
	maxSpan := float32(MaxVectorLen)*cellSize + float32(MaxVectorLen-1)*cellGap
	w := cardPad*2 + labelWidth + cellGap + maxSpan + resultGap + cellSize + annotGap + annotWidth
	h := cardPad*2 + labelHeight + cellGap + maxSpan + resultGap + cellSize + cellGap + labelHeight
	return fyne.NewSize(w, h)
}

func (r *diagramRenderer) Layout(size fyne.Size) {
	r.cardBg.Move(fyne.NewPos(0, 0))
	r.cardBg.Resize(size)

	n := r.widget.exercise.Len()
	if n < MinVectorLen {
		n = MinVectorLen
	}
	if n > MaxVectorLen {
		n = MaxVectorLen
	}

	vecSpan := float32(n)*cellSize + float32(n-1)*cellGap
	contentW := labelWidth + cellGap + vecSpan + resultGap + cellSize + annotGap + annotWidth
	contentH := labelHeight + cellGap + vecSpan + resultGap + cellSize + cellGap + labelHeight

	// Center the active diagram cleanly inside the card.
	originX := (size.Width - contentW) / 2
	originY := (size.Height - contentH) / 2

	colAX := originX + labelWidth + cellGap + vecSpan + resultGap
	rowBY := originY + labelHeight + cellGap + vecSpan + resultGap

	// Label "a" centered above the column vector.
	aLabelSize := r.aLabel.MinSize()
	r.aLabel.Move(fyne.NewPos(colAX+(cellSize-aLabelSize.Width)/2, originY+(labelHeight-aLabelSize.Height)/2))
	r.aLabel.Resize(aLabelSize)

	// Column vector a boxes (top to bottom) with a₁, a₂, ... annotated to the right.
	aStartY := originY + labelHeight + cellGap
	for i := 0; i < n; i++ {
		y := aStartY + float32(i)*(cellSize+cellGap)
		positionCell(r.aBoxes[i], r.aTexts[i], colAX, y)

		annotSize := r.aAnnots[i].MinSize()
		r.aAnnots[i].Move(fyne.NewPos(colAX+cellSize+annotGap, y+(cellSize-annotSize.Height)/2))
		r.aAnnots[i].Resize(annotSize)
	}

	// Label "b" vertically centered to the left of the row vector.
	bLabelSize := r.bLabel.MinSize()
	r.bLabel.Move(fyne.NewPos(originX+labelWidth-bLabelSize.Width-4, rowBY+(cellSize-bLabelSize.Height)/2))
	r.bLabel.Resize(bLabelSize)

	// Row vector b boxes (left to right) with b₁, b₂, ... annotated below.
	bStartX := originX + labelWidth + cellGap
	bottomLabelY := rowBY + cellSize + cellGap
	for i := 0; i < n; i++ {
		x := bStartX + float32(i)*(cellSize+cellGap)
		positionCell(r.bBoxes[i], r.bTexts[i], x, rowBY)

		annotSize := r.bAnnots[i].MinSize()
		r.bAnnots[i].Move(fyne.NewPos(x+(cellSize-annotSize.Width)/2, bottomLabelY+(labelHeight-annotSize.Height)/2))
		r.bAnnots[i].Resize(annotSize)
	}

	// Intersection result cell a · b.
	positionCell(r.resBox, r.resText, colAX, rowBY)

	// Label "a · b" centered below the result cell.
	resLabelSize := r.resLabel.MinSize()
	r.resLabel.Move(fyne.NewPos(colAX+(cellSize-resLabelSize.Width)/2, bottomLabelY+(labelHeight-resLabelSize.Height)/2))
	r.resLabel.Resize(resLabelSize)
}

func (r *diagramRenderer) Refresh() {
	r.sync()
	r.Layout(r.widget.Size())
	canvas.Refresh(r.widget)
}

func (r *diagramRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *diagramRenderer) Destroy() {}

func (r *diagramRenderer) sync() {
	ex := r.widget.exercise
	n := ex.Len()
	active := r.widget.activeIndex

	for i := 0; i < MaxVectorLen; i++ {
		if i < n {
			r.aBoxes[i].Show()
			r.aTexts[i].Show()
			r.aAnnots[i].Show()
			r.bBoxes[i].Show()
			r.bTexts[i].Show()
			r.bAnnots[i].Show()

			r.aTexts[i].Text = strconv.Itoa(ex.A[i])
			r.bTexts[i].Text = strconv.Itoa(ex.B[i])

			bg := colorCellBg
			border := colorCellBorder
			strokeWidth := float32(1.5)
			annotColor := colorAnnotation
			annotBold := false
			if active >= 0 {
				if i == active {
					bg = colorActiveBg
					border = colorActiveBorder
					strokeWidth = 2.5
					annotColor = colorActiveBorder
					annotBold = true
				} else if i < active {
					bg = colorDoneBg
				}
			}

			styleBox(r.aBoxes[i], bg, border, strokeWidth)
			styleBox(r.bBoxes[i], bg, border, strokeWidth)
			styleAnnotation(r.aAnnots[i], annotColor, annotBold)
			styleAnnotation(r.bAnnots[i], annotColor, annotBold)
			r.aTexts[i].Refresh()
			r.bTexts[i].Refresh()
		} else {
			r.aBoxes[i].Hide()
			r.aTexts[i].Hide()
			r.aAnnots[i].Hide()
			r.bBoxes[i].Hide()
			r.bTexts[i].Hide()
			r.bAnnots[i].Hide()
		}
	}

	r.resText.Text = r.widget.resultText
	if r.widget.resultText == "?" {
		r.resText.Color = colorPlaceholder
	} else {
		r.resText.Color = colorInk
	}

	switch r.widget.resultState {
	case ResultCorrect:
		styleBox(r.resBox, colorCorrectBg, colorCorrectBdr, 2.5)
	case ResultIncorrect:
		styleBox(r.resBox, colorWrongBg, colorWrongBdr, 2.5)
	case ResultRevealed:
		styleBox(r.resBox, colorPeachBg, colorActiveBorder, 2.0)
	default:
		styleBox(r.resBox, colorPeachBg, colorCellBorder, 1.5)
	}
	r.resText.Refresh()
}

func newBox(fill, border color.Color) *canvas.Rectangle {
	rect := canvas.NewRectangle(fill)
	rect.StrokeColor = border
	rect.StrokeWidth = 1.5
	rect.CornerRadius = 3
	return rect
}

func newCellText(val string) *canvas.Text {
	t := canvas.NewText(val, colorInk)
	t.TextSize = 22
	t.Alignment = fyne.TextAlignCenter
	return t
}

func newLabel(val string) *canvas.Text {
	t := canvas.NewText(val, colorInk)
	t.TextSize = 17
	t.TextStyle = fyne.TextStyle{Bold: true}
	t.Alignment = fyne.TextAlignCenter
	return t
}

func newAnnotation(val string) *canvas.Text {
	t := canvas.NewText(val, colorAnnotation)
	t.TextSize = 14
	t.Alignment = fyne.TextAlignCenter
	return t
}

func styleAnnotation(t *canvas.Text, c color.Color, bold bool) {
	t.Color = c
	t.TextStyle = fyne.TextStyle{Bold: bold}
	t.Refresh()
}

func styleBox(rect *canvas.Rectangle, fill, border color.Color, width float32) {
	rect.FillColor = fill
	rect.StrokeColor = border
	rect.StrokeWidth = width
	rect.Refresh()
}

func positionCell(box *canvas.Rectangle, text *canvas.Text, x, y float32) {
	box.Move(fyne.NewPos(x, y))
	box.Resize(fyne.NewSize(cellSize, cellSize))

	ts := text.MinSize()
	text.Move(fyne.NewPos(x+(cellSize-ts.Width)/2, y+(cellSize-ts.Height)/2))
	text.Resize(ts)
}
