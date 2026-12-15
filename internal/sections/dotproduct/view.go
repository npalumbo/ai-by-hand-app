package dotproduct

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
	sectionDescription = "The dot product measures how much one vector aligns with another by multiplying corresponding elements and summing the products."
	furtherReadingURL  = "https://textbooks.math.gatech.edu/ila/dot-product.html#definition-58"
)

// Section implements section.Section for Section 1: Dot Product.
type Section struct {
	exercises []Exercise

	currentIdx int
	stepCount  int // 0 = no steps revealed yet; 1..n = number of revealed multiply-accumulate steps
	solved     map[int]bool

	// UI elements
	headingLabel  *widget.Label
	progressLabel *widget.Label
	exerciseMenu  *widget.Select
	prevExBtn     *widget.Button
	nextExBtn     *widget.Button

	diagram       *DiagramWidget
	formulaLabel  *widget.Label
	answerEntry   *widget.Entry
	feedbackLabel *widget.Label

	prevStepBtn *widget.Button
	nextStepBtn *widget.Button
	stepsLabel  *widget.Label

	syncingSelect bool
}

// NewSection builds Section 1 with the provided exercises (defaults to DefaultExercises if empty).
func NewSection(exercises []Exercise) *Section {
	if len(exercises) == 0 {
		exercises = DefaultExercises()
	}
	return &Section{
		exercises: exercises,
		solved:    make(map[int]bool),
	}
}

func (s *Section) ID() string       { return "dot-product" }
func (s *Section) Title() string    { return "1. Dot Product" }
func (s *Section) Subtitle() string { return "Vectors of size 1–3, step by step" }

// BuildUI constructs the interactive Fyne view for the Dot Product section.
func (s *Section) BuildUI() fyne.CanvasObject {
	s.headingLabel = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	s.progressLabel = widget.NewLabel("")

	options := make([]string, len(s.exercises))
	for i, ex := range s.exercises {
		options[i] = fmt.Sprintf("Exercise %d (len %d)", ex.Number, ex.Len())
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

	introTitle := widget.NewLabelWithStyle("Dot Product", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	descLabel := widget.NewLabel(sectionDescription)
	descLabel.Wrapping = fyne.TextWrapWord

	introItems := []fyne.CanvasObject{introTitle, descLabel}
	if parsedURL, err := url.Parse(furtherReadingURL); err == nil {
		link := widget.NewHyperlink("Interactive Linear Algebra — Dot Product", parsedURL)
		introItems = append(introItems, container.NewHBox(
			widget.NewLabel("Continue reading:"),
			link,
		))
	}
	introSection := container.NewVBox(introItems...)

	header := container.NewHBox(
		s.headingLabel,
		layout.NewSpacer(),
		s.progressLabel,
		s.prevExBtn,
		s.exerciseMenu,
		s.nextExBtn,
	)

	s.diagram = NewDiagramWidget(s.exercises[0])
	diagramArea := container.NewCenter(s.diagram)

	s.formulaLabel = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Monospace: true})

	s.answerEntry = widget.NewEntry()
	s.answerEntry.SetPlaceHolder("a · b")
	s.answerEntry.OnChanged = func(val string) {
		trimmed := strings.TrimSpace(val)
		if trimmed == "" {
			s.diagram.SetResult("?", ResultNeutral)
		} else {
			s.diagram.SetResult(trimmed, ResultNeutral)
		}
		s.feedbackLabel.SetText("")
	}
	s.answerEntry.OnSubmitted = func(_ string) {
		s.checkAnswer()
	}

	checkBtn := widget.NewButton("Check", s.checkAnswer)
	checkBtn.Importance = widget.HighImportance

	s.feedbackLabel = widget.NewLabel("")

	entryBox := container.NewGridWrap(fyne.NewSize(110, s.answerEntry.MinSize().Height), s.answerEntry)
	answerBar := container.NewCenter(container.NewHBox(
		widget.NewLabelWithStyle("Your answer (a · b):", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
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
		if s.stepCount < ex.Len() {
			s.stepCount++
			s.refreshSteps()
		}
	})
	revealBtn := widget.NewButton("Reveal All", func() {
		ex := s.currentExercise()
		s.stepCount = ex.Len()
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
		s.formulaLabel,
		stepControls,
		widget.NewSeparator(),
		s.stepsLabel,
	))

	body := container.NewVBox(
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
		container.NewVScroll(container.NewPadded(body)),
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

	ex := s.currentExercise()
	s.headingLabel.SetText(fmt.Sprintf("Exercise %d", ex.Number))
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
	s.formulaLabel.SetText(fmt.Sprintf("a · b = %s", ex.SymbolicFormula()))
	s.answerEntry.SetText("")
	s.feedbackLabel.SetText("")
	s.refreshSteps()
}

func (s *Section) checkAnswer() {
	ex := s.currentExercise()
	raw := strings.TrimSpace(s.answerEntry.Text)
	if raw == "" {
		s.feedbackLabel.SetText("Enter an integer for a · b, or click Next Step.")
		return
	}

	val, err := strconv.Atoi(raw)
	if err != nil {
		s.diagram.SetResult(raw, ResultIncorrect)
		s.feedbackLabel.SetText("Please enter a valid whole number (e.g. 15 or -4).")
		return
	}

	expected := ex.Result()
	if val == expected {
		s.solved[ex.Number] = true
		s.updateProgress()
		s.stepCount = ex.Len()
		s.refreshSteps()
		s.diagram.SetResult(strconv.Itoa(val), ResultCorrect)
		s.feedbackLabel.SetText(fmt.Sprintf("Correct! a · b = %d", expected))
	} else {
		s.diagram.SetResult(strconv.Itoa(val), ResultIncorrect)
		s.feedbackLabel.SetText("Not quite — try again or step through the calculation below.")
	}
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

	if s.stepCount == 0 {
		s.diagram.SetActiveIndex(-1)
		s.stepsLabel.SetText("Click \"Next Step\" to multiply each pair (aᵢ, bᵢ) one by one and build the running sum.")
		return
	}

	activeIdx := s.stepCount - 1
	s.diagram.SetActiveIndex(activeIdx)

	var lines []string
	for i := 0; i < s.stepCount; i++ {
		st := steps[i]
		marker := "  "
		if i == activeIdx {
			marker = "▶ "
		}
		if i == 0 {
			lines = append(lines, fmt.Sprintf("%sStep %d/%d:  %s", marker, i+1, len(steps), st.TermExpr))
		} else {
			lines = append(lines, fmt.Sprintf("%sStep %d/%d:  %s   |   running sum: %s", marker, i+1, len(steps), st.TermExpr, st.SumExpr))
		}
	}

	if s.stepCount == len(steps) {
		finalVal := ex.Result()
		lines = append(lines, fmt.Sprintf("\nResult:  a · b = %d", finalVal))
		s.diagram.SetResult(strconv.Itoa(finalVal), ResultRevealed)
	} else {
		trimmed := strings.TrimSpace(s.answerEntry.Text)
		if trimmed == "" {
			s.diagram.SetResult("?", ResultNeutral)
		}
	}

	s.stepsLabel.SetText(strings.Join(lines, "\n"))
}

func (s *Section) updateProgress() {
	s.progressLabel.SetText(fmt.Sprintf("Solved: %d / %d", len(s.solved), len(s.exercises)))
}
