package matmul

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// CellState controls the visual styling of each output cell in A · B.
type CellState int

const (
	CellEmpty CellState = iota
	CellPreview
	CellCorrect
	CellIncorrect
	CellRevealed
)

var (
	colorCardBg       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colorCardBorder   = color.NRGBA{R: 224, G: 226, B: 230, A: 255}
	colorCellBg       = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	colorCellBorder   = color.NRGBA{R: 90, G: 95, B: 105, A: 255}
	colorActiveBg     = color.NRGBA{R: 219, G: 234, B: 254, A: 255}
	colorActiveBorder = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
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
	cellSize      float32 = 48
	cellGap       float32 = 3
	matrixGap     float32 = 18
	titleHeight   float32 = 22
	titleWidth    float32 = 24
	annotSizeBox  float32 = 20
	annotGap      float32 = 6
	cardPad       float32 = 20
	minCardWidth  float32 = 340
	minCardHeight float32 = 210
)

// DiagramWidget renders the workbook-style matrix multiplication layout:
// matrix A (m×k) on the left, matrix B (k×n) on top, and A · B (m×n) at their intersection.
// Clicking any cell in A · B selects it via OnSelectCell.
type DiagramWidget struct {
	widget.BaseWidget

	exercise     Exercise
	activeRow    int // 0-based active row in A and A·B, or -1
	activeCol    int // 0-based active col in B and A·B, or -1
	cellText     [MaxDim][MaxDim]string
	cellState    [MaxDim][MaxDim]CellState
	OnSelectCell func(row, col int)
}

// NewDiagramWidget creates a new matrix multiplication diagram widget.
func NewDiagramWidget(ex Exercise) *DiagramWidget {
	d := &DiagramWidget{
		exercise:  ex,
		activeRow: 0,
		activeCol: 0,
	}
	d.resetCells()
	d.ExtendBaseWidget(d)
	return d
}

// SetExercise loads a new exercise and resets all output cells.
func (d *DiagramWidget) SetExercise(ex Exercise) {
	d.exercise = ex
	d.activeRow = 0
	d.activeCol = 0
	d.resetCells()
	d.Refresh()
}

// SetActiveCell highlights row r of A, col c of B, and focuses cell (r, c) of A · B.
func (d *DiagramWidget) SetActiveCell(row, col int) {
	d.activeRow = row
	d.activeCol = col
	d.Refresh()
}

// SetCell updates a single cell's displayed value and visual state inside A · B.
func (d *DiagramWidget) SetCell(row, col int, text string, state CellState) {
	if row < 0 || row >= MaxDim || col < 0 || col >= MaxDim {
		return
	}
	d.cellText[row][col] = text
	d.cellState[row][col] = state
	d.Refresh()
}

// Tapped implements fyne.Tappable so clicking a cell in A · B selects it.
func (d *DiagramWidget) Tapped(ev *fyne.PointEvent) {
	if d.OnSelectCell == nil {
		return
	}
	m, k, n := d.dims()
	geom := computeLayout(d.Size(), m, k, n)

	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			x := geom.resX + float32(c)*(cellSize+cellGap)
			y := geom.resY + float32(r)*(cellSize+cellGap)
			if ev.Position.X >= x && ev.Position.X <= x+cellSize &&
				ev.Position.Y >= y && ev.Position.Y <= y+cellSize {
				d.OnSelectCell(r, c)
				return
			}
		}
	}
}

func (d *DiagramWidget) resetCells() {
	for r := 0; r < MaxDim; r++ {
		for c := 0; c < MaxDim; c++ {
			d.cellText[r][c] = ""
			d.cellState[r][c] = CellEmpty
		}
	}
}

func (d *DiagramWidget) dims() (m, k, n int) {
	m = clampDim(d.exercise.RowsA())
	k = clampDim(d.exercise.InnerDim())
	n = clampDim(d.exercise.ColsB())
	return m, k, n
}

