package linearlayer

import (
	"image/color"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// CellState controls the visual styling of each output neuron y[i].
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
	colorBiasBg       = color.NRGBA{R: 229, G: 231, B: 235, A: 255}
	colorCellBorder   = color.NRGBA{R: 90, G: 95, B: 105, A: 255}
	colorActiveBg     = color.NRGBA{R: 219, G: 234, B: 254, A: 255}
	colorActiveBiasBg = color.NRGBA{R: 191, G: 219, B: 254, A: 255}
	colorActiveBorder = color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	colorPeachBg      = color.NRGBA{R: 252, G: 228, B: 214, A: 255}
	colorCorrectBg    = color.NRGBA{R: 217, G: 242, B: 224, A: 255}
	colorCorrectBdr   = color.NRGBA{R: 22, G: 163, B: 74, A: 255}
	colorWrongBg      = color.NRGBA{R: 254, G: 226, B: 226, A: 255}
	colorWrongBdr     = color.NRGBA{R: 220, G: 38, B: 38, A: 255}
	colorEdge         = color.NRGBA{R: 148, G: 163, B: 184, A: 255}
	colorInk          = color.NRGBA{R: 45, G: 50, B: 58, A: 255}
)

const (
	cellSize      float32 = 46
	cellGap       float32 = 2
	matrixGap     float32 = 18
	labelHeight   float32 = 22
	oneHeight     float32 = 24
	yLabelWidth   float32 = 28
	formulaGap    float32 = 18
	formulaHeight float32 = 24
	graphGap      float32 = 18
	nodeSize      float32 = 46
	nodeGap       float32 = 28
	layerGap      float32 = 44
	graphLblWidth float32 = 24
	cardPad       float32 = 22
	minCardWidth  float32 = 380
)

// DiagramWidget renders both the augmented matrix multiplication view
// ([W | b] · [X | 1] = y) and the corresponding fully-connected neural network
// graph (X nodes connected to y nodes) in a single workbook card.
type DiagramWidget struct {
	widget.BaseWidget

	exercise       Exercise
	activeOut      int // 0-based active output neuron index, or -1
	outText        [MaxDim]string
	outState       [MaxDim]CellState
	OnSelectNeuron func(index int)
}

// NewDiagramWidget creates a new linear-layer diagram widget.
func NewDiagramWidget(ex Exercise) *DiagramWidget {
	d := &DiagramWidget{
		exercise:  ex,
		activeOut: 0,
	}
	d.resetOutputs()
	d.ExtendBaseWidget(d)
	return d
}

// SetExercise loads a new exercise and resets all output cells.
func (d *DiagramWidget) SetExercise(ex Exercise) {
	d.exercise = ex
	d.activeOut = 0
	d.resetOutputs()
	d.Refresh()
}

// SetActiveNeuron highlights row idx of [W | b], column [X | 1], output y[idx],
// and all incoming graph edges feeding y[idx].
func (d *DiagramWidget) SetActiveNeuron(idx int) {
	d.activeOut = idx
	d.Refresh()
}

// SetOutput updates output neuron i's displayed value and visual state in both matrix and graph.
func (d *DiagramWidget) SetOutput(idx int, text string, state CellState) {
	if idx < 0 || idx >= MaxDim {
		return
	}
	d.outText[idx] = text
	d.outState[idx] = state
	d.Refresh()
}

// Tapped implements fyne.Tappable so clicking either a y box or a y node selects that neuron.
func (d *DiagramWidget) Tapped(ev *fyne.PointEvent) {
	if d.OnSelectNeuron == nil {
		return
	}
	inDim, outDim := d.dims()
	g := computeGeom(d.Size(), inDim, outDim)

	// Hit-test y boxes in the matrix view.
	for i := 0; i < outDim; i++ {
		bx := g.yX
		by := g.yY + float32(i)*(cellSize+cellGap)
		if ev.Position.X >= bx && ev.Position.X <= bx+cellSize &&
			ev.Position.Y >= by && ev.Position.Y <= by+cellSize {
			d.OnSelectNeuron(i)
			return
		}
	}

	// Hit-test y circular nodes in the neural network graph.
	radius := nodeSize / 2
	for i := 0; i < outDim; i++ {
		cx := g.graphYStartX + float32(i)*(nodeSize+nodeGap) + radius
		cy := g.graphYY + radius
		dx := float64(ev.Position.X - cx)
		dy := float64(ev.Position.Y - cy)
		if math.Hypot(dx, dy) <= float64(radius) {
			d.OnSelectNeuron(i)
			return
		}
	}
}

