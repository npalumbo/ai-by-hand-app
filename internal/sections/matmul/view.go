package matmul

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const (
	sectionDescription = "Matrix multiplication combines A (m×k) and B (k×n) by taking the dot product of each row of A with each column of B, producing an m×n matrix. Click any cell in A · B to solve it, or step through cell by cell."
	furtherReadingURL  = "https://textbooks.math.gatech.edu/ila/matrix-multiplication.html#matrix-mult-defn-of"
)

// Section implements section.Section for Section 2: Matrix Multiplication.
type Section struct {
	exercises []Exercise

	currentIdx int
	activeRow  int
	activeCol  int
	stepCount  int // 0..TotalCells() revealed steps in row-major order
	cellSolved [MaxDim][MaxDim]bool
	cellInputs [MaxDim][MaxDim]string
	solved     map[int]bool

	// UI elements
	headingLabel  *widget.Label
	conceptLabel  *widget.Label
	progressLabel *widget.Label
	exerciseMenu  *widget.Select
	prevExBtn     *widget.Button
	nextExBtn     *widget.Button

	bodyContainer *fyne.Container
	diagram       *DiagramWidget
	shapeLabel    *widget.Label
	cellPromptLbl *widget.Label
	answerEntry   *widget.Entry
	feedbackLabel *widget.Label

	prevStepBtn *widget.Button
	nextStepBtn *widget.Button
	stepsLabel  *widget.Label

	syncingSelect bool
	syncingEntry  bool
}

// NewSection builds Section 2 with the provided exercises (defaults to DefaultExercises if empty).
func NewSection(exercises []Exercise) *Section {
	if len(exercises) == 0 {
		exercises = DefaultExercises()
	}
	return &Section{
		exercises: exercises,
		solved:    make(map[int]bool),
	}
}

func (s *Section) ID() string       { return "matrix-multiplication" }
func (s *Section) Title() string    { return "2. Matrix Multiplication" }
func (s *Section) Subtitle() string { return "1×1 up to 3×3, row-by-column" }

// BuildUI constructs the interactive Fyne view for the Matrix Multiplication section.
func (s *Section) BuildUI() fyne.CanvasObject {
	introTitle := widget.NewLabelWithStyle("Matrix Multiplication", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	descLabel := widget.NewLabel(sectionDescription)
	descLabel.Wrapping = fyne.TextWrapWord

	introItems := []fyne.CanvasObject{introTitle, descLabel}
	if parsedURL, err := url.Parse(furtherReadingURL); err == nil {
		link := widget.NewHyperlink("Interactive Linear Algebra — Matrix Multiplication", parsedURL)
		introItems = append(introItems, container.NewHBox(
			widget.NewLabel("Continue reading:"),
			link,
		))
	}
	introSection := container.NewVBox(introItems...)

	s.headingLabel = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.conceptLabel = widget.NewLabel("")
	s.progressLabel = widget.NewLabel("")

	options := make([]string, len(s.exercises))
	for i, ex := range s.exercises {
		options[i] = fmt.Sprintf("Exercise %d (%d×%d · %d×%d)", ex.Number, ex.RowsA(), ex.InnerDim(), ex.InnerDim(), ex.ColsB())
	}

	s.exerciseMenu = widget.NewSelect(options, func(selected string) {
		if s.syncingSelect {
			return
		}
		for i, opt := range options {
			if opt == selected {
				s.loadExercise(i)
				return
			}
		}
	})

	s.prevExBtn = widget.NewButton("◀ Prev", func() {
		if s.currentIdx > 0 {
			s.loadExercise(s.currentIdx - 1)
		}
	})
	s.nextExBtn = widget.NewButton("Next ▶", func() {
		if s.currentIdx < len(s.exercises)-1 {
			s.loadExercise(s.currentIdx + 1)
		}
	})

	header := container.NewHBox(
		s.headingLabel,
		s.conceptLabel,
		layout.NewSpacer(),
		s.progressLabel,
		s.prevExBtn,
		s.exerciseMenu,
		s.nextExBtn,
	)

	s.diagram = NewDiagramWidget(s.exercises[0])
	s.diagram.OnSelectCell = func(row, col int) {
		s.selectCell(row, col)
	}
	diagramArea := container.NewCenter(s.diagram)

	s.shapeLabel = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})
	s.cellPromptLbl = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	s.answerEntry = widget.NewEntry()
	s.answerEntry.SetPlaceHolder("value")
	s.answerEntry.OnChanged = func(val string) {
		if s.syncingEntry {
			return
		}
		r, c := s.activeRow, s.activeCol
		trimmed := strings.TrimSpace(val)
		s.cellInputs[r][c] = trimmed
		if !s.cellSolved[r][c] {
			if trimmed == "" {
				s.diagram.SetCell(r, c, "", CellEmpty)
			} else {
				s.diagram.SetCell(r, c, trimmed, CellPreview)
			}
		}
		s.feedbackLabel.SetText("")
	}
	s.answerEntry.OnSubmitted = func(_ string) {
		s.checkCurrentCell()
	}

	checkBtn := widget.NewButton("Check Cell", s.checkCurrentCell)
	checkBtn.Importance = widget.HighImportance

	s.feedbackLabel = widget.NewLabel("")

	entryBox := container.NewGridWrap(fyne.NewSize(100, s.answerEntry.MinSize().Height), s.answerEntry)
	answerBar := container.NewCenter(container.NewHBox(
		s.cellPromptLbl,
		entryBox,
		checkBtn,
	))

	s.prevStepBtn = widget.NewButton("◀ Prev Step", func() {
		if s.stepCount > 0 {
			s.stepCount--
			s.refreshSteps()
		}
	})
	s.nextStepBtn = widget.NewButton("Next Step ▶", func() {
		ex := s.currentExercise()
		if s.stepCount < ex.TotalCells() {
			s.stepCount++
			s.refreshSteps()
		}
	})
	revealBtn := widget.NewButton("Reveal All", func() {
		ex := s.currentExercise()
		s.stepCount = ex.TotalCells()
		s.refreshSteps()
	})
	resetBtn := widget.NewButton("Reset", func() {
		s.loadExercise(s.currentIdx)
	})

	stepControls := container.NewCenter(container.NewHBox(
		s.prevStepBtn,
		s.nextStepBtn,
		revealBtn,
		resetBtn,
	))

	s.stepsLabel = widget.NewLabel("")
	s.stepsLabel.Wrapping = fyne.TextWrapWord

	stepsCard := widget.NewCard("Step-by-step calculation", "", container.NewVBox(
		s.shapeLabel,
		stepControls,
		widget.NewSeparator(),
		s.stepsLabel,
	))

	s.bodyContainer = container.NewVBox(
		diagramArea,
		answerBar,
		container.NewCenter(s.feedbackLabel),
		stepsCard,
	)

	s.loadExercise(0)

	return container.NewBorder(
		container.NewVBox(
			container.NewPadded(introSection),
			widget.NewSeparator(),
			container.NewPadded(header),
			widget.NewSeparator(),
		),
		nil, nil, nil,
		container.NewVScroll(container.NewPadded(s.bodyContainer)),
	)
}