// CreateRenderer implements fyne.Widget.
func (d *DiagramWidget) CreateRenderer() fyne.WidgetRenderer {
	cardBg := canvas.NewRectangle(colorCardBg)
	cardBg.StrokeColor = colorCardBorder
	cardBg.StrokeWidth = 1.5
	cardBg.CornerRadius = 10

	r := &diagramRenderer{
		widget:   d,
		cardBg:   cardBg,
		aLabel:   newLabel("A"),
		bLabel:   newLabel("B"),
		resLabel: newLabel("A · B"),
	}

	objects := []fyne.CanvasObject{cardBg, r.aLabel, r.bLabel, r.resLabel}

	for i := 0; i < MaxDim; i++ {
		r.rowAnnots[i] = newAnnotation("r" + subscript(i))
		r.colAnnots[i] = newAnnotation("c" + subscript(i))
		objects = append(objects, r.rowAnnots[i], r.colAnnots[i])
	}

	for row := 0; row < MaxDim; row++ {
		for col := 0; col < MaxDim; col++ {
			r.aBoxes[row][col] = newBox(colorCellBg, colorCellBorder)
			r.aTexts[row][col] = newCellText("")
			r.bBoxes[row][col] = newBox(colorCellBg, colorCellBorder)
			r.bTexts[row][col] = newCellText("")
			r.resBoxes[row][col] = newBox(colorPeachBg, colorCellBorder)
			r.resTexts[row][col] = newCellText("")
			objects = append(objects,
				r.aBoxes[row][col], r.aTexts[row][col],
				r.bBoxes[row][col], r.bTexts[row][col],
				r.resBoxes[row][col], r.resTexts[row][col],
			)
		}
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

	rowAnnots [MaxDim]*canvas.Text
	colAnnots [MaxDim]*canvas.Text

	aBoxes   [MaxDim][MaxDim]*canvas.Rectangle
	aTexts   [MaxDim][MaxDim]*canvas.Text
	bBoxes   [MaxDim][MaxDim]*canvas.Rectangle
	bTexts   [MaxDim][MaxDim]*canvas.Text
	resBoxes [MaxDim][MaxDim]*canvas.Rectangle
	resTexts [MaxDim][MaxDim]*canvas.Text

	objects []fyne.CanvasObject
}

type layoutGeom struct {
	originX, originY float32
	aX, aY           float32
	bX, bY           float32
	resX, resY       float32
	aW, aH           float32
	bW, bH           float32
	resW, resH       float32
}

func computeLayout(size fyne.Size, m, k, n int) layoutGeom {
	aW := span(k)
	aH := span(m)
	bW := span(n)
	bH := span(k)
	resW := bW
	resH := aH

	leftChrome := titleWidth + annotGap + annotSizeBox + annotGap
	topChrome := titleHeight + annotGap + annotSizeBox + annotGap
	bottomChrome := annotGap + titleHeight

	contentW := leftChrome + aW + matrixGap + resW
	contentH := topChrome + bH + matrixGap + resH + bottomChrome

	originX := (size.Width - contentW) / 2
	originY := (size.Height - contentH) / 2

	aX := originX + leftChrome
	bY := originY + topChrome
	resX := aX + aW + matrixGap
	resY := bY + bH + matrixGap

	return layoutGeom{
		originX: originX,
		originY: originY,
		aX:      aX,
		aY:      resY,
		bX:      resX,
		bY:      bY,
		resX:    resX,
		resY:    resY,
		aW:      aW,
		aH:      aH,
		bW:      bW,
		bH:      bH,
		resW:    resW,
		resH:    resH,
	}
}

func (r *diagramRenderer) MinSize() fyne.Size {
	m, k, n := r.widget.dims()
	leftChrome := titleWidth + annotGap + annotSizeBox + annotGap
	topChrome := titleHeight + annotGap + annotSizeBox + annotGap
	bottomChrome := annotGap + titleHeight

	w := cardPad*2 + leftChrome + span(k) + matrixGap + span(n)
	h := cardPad*2 + topChrome + span(k) + matrixGap + span(m) + bottomChrome

	if w < minCardWidth {
		w = minCardWidth
	}
	if h < minCardHeight {
		h = minCardHeight
	}
	return fyne.NewSize(w, h)
}

func (r *diagramRenderer) Layout(size fyne.Size) {
	r.cardBg.Move(fyne.NewPos(0, 0))
	r.cardBg.Resize(size)

	m, k, n := r.widget.dims()
	g := computeLayout(size, m, k, n)

	// Label "B" centered above matrix B.
	bLblSize := r.bLabel.MinSize()
	r.bLabel.Move(fyne.NewPos(g.bX+(g.bW-bLblSize.Width)/2, g.originY+(titleHeight-bLblSize.Height)/2))
	r.bLabel.Resize(bLblSize)

	// Column annotations c₁, c₂, ... directly above each column of B.
	colAnnotY := g.originY + titleHeight + annotGap
	for c := 0; c < n; c++ {
		cx := g.bX + float32(c)*(cellSize+cellGap)
		as := r.colAnnots[c].MinSize()
		r.colAnnots[c].Move(fyne.NewPos(cx+(cellSize-as.Width)/2, colAnnotY+(annotSizeBox-as.Height)/2))
		r.colAnnots[c].Resize(as)
	}

	// Matrix B cells (k rows × n cols).
	for row := 0; row < k; row++ {
		for col := 0; col < n; col++ {
			x := g.bX + float32(col)*(cellSize+cellGap)
			y := g.bY + float32(row)*(cellSize+cellGap)
			positionCell(r.bBoxes[row][col], r.bTexts[row][col], x, y)
		}
	}

	// Label "A" vertically centered to the left of matrix A.
	aLblSize := r.aLabel.MinSize()
	r.aLabel.Move(fyne.NewPos(g.originX+(titleWidth-aLblSize.Width)/2, g.aY+(g.aH-aLblSize.Height)/2))
	r.aLabel.Resize(aLblSize)

	// Row annotations r₁, r₂, ... directly to the left of each row of A.
	rowAnnotX := g.originX + titleWidth + annotGap
	for row := 0; row < m; row++ {
		ry := g.aY + float32(row)*(cellSize+cellGap)
		as := r.rowAnnots[row].MinSize()
		r.rowAnnots[row].Move(fyne.NewPos(rowAnnotX+(annotSizeBox-as.Width)/2, ry+(cellSize-as.Height)/2))
		r.rowAnnots[row].Resize(as)
	}

	// Matrix A cells (m rows × k cols).
	for row := 0; row < m; row++ {
		for col := 0; col < k; col++ {
			x := g.aX + float32(col)*(cellSize+cellGap)
			y := g.aY + float32(row)*(cellSize+cellGap)
			positionCell(r.aBoxes[row][col], r.aTexts[row][col], x, y)
		}
	}

	// Result matrix A · B cells (m rows × n cols).
	for row := 0; row < m; row++ {
		for col := 0; col < n; col++ {
			x := g.resX + float32(col)*(cellSize+cellGap)
			y := g.resY + float32(row)*(cellSize+cellGap)
			positionCell(r.resBoxes[row][col], r.resTexts[row][col], x, y)
		}
	}

	// Label "A · B" centered below the result matrix.
	resLblSize := r.resLabel.MinSize()
	r.resLabel.Move(fyne.NewPos(g.resX+(g.resW-resLblSize.Width)/2, g.resY+g.resH+annotGap+(titleHeight-resLblSize.Height)/2))
	r.resLabel.Resize(resLblSize)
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
	m, k, n := r.widget.dims()
	activeRow := r.widget.activeRow
	activeCol := r.widget.activeCol

	// Row annotations for A.
	for row := 0; row < MaxDim; row++ {
		if row < m {
			r.rowAnnots[row].Show()
			if row == activeRow {
				styleAnnotation(r.rowAnnots[row], colorActiveBorder, true)
			} else {
				styleAnnotation(r.rowAnnots[row], colorAnnotation, false)
			}
		} else {
			r.rowAnnots[row].Hide()
		}
	}

	// Column annotations for B.
	for col := 0; col < MaxDim; col++ {
		if col < n {
			r.colAnnots[col].Show()
			if col == activeCol {
				styleAnnotation(r.colAnnots[col], colorActiveBorder, true)
			} else {
				styleAnnotation(r.colAnnots[col], colorAnnotation, false)
			}
		} else {
			r.colAnnots[col].Hide()
		}
	}

	// Matrix A cells.
	for row := 0; row < MaxDim; row++ {
		for col := 0; col < MaxDim; col++ {
			if row < m && col < k {
				r.aBoxes[row][col].Show()
				r.aTexts[row][col].Show()
				r.aTexts[row][col].Text = strconv.Itoa(ex.A[row][col])
				r.aTexts[row][col].Refresh()

				if row == activeRow {
					styleBox(r.aBoxes[row][col], colorActiveBg, colorActiveBorder, 2.0)
				} else {
					styleBox(r.aBoxes[row][col], colorCellBg, colorCellBorder, 1.5)
				}
			} else {
				r.aBoxes[row][col].Hide()
				r.aTexts[row][col].Hide()
			}
		}
	}

	// Matrix B cells.
	for row := 0; row < MaxDim; row++ {
		for col := 0; col < MaxDim; col++ {
			if row < k && col < n {
				r.bBoxes[row][col].Show()
				r.bTexts[row][col].Show()
				r.bTexts[row][col].Text = strconv.Itoa(ex.B[row][col])
				r.bTexts[row][col].Refresh()

				if col == activeCol {
					styleBox(r.bBoxes[row][col], colorActiveBg, colorActiveBorder, 2.0)
				} else {
					styleBox(r.bBoxes[row][col], colorCellBg, colorCellBorder, 1.5)
				}
			} else {
				r.bBoxes[row][col].Hide()
				r.bTexts[row][col].Hide()
			}
		}
	}

	// Result matrix A · B cells.
	for row := 0; row < MaxDim; row++ {
		for col := 0; col < MaxDim; col++ {
			if row < m && col < n {
				r.resBoxes[row][col].Show()
				r.resTexts[row][col].Show()

				txt := r.widget.cellText[row][col]
				state := r.widget.cellState[row][col]
				isActive := row == activeRow && col == activeCol

				if txt == "" {
					r.resTexts[row][col].Text = ""
					r.resTexts[row][col].Color = colorPlaceholder
				} else {
					r.resTexts[row][col].Text = txt
					r.resTexts[row][col].Color = colorInk
				}
				r.resTexts[row][col].Refresh()

				fill := colorPeachBg
				border := colorCellBorder
				stroke := float32(1.5)

				switch state {
				case CellCorrect:
					fill = colorCorrectBg
					border = colorCorrectBdr
					stroke = 2.0
				case CellIncorrect:
					fill = colorWrongBg
					border = colorWrongBdr
					stroke = 2.0
				case CellRevealed:
					fill = colorPeachBg
					border = colorCellBorder
					stroke = 1.5
				}

				if isActive {
					border = colorActiveBorder
					stroke = 2.5
				}
				styleBox(r.resBoxes[row][col], fill, border, stroke)
			} else {
				r.resBoxes[row][col].Hide()
				r.resTexts[row][col].Hide()
			}
		}
	}
}

func span(count int) float32 {
	return float32(count)*cellSize + float32(count-1)*cellGap
}

func clampDim(v int) int {
	if v < MinDim {
		return MinDim
	}
	if v > MaxDim {
		return MaxDim
	}
	return v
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
	t.TextSize = 19
	t.Alignment = fyne.TextAlignCenter
	return t
}

func newLabel(val string) *canvas.Text {
	t := canvas.NewText(val, colorInk)
	t.TextSize = 16
	t.TextStyle = fyne.TextStyle{Bold: true}
	t.Alignment = fyne.TextAlignCenter
	return t
}

func newAnnotation(val string) *canvas.Text {
	t := canvas.NewText(val, colorAnnotation)
	t.TextSize = 13
	t.Alignment = fyne.TextAlignCenter
	return t
}

func styleBox(rect *canvas.Rectangle, fill, border color.Color, width float32) {
	rect.FillColor = fill
	rect.StrokeColor = border
	rect.StrokeWidth = width
	rect.Refresh()
}

func styleAnnotation(t *canvas.Text, c color.Color, bold bool) {
	t.Color = c
	t.TextStyle = fyne.TextStyle{Bold: bold}
	t.Refresh()
}

func positionCell(box *canvas.Rectangle, text *canvas.Text, x, y float32) {
	box.Move(fyne.NewPos(x, y))
	box.Resize(fyne.NewSize(cellSize, cellSize))

	ts := text.MinSize()
	text.Move(fyne.NewPos(x+(cellSize-ts.Width)/2, y+(cellSize-ts.Height)/2))
	text.Resize(ts)
}
