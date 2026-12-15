package linearlayer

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
	sectionDescription = "A linear (fully connected) layer maps inputs X to outputs y via weights W and bias b: y = WX + b. Writing it in augmented form [W | b] · [X | 1] folds the bias into a single matrix multiplication."
	furtherReadingURL  = "https://d2l.ai/chapter_linear-regression/linear-regression.html"
)

// Section implements section.Section for Section 3: Linear Layer.
type Section struct {
	exercises []Exercise

	currentIdx int
	activeOut  int
	stepCount  int // 0..OutDim() revealed steps
	outSolved  [MaxDim]bool
	outInputs  [MaxDim]string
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
	promptLabel   *widget.Label
	answerEntry   *widget.Entry
	feedbackLabel *widget.Label

	prevStepBtn *widget.Button
	nextStepBtn *widget.Button
	stepsLabel  *widget.Label

	syncingSelect bool
	syncingEntry  bool
}

// NewSection builds Section 3 with the provided exercises (defaults to DefaultExercises if empty).
func NewSection(exercises []Exercise) *Section {
	if len(exercises) == 0 {
		exercises = DefaultExercises()
	}
	return &Section{
		exercises: exercises,
		solved:    make(map[int]bool),
	}
}

func (s *Section) ID() string       { return "linear-layer" }
func (s *Section) Title() string    { return "3. Linear Layer" }
func (s *Section) Subtitle() string { return "y = [W | b] · [X | 1] = WX + b" }