func (s *Section) currentExercise() Exercise {
	return s.exercises[s.currentIdx]
}

func (s *Section) loadExercise(idx int) {
	if idx < 0 || idx >= len(s.exercises) {
		return
	}
	s.currentIdx = idx
	s.stepCount = 0
	s.activeRow = 0
	s.activeCol = 0
	for r := 0; r < MaxDim; r++ {
		for c := 0; c < MaxDim; c++ {
			s.cellSolved[r][c] = false
			s.cellInputs[r][c] = ""
		}
	}

	ex := s.currentExercise()
	s.headingLabel.SetText(fmt.Sprintf("Exercise %d", ex.Number))
	if ex.Concept != "" {
		s.conceptLabel.SetText("— " + ex.Concept)
	} else {
		s.conceptLabel.SetText("")
	}
	s.updateProgress()

	s.syncingSelect = true
	s.exerciseMenu.SetSelectedIndex(idx)
	s.syncingSelect = false

	if idx == 0 {
		s.prevExBtn.Disable()
	} else {
		s.prevExBtn.Enable()
	}
	if idx >= len(s.exercises)-1 {
		s.nextExBtn.Disable()
	} else {
		s.nextExBtn.Enable()
	}

	s.diagram.SetExercise(ex)
	s.shapeLabel.SetText(ex.ShapeSummary())
	s.feedbackLabel.SetText("")
	s.selectCell(0, 0)
	s.refreshSteps()
	if s.bodyContainer != nil {
		s.bodyContainer.Refresh()
	}
}

func (s *Section) selectCell(row, col int) {
	ex := s.currentExercise()
	if row < 0 || row >= ex.RowsA() || col < 0 || col >= ex.ColsB() {
		return
	}
	s.activeRow = row
	s.activeCol = col
	s.diagram.SetActiveCell(row, col)
	s.cellPromptLbl.SetText(fmt.Sprintf("Cell (r%s, c%s):", subscript(row), subscript(col)))

	s.syncingEntry = true
	s.answerEntry.SetText(s.cellInputs[row][col])
	s.syncingEntry = false
}