func (d *DiagramWidget) resetOutputs() {
	for i := 0; i < MaxDim; i++ {
		d.outText[i] = ""
		d.outState[i] = CellEmpty
	}
}

func (d *DiagramWidget) dims() (inDim, outDim int) {
	return clampDim(d.exercise.InDim()), clampDim(d.exercise.OutDim())
}

// CreateRenderer implements fyne.Widget.
func (d *DiagramWidget) CreateRenderer() fyne.WidgetRenderer {
	cardBg := canvas.NewRectangle(colorCardBg)
	cardBg.StrokeColor = colorCardBorder
	cardBg.StrokeWidth = 1.5
	cardBg.CornerRadius = 10

	formulaText := canvas.NewText("y = [W | b] · [X | 1] = WX + b", colorInk)
	formulaText.TextSize = 15
	formulaText.TextStyle = fyne.TextStyle{Bold: true}
	formulaText.Alignment = fyne.TextAlignCenter

	oneText := canvas.NewText("1", colorInk)
	oneText.TextSize = 14
	oneText.TextStyle = fyne.TextStyle{Bold: true}
	oneText.Alignment = fyne.TextAlignCenter

	r := &diagramRenderer{
		widget:      d,
		cardBg:      cardBg,
		wLabel:      newLabel("W"),
		bLabel:      newLabel("b"),
		xLabel:      newLabel("X"),
		oneText:     oneText,
		formulaText: formulaText,
		graphXLabel: newLabel("X"),
		graphYLabel: newLabel("y"),
	}

	objects := []fyne.CanvasObject{
		cardBg, r.wLabel, r.bLabel, r.xLabel, oneText, formulaText, r.graphXLabel, r.graphYLabel,
	}

	// Matrix W, b, X, y boxes.
	for row := 0; row < MaxDim; row++ {
		for col := 0; col < MaxDim; col++ {
			r.wBoxes[row][col] = newBox(colorCellBg, colorCellBorder)
			r.wTexts[row][col] = newCellText("")
			objects = append(objects, r.wBoxes[row][col], r.wTexts[row][col])
		}
		r.bBoxes[row] = newBox(colorBiasBg, colorCellBorder)
		r.bTexts[row] = newCellText("")
		r.yBoxes[row] = newBox(colorPeachBg, colorCellBorder)
		r.yTexts[row] = newCellText("")
		r.yAnnots[row] = newLabel("y")
		objects = append(objects, r.bBoxes[row], r.bTexts[row], r.yBoxes[row], r.yTexts[row], r.yAnnots[row])
	}

	for j := 0; j < MaxDim; j++ {
		r.xBoxes[j] = newBox(colorCellBg, colorCellBorder)
		r.xTexts[j] = newCellText("")
		objects = append(objects, r.xBoxes[j], r.xTexts[j])
	}

	// Graph edges (added before circles so circles cleanly sit on top of edge endpoints).
	for j := 0; j < MaxDim; j++ {
		for i := 0; i < MaxDim; i++ {
			line := canvas.NewLine(colorEdge)
			line.StrokeWidth = 1.5
			r.edges[j][i] = line
			objects = append(objects, line)
		}
	}

	// Graph input (X) and output (y) circular nodes.
	for j := 0; j < MaxDim; j++ {
		r.xNodes[j] = newCircle(colorCellBg, colorCellBorder)
		r.xNodeTexts[j] = newCellText("")
		objects = append(objects, r.xNodes[j], r.xNodeTexts[j])
	}
	for i := 0; i < MaxDim; i++ {
		r.yNodes[i] = newCircle(colorPeachBg, colorCellBorder)
		r.yNodeTexts[i] = newCellText("")
		objects = append(objects, r.yNodes[i], r.yNodeTexts[i])
	}

	r.objects = objects
	r.sync()
	return r
}