// BuildUI constructs the interactive Fyne view for the Linear Layer section.
func (s *Section) BuildUI() fyne.CanvasObject {
	introTitle := widget.NewLabelWithStyle("Linear Layer", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	descLabel := widget.NewLabel(sectionDescription)
	descLabel.Wrapping = fyne.TextWrapWord

	introItems := []fyne.CanvasObject{introTitle, descLabel}
	if parsedURL, err := url.Parse(furtherReadingURL); err == nil {
		link := widget.NewHyperlink("Dive into Deep Learning — Linear Neural Networks", parsedURL)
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
		options[i] = fmt.Sprintf("Exercise %d (%d→%d)", ex.Number, ex.InDim(), ex.OutDim())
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
	s.diagram.OnSelectNeuron = func(idx int) {
		s.selectNeuron(idx)
	}
	diagramArea := container.NewCenter(s.diagram)

	s.shapeLabel = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})
	s.promptLabel = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	s.answerEntry = widget.NewEntry()
	s.answerEntry.SetPlaceHolder("value")
	s.answerEntry.OnChanged = func(val string) {
		if s.syncingEntry {
			return
		}
		idx := s.activeOut
		trimmed := strings.TrimSpace(val)
		s.outInputs[idx] = trimmed
		if !s.outSolved[idx] {
			if trimmed == "" {
				s.diagram.SetOutput(idx, "", CellEmpty)
			} else {
				s.diagram.SetOutput(idx, trimmed, CellPreview)
			}
		}
		s.feedbackLabel.SetText("")
	}
	s.answerEntry.OnSubmitted = func(_ string) {
		s.checkCurrentOutput()
	}

	checkBtn := widget.NewButton("Check", s.checkCurrentOutput)
	checkBtn.Importance = widget.HighImportance

	s.feedbackLabel = widget.NewLabel("")

	entryBox := container.NewGridWrap(fyne.NewSize(100, s.answerEntry.MinSize().Height), s.answerEntry)
	answerBar := container.NewCenter(container.NewHBox(
		s.promptLabel,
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
		if s.stepCount < ex.OutDim() {
			s.stepCount++
			s.refreshSteps()
		}
	})
	revealBtn := widget.NewButton("Reveal All", func() {
		ex := s.currentExercise()
		s.stepCount = ex.OutDim()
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
	s.activeOut = 0
	for i := 0; i < MaxDim; i++ {
		s.outSolved[i] = false
		s.outInputs[i] = ""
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
	s.selectNeuron(0)
	s.refreshSteps()
	if s.bodyContainer != nil {
		s.bodyContainer.Refresh()
	}
}

func (s *Section) selectNeuron(idx int) {
	ex := s.currentExercise()
	if idx < 0 || idx >= ex.OutDim() {
		return
	}
	s.activeOut = idx
	s.diagram.SetActiveNeuron(idx)
	if ex.OutDim() == 1 {
		s.promptLabel.SetText("Output y:")
	} else {
		s.promptLabel.SetText(fmt.Sprintf("Output y%s:", subscript(idx)))
	}

	s.syncingEntry = true
	s.answerEntry.SetText(s.outInputs[idx])
	s.syncingEntry = false
}

func (s *Section) checkCurrentOutput() {
	ex := s.currentExercise()
	idx := s.activeOut
	label := outputLabel(ex.OutDim(), idx)
	raw := strings.TrimSpace(s.answerEntry.Text)
	if raw == "" {
		s.feedbackLabel.SetText(fmt.Sprintf("Enter an integer for %s, or click Next Step.", label))
		return
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		s.diagram.SetOutput(idx, raw, CellIncorrect)
		s.feedbackLabel.SetText("Please enter a valid whole number (e.g. 11 or -2).")
		return
	}

	step := ex.NeuronStepAt(idx)
	if val == step.Value {
		s.outSolved[idx] = true
		s.outInputs[idx] = strconv.Itoa(val)
		s.diagram.SetOutput(idx, strconv.Itoa(val), CellCorrect)

		if s.allOutputsSolved() {
			s.solved[ex.Number] = true
			s.updateProgress()
			s.stepCount = ex.OutDim()
			s.refreshSteps()
			s.feedbackLabel.SetText(fmt.Sprintf("Correct! Exercise %d complete.", ex.Number))
		} else {
			s.feedbackLabel.SetText(fmt.Sprintf("Correct: %s = %d. Advancing to next output.", label, val))
			if nextIdx, ok := s.nextUnsolvedOutput(idx); ok {
				s.selectNeuron(nextIdx)
			}
		}
	} else {
		s.diagram.SetOutput(idx, strconv.Itoa(val), CellIncorrect)
		s.feedbackLabel.SetText(fmt.Sprintf("Not quite for %s — multiply row %d of [W | b] by [X | 1].", label, idx+1))
	}
}

func (s *Section) allOutputsSolved() bool {
	ex := s.currentExercise()
	for i := 0; i < ex.OutDim(); i++ {
		if !s.outSolved[i] {
			return false
		}
	}
	return true
}

func (s *Section) nextUnsolvedOutput(from int) (int, bool) {
	ex := s.currentExercise()
	n := ex.OutDim()
	for offset := 1; offset <= n; offset++ {
		idx := (from + offset) % n
		if !s.outSolved[idx] {
			return idx, true
		}
	}
	return 0, false
}

func (s *Section) refreshSteps() {
	ex := s.currentExercise()
	steps := ex.Steps()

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

	for i, st := range steps {
		if s.outSolved[i] {
			s.diagram.SetOutput(i, strconv.Itoa(st.Value), CellCorrect)
			continue
		}
		if i < s.stepCount {
			s.diagram.SetOutput(i, strconv.Itoa(st.Value), CellRevealed)
		} else {
			if txt := s.outInputs[i]; txt != "" {
				s.diagram.SetOutput(i, txt, CellPreview)
			} else {
				s.diagram.SetOutput(i, "", CellEmpty)
			}
		}
	}

	if s.stepCount == 0 {
		s.stepsLabel.SetText("Click \"Next Step\" to compute each output neuron yᵢ = (row i of [W | b]) · [X | 1], or type your answer above.")
		return
	}

	activeIdx := s.stepCount - 1
	s.selectNeuron(activeIdx)

	lines := make([]string, 0, s.stepCount)
	for i := 0; i < s.stepCount; i++ {
		st := steps[i]
		marker := "  "
		if i == activeIdx {
			marker = "▶ "
		}
		lines = append(lines, fmt.Sprintf("%sStep %d/%d:  %s", marker, i+1, len(steps), st.FullSummary))
	}

	s.stepsLabel.SetText(strings.Join(lines, "\n"))
}

func (s *Section) updateProgress() {
	s.progressLabel.SetText(fmt.Sprintf("Solved: %d / %d", len(s.solved), len(s.exercises)))
}

func outputLabel(outDim, idx int) string {
	if outDim == 1 {
		return "y"
	}
	return "y" + subscript(idx)
}