func (s *Section) checkCurrentCell() {
	ex := s.currentExercise()
	r, c := s.activeRow, s.activeCol
	raw := strings.TrimSpace(s.answerEntry.Text)
	if raw == "" {
		s.feedbackLabel.SetText(fmt.Sprintf("Enter an integer for cell (r%s, c%s), or click Next Step.", subscript(r), subscript(c)))
		return
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		s.diagram.SetCell(r, c, raw, CellIncorrect)
		s.feedbackLabel.SetText("Please enter a valid whole number (e.g. 15 or -4).")
		return
	}

	step := ex.CellStepAt(r, c)
	if val == step.Value {
		s.cellSolved[r][c] = true
		s.cellInputs[r][c] = strconv.Itoa(val)
		s.diagram.SetCell(r, c, strconv.Itoa(val), CellCorrect)

		if s.allCellsSolved() {
			s.solved[ex.Number] = true
			s.updateProgress()
			s.stepCount = ex.TotalCells()
			s.refreshSteps()
			s.feedbackLabel.SetText(fmt.Sprintf("All %d cells correct! Exercise %d complete.", ex.TotalCells(), ex.Number))
		} else {
			s.feedbackLabel.SetText(fmt.Sprintf("Correct: cell (r%s, c%s) = %d. Advancing to next cell.", subscript(r), subscript(c), val))
			if nextR, nextC, ok := s.nextUnsolvedCell(r, c); ok {
				s.selectCell(nextR, nextC)
			}
		}
	} else {
		s.diagram.SetCell(r, c, strconv.Itoa(val), CellIncorrect)
		s.feedbackLabel.SetText(fmt.Sprintf("Not quite for (r%s, c%s) — take the dot product of row %d of A and column %d of B.",
			subscript(r), subscript(c), r+1, c+1))
	}
}

func (s *Section) allCellsSolved() bool {
	ex := s.currentExercise()
	for r := 0; r < ex.RowsA(); r++ {
		for c := 0; c < ex.ColsB(); c++ {
			if !s.cellSolved[r][c] {
				return false
			}
		}
	}
	return true
}

func (s *Section) nextUnsolvedCell(fromRow, fromCol int) (int, int, bool) {
	ex := s.currentExercise()
	m, n := ex.RowsA(), ex.ColsB()
	total := m * n
	start := fromRow*n + fromCol
	for offset := 1; offset <= total; offset++ {
		idx := (start + offset) % total
		r, c := idx/n, idx%n
		if !s.cellSolved[r][c] {
			return r, c, true
		}
	}
	return 0, 0, false
}

func (s *Section) refreshSteps() {
	ex := s.currentExercise()
	steps := ex.CellSteps()

	if s.stepCount <= 0 {
		s.prevStepBtn.Disable()
	} else {
		s.prevStepBtn.Enable()
	}
	if s.stepCount >= len(steps) {
		s.nextStepBtn.Disable()
	} else {
		s.nextStepBtn.Enable()
	}

	// Sync revealed vs unrevealed cells without overwriting cells the user solved correctly.
	for i, st := range steps {
		if s.cellSolved[st.Row][st.Col] {
			s.diagram.SetCell(st.Row, st.Col, strconv.Itoa(st.Value), CellCorrect)
			continue
		}
		if i < s.stepCount {
			s.diagram.SetCell(st.Row, st.Col, strconv.Itoa(st.Value), CellRevealed)
		} else {
			if txt := s.cellInputs[st.Row][st.Col]; txt != "" {
				s.diagram.SetCell(st.Row, st.Col, txt, CellPreview)
			} else {
				s.diagram.SetCell(st.Row, st.Col, "", CellEmpty)
			}
		}
	}

	if s.stepCount == 0 {
		s.stepsLabel.SetText("Click \"Next Step\" to compute each cell (row of A · column of B) in order, or click any cell in A · B and type your answer above.")
		return
	}

	activeIdx := s.stepCount - 1
	activeStep := steps[activeIdx]
	s.selectCell(activeStep.Row, activeStep.Col)

	lines := make([]string, 0, s.stepCount)
	for i := 0; i < s.stepCount; i++ {
		st := steps[i]
		marker := "  "
		if i == activeIdx {
			marker = "▶ "
		}
		lines = append(lines, fmt.Sprintf("%sStep %d/%d  [cell (r%s, c%s)]:  %s",
			marker, i+1, len(steps), subscript(st.Row), subscript(st.Col), st.FullSummary))
	}

	s.stepsLabel.SetText(strings.Join(lines, "\n"))
}

func (s *Section) updateProgress() {
	s.progressLabel.SetText(fmt.Sprintf("Solved: %d / %d", len(s.solved), len(s.exercises)))
}