type diagramRenderer struct {
	widget *DiagramWidget

	cardBg      *canvas.Rectangle
	wLabel      *canvas.Text
	bLabel      *canvas.Text
	xLabel      *canvas.Text
	oneText     *canvas.Text
	formulaText *canvas.Text
	graphXLabel *canvas.Text
	graphYLabel *canvas.Text

	wBoxes  [MaxDim][MaxDim]*canvas.Rectangle
	wTexts  [MaxDim][MaxDim]*canvas.Text
	bBoxes  [MaxDim]*canvas.Rectangle
	bTexts  [MaxDim]*canvas.Text
	xBoxes  [MaxDim]*canvas.Rectangle
	xTexts  [MaxDim]*canvas.Text
	yBoxes  [MaxDim]*canvas.Rectangle
	yTexts  [MaxDim]*canvas.Text
	yAnnots [MaxDim]*canvas.Text

	edges      [MaxDim][MaxDim]*canvas.Line
	xNodes     [MaxDim]*canvas.Circle
	xNodeTexts [MaxDim]*canvas.Text
	yNodes     [MaxDim]*canvas.Circle
	yNodeTexts [MaxDim]*canvas.Text

	objects []fyne.CanvasObject
}

type layoutGeom struct {
	matTopY float32

	wX, wY, wW float32
	bX         float32
	xX, xY, xH float32
	oneY       float32
	yX, yY, yH float32

	formulaY float32

	graphXY      float32
	graphYY      float32
	graphXStartX float32
	graphYStartX float32
	graphLabelX  float32
}

func computeGeom(size fyne.Size, inDim, outDim int) layoutGeom {
	wW := span(inDim)
	wbW := wW + cellGap + cellSize
	xH := span(inDim)
	yH := span(outDim)

	matW := wbW + matrixGap + cellSize + 6 + yLabelWidth
	matTopH := labelHeight + 4 + xH + oneHeight
	// Ensure enough headroom above [W | b] for its W / b labels even when inDim == 1.
	if matTopH < labelHeight+4 {
		matTopH = labelHeight + 4
	}
	matH := matTopH + yH

	graphNodesW := nodeSpan(maxInt(inDim, outDim))
	graphW := graphLblWidth + 10 + graphNodesW
	graphH := nodeSize + layerGap + nodeSize

	totalH := matH + formulaGap + formulaHeight + graphGap + graphH
	topY := (size.Height - totalH) / 2

	matOriginX := (size.Width - matW) / 2
	wX := matOriginX
	bX := wX + wW + cellGap
	yX := bX + cellSize + matrixGap
	xX := yX

	xY := topY + labelHeight + 4
	oneY := xY + xH
	yY := oneY + oneHeight
	wY := yY

	formulaY := yY + yH + formulaGap
	graphXY := formulaY + formulaHeight + graphGap
	graphYY := graphXY + nodeSize + layerGap

	graphOriginX := (size.Width - graphW) / 2
	graphAreaX := graphOriginX + graphLblWidth + 10
	xRowW := nodeSpan(inDim)
	yRowW := nodeSpan(outDim)

	return layoutGeom{
		matTopY:      topY,
		wX:           wX,
		wY:           wY,
		wW:           wW,
		bX:           bX,
		xX:           xX,
		xY:           xY,
		xH:           xH,
		oneY:         oneY,
		yX:           yX,
		yY:           yY,
		yH:           yH,
		formulaY:     formulaY,
		graphXY:      graphXY,
		graphYY:      graphYY,
		graphXStartX: graphAreaX + (graphNodesW-xRowW)/2,
		graphYStartX: graphAreaX + (graphNodesW-yRowW)/2,
		graphLabelX:  graphOriginX,
	}
}

