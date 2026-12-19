package ui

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

func NewButton(text string, tapped func()) *widget.Button {
	button := widget.NewButton(text, tapped)
	button.Importance = widget.HighImportance
	return button
}

func NewBoldLabel(text string) *widget.Label {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.Wrapping = fyne.TextWrapWord
	return label
}

func NewWrappedLabel(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func Background(fill color.Color, content fyne.CanvasObject) fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(fill), content)
}

type Selectable struct {
	widget.BaseWidget
	fill     *canvas.Rectangle
	frame    *canvas.Rectangle
	content  fyne.CanvasObject
	onSelect func()
	onOpen   func()
}

func NewSelectable(fill color.Color, content fyne.CanvasObject, onSelect, onOpen func()) *Selectable {
	row := &Selectable{
		fill:     canvas.NewRectangle(fill),
		frame:    canvas.NewRectangle(color.Transparent),
		content:  content,
		onSelect: onSelect,
		onOpen:   onOpen,
	}
	row.frame.StrokeColor = ColorBlack
	row.frame.StrokeWidth = 1
	row.ExtendBaseWidget(row)
	return row
}

func (r *Selectable) SetSelected(selected bool) {
	if selected {
		r.frame.StrokeColor, r.frame.StrokeWidth = ColorBlack, selectionWidth
	} else {
		r.frame.StrokeColor, r.frame.StrokeWidth = ColorBlack, 1
	}
	r.frame.Refresh()
}

func (r *Selectable) Tapped(*fyne.PointEvent) { r.onSelect() }

func (r *Selectable) DoubleTapped(*fyne.PointEvent) { r.onOpen() }

func (r *Selectable) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(r.fill, r.frame, container.NewPadded(r.content)))
}

func Bordered(content fyne.CanvasObject) fyne.CanvasObject {
	frame := canvas.NewRectangle(color.Transparent)
	frame.StrokeColor = ColorBlack
	frame.StrokeWidth = 1
	return container.NewStack(frame, container.NewPadded(content))
}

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

func NewStruckText(text string, textColor color.Color) fyne.CanvasObject {
	label := canvas.NewText(text, textColor)
	label.TextStyle = fyne.TextStyle{Bold: true}
	line := canvas.NewRectangle(textColor)
	return container.New(strikeLayout{line: line}, label, line)
}

func Labeled(caption string, field fyne.CanvasObject) fyne.CanvasObject {
	return container.NewBorder(nil, nil, widget.NewLabel(caption), nil, field)
}
