package ui

import (
	"ai-by-hand-app/internal/section"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// Run initializes the Fyne application window and starts the event loop.
func Run(sections []section.Section) {
	a := app.NewWithID("dev.nico.aibyhandapp")
	w := a.NewWindow("AI by Hand — Interactive Exercises")
	w.Resize(fyne.NewSize(940, 680))

	if len(sections) == 0 {
		w.SetContent(container.NewCenter(widget.NewLabel("No sections registered.")))
		w.ShowAndRun()
		return
	}

	// Cache each section's view so switching sections preserves progress.
	views := make([]fyne.CanvasObject, len(sections))
	content := container.NewStack()

	showSection := func(idx int) {
		if idx < 0 || idx >= len(sections) {
			return
		}
		if views[idx] == nil {
			views[idx] = sections[idx].BuildUI()
		}
		content.Objects = []fyne.CanvasObject{views[idx]}
		content.Refresh()
	}

	navList := widget.NewList(
		func() int { return len(sections) },
		func() fyne.CanvasObject {
			title := widget.NewLabelWithStyle("Section Title", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			sub := widget.NewLabel("Subtitle")
			return container.NewVBox(title, sub)
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			box := item.(*fyne.Container)
			box.Objects[0].(*widget.Label).SetText(sections[id].Title())
			box.Objects[1].(*widget.Label).SetText(sections[id].Subtitle())
		},
	)
	navList.OnSelected = func(id widget.ListItemID) {
		showSection(id)
	}

	sidebarHeader := container.NewVBox(
		widget.NewLabelWithStyle("Sections", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
	)
	sidebar := container.NewBorder(sidebarHeader, nil, nil, nil, navList)

	split := container.NewHSplit(sidebar, content)
	split.Offset = 0.25

	navList.Select(0)

	w.SetContent(split)
	w.ShowAndRun()
}