func (r *diagramRenderer) MinSize() fyne.Size {
	inDim, outDim := r.widget.dims()
	wW := span(inDim)
	wbW := wW + cellGap + cellSize
	matW := wbW + matrixGap + cellSize + 6 + yLabelWidth

	graphNodesW := nodeSpan(maxInt(inDim, outDim))
	graphW := graphLblWidth + 10 + graphNodesW

	contentW := matW
	if graphW > contentW {
		contentW = graphW
	}
	w := cardPad*2 + contentW
	if w < minCardWidth {
		w = minCardWidth
	}

	matH := labelHeight + 4 + span(inDim) + oneHeight + span(outDim)
	graphH := nodeSize + layerGap + nodeSize
	h := cardPad*2 + matH + formulaGap + formulaHeight + graphGap + graphH

	return fyne.NewSize(w, h)
}

func (r *diagramRenderer) Layout(size fyne.Size) {
	r.cardBg.Move(fyne.NewPos(0, 0))
	r.cardBg.Resize(size)

	inDim, outDim := r.widget.dims()
	g := computeGeom(size, inDim, outDim)

	// Label "X" centered above X column.
	xLblSize := r.xLabel.MinSize()
	r.xLabel.Move(fyne.NewPos(g.xX+(cellSize-xLblSize.Width)/2, g.matTopY+(labelHeight-xLblSize.Height)/2))
	r.xLabel.Resize(xLblSize)

	// Column vector X boxes.
	for j := 0; j < inDim; j++ {
		y := g.xY + float32(j)*(cellSize+cellGap)
		positionCell(r.xBoxes[j], r.xTexts[j], g.xX, y)
	}

	// Augmented constant "1" centered directly below X and above y.
	oneSize := r.oneText.MinSize()
	r.oneText.Move(fyne.NewPos(g.xX+(cellSize-oneSize.Width)/2, g.oneY+(oneHeight-oneSize.Height)/2))
	r.oneText.Resize(oneSize)

	// Labels "W" and "b" directly above [W | b].
	wbLabelY := g.wY - labelHeight - 4
	wLblSize := r.wLabel.MinSize()
	r.wLabel.Move(fyne.NewPos(g.wX+(g.wW-wLblSize.Width)/2, wbLabelY+(labelHeight-wLblSize.Height)/2))
	r.wLabel.Resize(wLblSize)

	bLblSize := r.bLabel.MinSize()
	r.bLabel.Move(fyne.NewPos(g.bX+(cellSize-bLblSize.Width)/2, wbLabelY+(labelHeight-bLblSize.Height)/2))
	r.bLabel.Resize(bLblSize)

	// Matrix W (outDim × inDim), bias column b (outDim × 1), and output y (outDim × 1).
	for row := 0; row < outDim; row++ {
		ry := g.wY + float32(row)*(cellSize+cellGap)
		for col := 0; col < inDim; col++ {
			cx := g.wX + float32(col)*(cellSize+cellGap)
			positionCell(r.wBoxes[row][col], r.wTexts[row][col], cx, ry)
		}
		positionCell(r.bBoxes[row], r.bTexts[row], g.bX, ry)
		positionCell(r.yBoxes[row], r.yTexts[row], g.yX, ry)

		ys := r.yAnnots[row].MinSize()
		r.yAnnots[row].Move(fyne.NewPos(g.yX+cellSize+8, ry+(cellSize-ys.Height)/2))
		r.yAnnots[row].Resize(ys)
	}

	// Formula line: y = [W | b] · [X | 1] = WX + b.
	fSize := r.formulaText.MinSize()
	r.formulaText.Move(fyne.NewPos((size.Width-fSize.Width)/2, g.formulaY+(formulaHeight-fSize.Height)/2))
	r.formulaText.Resize(fSize)

	// Neural network graph labels "X" and "y".
	gxSize := r.graphXLabel.MinSize()
	r.graphXLabel.Move(fyne.NewPos(g.graphLabelX+(graphLblWidth-gxSize.Width)/2, g.graphXY+(nodeSize-gxSize.Height)/2))
	r.graphXLabel.Resize(gxSize)

	gySize := r.graphYLabel.MinSize()
	r.graphYLabel.Move(fyne.NewPos(g.graphLabelX+(graphLblWidth-gySize.Width)/2, g.graphYY+(nodeSize-gySize.Height)/2))
	r.graphYLabel.Resize(gySize)

	// Position graph nodes and connecting edges.
	radius := nodeSize / 2
	for j := 0; j < inDim; j++ {
		nx := g.graphXStartX + float32(j)*(nodeSize+nodeGap)
		positionCircle(r.xNodes[j], r.xNodeTexts[j], nx, g.graphXY)

		for i := 0; i < outDim; i++ {
			nyX := g.graphYStartX + float32(i)*(nodeSize+nodeGap)
			r.edges[j][i].Position1 = fyne.NewPos(nx+radius, g.graphXY+radius)
			r.edges[j][i].Position2 = fyne.NewPos(nyX+radius, g.graphYY+radius)
			r.edges[j][i].Refresh()
		}
	}

	for i := 0; i < outDim; i++ {
		nx := g.graphYStartX + float32(i)*(nodeSize+nodeGap)
		positionCircle(r.yNodes[i], r.yNodeTexts[i], nx, g.graphYY)
	}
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
	inDim, outDim := r.widget.dims()
	active := r.widget.activeOut

	// Sync X boxes and X graph nodes.
	for j := 0; j < MaxDim; j++ {
		if j < inDim {
			val := strconv.Itoa(ex.X[j])
			r.xBoxes[j].Show()
			r.xTexts[j].Show()
			r.xTexts[j].Text = val
			r.xTexts[j].Refresh()

			r.xNodes[j].Show()
			r.xNodeTexts[j].Show()
			r.xNodeTexts[j].Text = val
			r.xNodeTexts[j].Refresh()

			if active >= 0 {
				styleBox(r.xBoxes[j], colorActiveBg, colorActiveBorder, 2.0)
				styleCircle(r.xNodes[j], colorActiveBg, colorActiveBorder, 2.0)
			} else {
				styleBox(r.xBoxes[j], colorCellBg, colorCellBorder, 1.5)
				styleCircle(r.xNodes[j], colorCellBg, colorCellBorder, 1.5)
			}
		} else {
			r.xBoxes[j].Hide()
			r.xTexts[j].Hide()
			r.xNodes[j].Hide()
			r.xNodeTexts[j].Hide()
		}
	}

	if active >= 0 {
		r.oneText.Color = colorActiveBorder
	} else {
		r.oneText.Color = colorInk
	}
	r.oneText.Refresh()

	// Sync W, b, y boxes, y annotations, and y graph nodes.
	for row := 0; row < MaxDim; row++ {
		if row < outDim {
			isRowActive := row == active

			for col := 0; col < MaxDim; col++ {
				if col < inDim {
					r.wBoxes[row][col].Show()
					r.wTexts[row][col].Show()
					r.wTexts[row][col].Text = strconv.Itoa(ex.W[row][col])
					r.wTexts[row][col].Refresh()

					if isRowActive {
						styleBox(r.wBoxes[row][col], colorActiveBg, colorActiveBorder, 2.0)
					} else {
						styleBox(r.wBoxes[row][col], colorCellBg, colorCellBorder, 1.5)
					}
				} else {
					r.wBoxes[row][col].Hide()
					r.wTexts[row][col].Hide()
				}
			}

			r.bBoxes[row].Show()
			r.bTexts[row].Show()
			r.bTexts[row].Text = strconv.Itoa(ex.B[row])
			r.bTexts[row].Refresh()
			if isRowActive {
				styleBox(r.bBoxes[row], colorActiveBiasBg, colorActiveBorder, 2.0)
			} else {
				styleBox(r.bBoxes[row], colorBiasBg, colorCellBorder, 1.5)
			}

			txt := r.widget.outText[row]
			state := r.widget.outState[row]

			r.yBoxes[row].Show()
			r.yTexts[row].Show()
			r.yTexts[row].Text = txt
			r.yTexts[row].Refresh()

			r.yNodes[row].Show()
			r.yNodeTexts[row].Show()
			r.yNodeTexts[row].Text = txt
			r.yNodeTexts[row].Refresh()

			r.yAnnots[row].Show()
			if outDim == 1 {
				r.yAnnots[row].Text = "y"
			} else {
				r.yAnnots[row].Text = "y" + subscript(row)
			}
			if isRowActive {
				r.yAnnots[row].Color = colorActiveBorder
				r.yAnnots[row].TextStyle = fyne.TextStyle{Bold: true}
			} else {
				r.yAnnots[row].Color = colorInk
				r.yAnnots[row].TextStyle = fyne.TextStyle{Bold: outDim == 1}
			}
			r.yAnnots[row].Refresh()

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
			}
			if isRowActive {
				border = colorActiveBorder
				stroke = 2.5
			}
			styleBox(r.yBoxes[row], fill, border, stroke)
			styleCircle(r.yNodes[row], fill, border, stroke)
		} else {
			for col := 0; col < MaxDim; col++ {
				r.wBoxes[row][col].Hide()
				r.wTexts[row][col].Hide()
			}
			r.bBoxes[row].Hide()
			r.bTexts[row].Hide()
			r.yBoxes[row].Hide()
			r.yTexts[row].Hide()
			r.yAnnots[row].Hide()
			r.yNodes[row].Hide()
			r.yNodeTexts[row].Hide()
		}
	}

	// Sync graph edges.
	for j := 0; j < MaxDim; j++ {
		for i := 0; i < MaxDim; i++ {
			if j < inDim && i < outDim {
				r.edges[j][i].Show()
				if i == active {
					r.edges[j][i].StrokeColor = colorActiveBorder
					r.edges[j][i].StrokeWidth = 2.5
				} else {
					r.edges[j][i].StrokeColor = colorEdge
					r.edges[j][i].StrokeWidth = 1.5
				}
				r.edges[j][i].Refresh()
			} else {
				r.edges[j][i].Hide()
			}
		}
	}
}

