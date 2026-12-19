package gui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	strikeThickness = 1.5
	selectionWidth  = 3
)

// newButton creates a button in the accent color of the style guide.
func newButton(text string, tapped func()) *widget.Button {
	button := widget.NewButton(text, tapped)
	button.Importance = widget.HighImportance
	return button
}

// newBoldLabel creates a bold label that wraps long text.
func newBoldLabel(text string) *widget.Label {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.Wrapping = fyne.TextWrapWord
	return label
}

// newWrappedLabel creates a label that wraps long text.
func newWrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

// background places content on a filled rectangle.
func background(fill color.Color, content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(fill), content)
}

// selectable is a row of a list: a tap selects it and a double tap opens it.
type selectable struct {
	widget.BaseWidget
	fill     *canvas.Rectangle
	frame    *canvas.Rectangle
	content  fyne.CanvasObject
	onSelect func()
	onOpen   func()
}

func newSelectable(fill color.Color, content fyne.CanvasObject, onSelect, onOpen func()) *selectable {
	row := &selectable{
		fill:     canvas.NewRectangle(fill),
		frame:    canvas.NewRectangle(color.Transparent),
		content:  content,
		onSelect: onSelect,
		onOpen:   onOpen,
	}
	row.frame.StrokeColor = colorHairline
	row.frame.StrokeWidth = 1
	row.ExtendBaseWidget(row)
	return row
}

// setSelected marks the row with a thick black frame.
func (r *selectable) setSelected(selected bool) {
	if selected {
		r.frame.StrokeColor, r.frame.StrokeWidth = colorBlack, selectionWidth
	} else {
		r.frame.StrokeColor, r.frame.StrokeWidth = colorHairline, 1
	}
	r.frame.Refresh()
}

func (r *selectable) Tapped(*fyne.PointEvent) { r.onSelect() }

func (r *selectable) DoubleTapped(*fyne.PointEvent) { r.onOpen() }

func (r *selectable) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(r.fill, r.frame, container.NewPadded(r.content)))
}

// strikeLayout draws a thin line across the middle of the first object.
type strikeLayout struct {
	line *canvas.Rectangle
}

func (l strikeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
	l.line.Move(fyne.NewPos(0, (size.Height-strikeThickness)/2))
	l.line.Resize(fyne.NewSize(size.Width, strikeThickness))
}

func (l strikeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize()
}

// newStruckText creates text crossed out with a line of the same color.
func newStruckText(text string, textColor color.Color) fyne.CanvasObject {
	label := canvas.NewText(text, textColor)
	label.TextStyle = fyne.TextStyle{Bold: true}
	line := canvas.NewRectangle(textColor)
	return container.New(strikeLayout{line: line}, label, line)
}