func span(count int) float32 {
	return float32(count)*cellSize + float32(count-1)*cellGap
}

func nodeSpan(count int) float32 {
	return float32(count)*nodeSize + float32(count-1)*nodeGap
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

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func newBox(fill, border color.Color) *canvas.Rectangle {
	rect := canvas.NewRectangle(fill)
	rect.StrokeColor = border
	rect.StrokeWidth = 1.5
	rect.CornerRadius = 3
	return rect
}

func newCircle(fill, border color.Color) *canvas.Circle {
	c := canvas.NewCircle(fill)
	c.StrokeColor = border
	c.StrokeWidth = 1.5
	return c
}

func newCellText(val string) *canvas.Text {
	t := canvas.NewText(val, colorInk)
	t.TextSize = 18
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

func styleBox(rect *canvas.Rectangle, fill, border color.Color, width float32) {
	rect.FillColor = fill
	rect.StrokeColor = border
	rect.StrokeWidth = width
	rect.Refresh()
}

func styleCircle(c *canvas.Circle, fill, border color.Color, width float32) {
	c.FillColor = fill
	c.StrokeColor = border
	c.StrokeWidth = width
	c.Refresh()
}

func positionCell(box *canvas.Rectangle, text *canvas.Text, x, y float32) {
	box.Move(fyne.NewPos(x, y))
	box.Resize(fyne.NewSize(cellSize, cellSize))

	ts := text.MinSize()
	text.Move(fyne.NewPos(x+(cellSize-ts.Width)/2, y+(cellSize-ts.Height)/2))
	text.Resize(ts)
}

func positionCircle(circle *canvas.Circle, text *canvas.Text, x, y float32) {
	circle.Move(fyne.NewPos(x, y))
	circle.Resize(fyne.NewSize(nodeSize, nodeSize))

	ts := text.MinSize()
	text.Move(fyne.NewPos(x+(nodeSize-ts.Width)/2, y+(nodeSize-ts.Height)/2))
	text.Resize(ts)
}
