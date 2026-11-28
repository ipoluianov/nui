package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ipoluianov/nui/internal/platforms"
)

type Widget struct {
	id       string
	name     string
	typeName string

	form           *Form
	parentWidgetId string

	// position
	x int
	y int

	// size
	w int
	h int

	// inner widgets
	absolutePositioning bool
	// The edges of the parent the widget keeps its distance to, when the
	// parent places its children absolutely (see SetAnchors)
	anchorLeft, anchorTop, anchorRight, anchorBottom bool

	widgets []Widgeter

	gridX int // Grid position
	gridY int // Grid position
	// The cells the widget takes to the right and down, from its own; 0 is 1
	gridColSpan, gridRowSpan int
	// The stretch weights of the columns and the rows of the grid (see
	// SetColumnStretch); absent are 1, a weight makes the line expandable
	columnStretch, rowStretch map[int]int

	minWidth  int // Minimum width
	maxWidth  int // Maximum width
	minHeight int // Minimum height
	maxHeight int // Maximum height

	// themeHeight, when set, gives the height from the theme font (see
	// setThemeHeight); setting a height explicitly turns it off
	themeHeight      func() int
	themeHeightFixed bool

	// Texts that follow the language, see setTextFunc
	textFunc    func() string
	textSetter  func(string)
	tooltipFunc func() string

	allowScrollX   bool
	allowScrollY   bool
	hideScrollbarX bool
	hideScrollbarY bool
	scrollX        int
	scrollY        int
	innerWidth     int
	innerHeight    int

	scrollBarXSize            int
	scrollingX                bool
	scrollingXInitial         int
	scrollingXInitialMousePos int

	scrollBarYSize            int
	scrollingY                bool
	scrollingYInitial         int
	scrollingYInitialMousePos int

	// scrollBarInset is the width of the frame the widget draws around
	// itself; the scroll bars are placed inside it
	scrollBarInset int

	// The arrow button or the part of the track held pressed, see
	// scrollBarMouseDown
	scrollPressPart     int
	scrollPressVertical bool
	scrollPressNext     time.Time

	previousFocusedWidget Widgeter

	// enabled bool

	props          map[string]interface{}
	propsFunctions map[string]func()

	timers []*Timer

	visible bool

	//autoFillBackground bool

	contextMenu *ContextMenu
	// detachOnPopupClose: the popup was attached to the form only to be
	// shown (Form.attachPopup), its close detaches it again
	detachOnPopupClose bool

	canBeFocused bool

	// Accessibility, see accessible.go: the name, the description and the
	// role set by the application, the label that names the widget
	accessibleName        string
	accessibleDescription string
	accessibleRole        AccessibleRole
	accessibleRoleSet     bool
	accessibleLabel       *Label

	allowCallMouseClickCallback bool

	dontAllowOnClickIfDisabled bool

	// temp
	lastMouseX       int // After scrolling
	lastMouseY       int // After scrolling
	lastMouseAbsPosX int // Last mouse position relative to the widget
	lastMouseAbsPosY int // Last mouse position relative to the widget

	//mouseCursor MouseCursor

	foregroundColor color.Color
	backgroundColor color.Color

	PopupWidgets []Widgeter

	layoutCacheXExpandableValid bool
	layoutCacheYExpandableValid bool
	layoutCacheMinWidthValid    bool
	layoutCacheMinHeightValid   bool

	layoutCacheXExpandable bool
	layoutCacheYExpandable bool
	layoutCacheMinWidth    int
	layoutCacheMinHeight   int

	closeByClickOutside bool

	// insetTop is extra space above the grid of children, e.g. for the
	// title of a GroupBox
	insetTop int

	// callbacks
	onCustomPaint   func(cnv *Canvas)
	onPostPaint     func(cnv *Canvas)
	onMouseDown     func(button MouseButton, x int, y int, mods KeyModifiers) bool
	onMouseUp       func(button MouseButton, x int, y int, mods KeyModifiers) bool
	onMouseDblClick func(button MouseButton, x int, y int, mods KeyModifiers) bool
	onMouseMove     func(x int, y int, mods KeyModifiers) bool
	onMouseLeave    func()
	onMouseEnter    func()
	onKeyDown       func(key Key, mods KeyModifiers) bool
	onKeyUp         func(key Key, mods KeyModifiers) bool
	onChar          func(char rune, mods KeyModifiers) bool
	onMouseWheel    func(deltaX, deltaY int) bool
	//onClick         func()
	onScrollChanged func(scrollX, scrollY int)
	// scrollLineStep is how far an arrow button of the scroll bars scrolls,
	// scrollBarLineStep if 0
	scrollLineStep int

	onFocused   func()
	onFocusLost func()

	// Signals: see signal.go. The input ones are emitted by the form to the
	// widget the event goes to, before the widget's own handling.

	// OnMouseDown, OnMouseUp, OnMouseDoubleClick: a button pressed,
	// released, double-clicked; the release goes to the widget that got the
	// press, wherever the mouse is
	OnMouseDown, OnMouseUp, OnMouseDoubleClick Signal[*MouseEvent]
	// OnMouseMove: the mouse moved over the widget, or anywhere while a
	// button pressed on it is held
	OnMouseMove Signal[*MouseEvent]
	// OnWheel: the mouse wheel turned over the widget
	OnWheel Signal[*WheelEvent]
	// OnKeyDown, OnKeyUp, OnChar: on the focused widget, before the form's
	// shortcuts and the widget's own keys
	OnKeyDown, OnKeyUp Signal[*KeyEvent]
	OnChar             Signal[*CharEvent]
	// OnClick: the left button pressed and released on the widget; a
	// button is also clicked with the keys (Space, Enter) and Push
	OnClick Signal[Widgeter]
	// OnResize: the layout gave the widget a new size
	OnResize Signal[Size]
	// OnFocusChanged: the widget got (true) or lost the keyboard focus
	OnFocusChanged Signal[bool]
	// OnHoverChanged: the mouse came over the widget (true) or left it;
	// the widget right under the mouse, not its parents
	OnHoverChanged Signal[bool]

	// emitsOwnClick is set by the widgets that emit OnClick themselves
	// (Button): the form doesn't emit it for them
	emitsOwnClick bool

	// links are the connections to what outlives the widget (a model, an
	// action, a data source), made while the widget is in an open form
	// (see linkWhileShown); linked tells whether they are made now
	links  []*widgetLink
	linked bool

	// See SetDragSource and SetDropTarget
	dragSource  func(x, y int) *DragData
	dropAccept  func(data *DragData, x, y int) bool
	dropHandler func(data *DragData, x, y int)
}

/*
	Properties:
	- elevation: int - The elevation level of the widget.
	- role: string - The role of the widget ["primary", "secondary", "surface"].
	- autofillbackground: bool - Whether the widget should automatically fill its background.
	- padding: int - The padding around the widget's content.
	- spacing: int - The spacing between child widgets.
	- cursor: string - The mouse cursor to use when hovering over the widget ["arrow", "pointer", "resize-hor", "resize-ver", "ibeam"].
	- xexpandable: bool - Whether the widget can expand in the horizontal direction.
	- yexpandable: bool - Whether the widget can expand in the vertical direction.

	- onclick: function - Callback function for mouse click events.
*/

// DefaultUiLineHeight is the height of a single-line control at the theme
// font size (see ThemeControlHeight); ApplyBaseFontSize updates it.
var DefaultUiLineHeight = 30

// Event is the data of the callback being called, see CurrentEvent.
//
// Deprecated: the signals carry their data (see Signal).
type Event struct {
	Parameter any
}

var eventsStack []*Event

// PushEvent makes p the data of the callback about to be called.
//
// Deprecated: the signals carry their data (see Signal).
func PushEvent(p any) {
	var ev Event
	ev.Parameter = p
	eventsStack = append(eventsStack, &ev)
}

// PopEvent ends the callback of PushEvent.
//
// Deprecated: the signals carry their data (see Signal).
func PopEvent() {
	if len(eventsStack) == 0 {
		return
	}
	eventsStack = eventsStack[:len(eventsStack)-1]
}

// CurrentEvent returns the data of the callback being called, e.g.
// *EventTextboxKeyDown in the function of TextBox.SetOnTextBoxKeyDown.
//
// Deprecated: use the signals, which carry their data: TextBox.OnKeyDown
// (with Handled) instead of SetOnTextBoxKeyDown, Table.OnCellDoubleClick
// instead of SetOnCellMouseDblClick.
func CurrentEvent() *Event {
	if len(eventsStack) == 0 {
		return nil
	}
	return eventsStack[len(eventsStack)-1]
}

/*func NewWidget() *Widget {
	var c Widget
	c.InitWidget()
	return &c
}*/

type ContainerGridColumnInfo struct {
	stretch    int // the share of the room to give or take, 1 by default
	minWidth   int
	maxWidth   int
	expandable bool
	width      int
	collapsed  bool
}

type ContainerGridRowInfo struct {
	stretch    int // the share of the room to give or take, 1 by default
	minHeight  int
	maxHeight  int
	expandable bool
	height     int
	collapsed  bool
}

const MaxUint = ^uint(0)
const MinUint = 0

const MaxInt = int(^uint(0) >> 1)
const MinInt = -MaxInt - 1

const MAX_WIDTH = 100000
const MAX_HEIGHT = 100000

func (c *Widget) Form() *Form {
	return c.form
}

func (c *Widget) InitWidget() {
	c.id = newWidgetId()
	c.typeName = "Widget"
	c.name = "Widget-" + c.id
	c.props = make(map[string]any)
	c.propsFunctions = make(map[string]func())
	c.timers = make([]*Timer, 0)
	c.x = 0
	c.y = 0
	c.w = 300
	c.h = 180
	c.minWidth = 0
	c.minHeight = 0
	c.maxWidth = MAX_WIDTH
	c.maxHeight = MAX_HEIGHT
	c.visible = true
	c.allowCallMouseClickCallback = true
	//c.panelPadding = 2
	//c.cellPadding = 6
	c.SetProp("padding", 2)
	c.SetProp("spacing", 6)
	c.scrollBarXSize = scrollBarSize
	c.scrollBarYSize = scrollBarSize
	c.innerWidth = 0
	c.anchorLeft, c.anchorTop = true, true
	c.widgets = make([]Widgeter, 0)
	c.closeByClickOutside = true

	c.SetProp("enabled", true)
	// c.backgroundColor = color.RGBA{R: 0, G: 0, B: 0, A: 0}
	c.PopupWidgets = make([]Widgeter, 0)
}

func (c *Widget) Id() string {
	return c.id
}

func (c *Widget) SetAutoFillBackground(autoFill bool) {
	//c.autoFillBackground = autoFill
	c.SetProp("autofillbackground", autoFill)
}

// Enabled reports whether the widget takes input: it is enabled itself and
// so are all its parents (a disabled panel disables what is in it)
func (c *Widget) Enabled() bool {
	if !c.GetPropBool("enabled", true) {
		return false
	}
	if parent := c.ParentWidget(); parent != nil {
		return parent.Enabled()
	}
	return true
}

// SetEnabled enables or disables the widget and, with it, its children
func (c *Widget) SetEnabled(enabled bool) {
	c.SetProp("enabled", enabled)
	c.form.Update()
}

func (c *Widget) FullPath() []string {
	path := make([]string, 0)
	path = append(path, c.Id())
	parentWidgetId := c.parentWidgetId
	for parentWidgetId != "" {
		parentWidget := c.form.WidgetById(parentWidgetId)
		if parentWidget == nil {
			break
		}
		path = append(path, parentWidget.Id())
		parentWidgetId = parentWidget.ParentWidgetId()
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// hasChild tells whether w is still a child of c: the loops over a snapshot
// of the children skip the ones an event handler removed
func (c *Widget) hasChild(w Widgeter) bool {
	return w.ParentWidgetId() == c.Id()
}

func (c *Widget) ParentWidgetId() string {
	return c.parentWidgetId
}

func (c *Widget) SetParentWidgetId(id string) {
	c.parentWidgetId = id
	if id == "" {
		c.attachToForm(c, nil)
	}
}

func (c *Widget) SetName(name string) {
	c.name = name
}

func (c *Widget) CloseByClickOutside() bool {
	return c.closeByClickOutside
}

func (c *Widget) SetCloseByClickOutside(close bool) {
	c.closeByClickOutside = close
}

func (c *Widget) Widgets() []Widgeter {
	return c.widgets
}

// SetVisible shows or hides the widget; the widgets around it are laid
// out again, a hidden one takes no room
func (c *Widget) SetVisible(visible bool) {
	if c.visible != visible {
		c.visible = visible
		c.form.UpdateLayout()
	}
}

func (c *Widget) SetElevation(elevation int) {
	c.SetProp("elevation", elevation)
}

func (c *Widget) Elevation() int {
	return c.GetPropInt("elevation", 0)
}

func (c *Widget) SetRole(role string) {
	c.SetProp("role", role)
}

func (c *Widget) Role() string {
	return c.GetPropString("role", "")
}

func (c *Widget) IsRoleSurface() bool {
	return c.Role() != "primary" && c.Role() != "secondary"
}

func (c *Widget) IsRolePrimary() bool {
	return c.Role() == "primary"
}

func (c *Widget) IsRoleSecondary() bool {
	return c.Role() == "secondary"
}

func (c *Widget) IsCanBeFocused() bool {
	return c.canBeFocused
}

func (c *Widget) SetCanBeFocused(canBeFocused bool) {
	c.canBeFocused = canBeFocused
}

func (c *Widget) SetTypeName(typeName string) {
	c.typeName = typeName
}

func (c *Widget) TypeName() string {
	return c.typeName
}

func (c *Widget) IsVisible() bool {
	return c.visible
}

func (c *Widget) GridX() int {
	return c.gridX
}

func (c *Widget) GridY() int {
	return c.gridY
}

func (c *Widget) SetGridPosition(row, column int) {
	c.gridX = column
	c.gridY = row
}

func (c *Widget) MinWidth() int {
	c.layoutIfNeeded() // the cache is of the current widgets
	panelPadding := c.GetPropInt("padding", 2)

	if c.layoutCacheMinWidthValid {
		return c.layoutCacheMinWidth
	}

	result := 0

	calcFromChildren := !c.allowScrollX

	if calcFromChildren {
		cells := c.gridCells()
		_, _, _, allCellPadding := c.makeColumnsInfo(c.Width(), cells)
		columnsInfo, _, _, _ := c.makeColumnsInfo(c.Width()-(panelPadding+allCellPadding+panelPadding), cells)
		for _, columnInfo := range columnsInfo {
			result += columnInfo.minWidth
		}
		result = result + panelPadding + allCellPadding + panelPadding
		// The content scrolls only vertically: the vertical bar may take
		// room from it
		if c.allowScrollY && !c.hideScrollbarY {
			result += c.scrollBarYSize + c.scrollBarInset
		}
	}

	c.layoutCacheMinWidthValid = true
	if c.minWidth > result {
		c.layoutCacheMinWidth = c.minWidth
		return c.minWidth
	}
	c.layoutCacheMinWidth = result

	return result
}

func (c *Widget) MinHeight() int {
	c.layoutIfNeeded() // the cache is of the current widgets
	panelPadding := c.GetPropInt("padding", 2)

	if c.layoutCacheMinHeightValid {
		return c.layoutCacheMinHeight
	}

	result := 0

	calcFromChildren := !c.allowScrollY

	if calcFromChildren {
		cells := c.gridCells()
		_, _, _, allCellPadding := c.makeRowsInfo(c.Height(), cells)
		rowsInfo, _, _, _ := c.makeRowsInfo(c.Height()-(panelPadding+allCellPadding+panelPadding+c.insetTop), cells)
		for _, rowInfo := range rowsInfo {
			result += rowInfo.minHeight
		}
		result += panelPadding + allCellPadding + panelPadding + c.insetTop
		// The content scrolls only horizontally: the horizontal bar may
		// take room from it
		if c.allowScrollX && !c.hideScrollbarX {
			result += c.scrollBarXSize + c.scrollBarInset
		}
	}

	c.layoutCacheMinHeightValid = true
	if c.minHeight > result {
		c.layoutCacheMinHeight = c.minHeight
		return c.minHeight
	}
	c.layoutCacheMinHeight = result
	return result
}

func (c *Widget) MaxWidth() int {
	return c.maxWidth
}

func (c *Widget) MaxHeight() int {
	return c.maxHeight
}

func (c *Widget) SetPanelPadding(padding int) {
	//c.panelPadding = padding
	c.SetProp("padding", padding)
}

func (c *Widget) SetCellPadding(padding int) {
	//c.cellPadding = padding
	c.SetProp("spacing", padding)
}

func (c *Widget) AddWidget(gridRow int, gridColumn int, w Widgeter) {
	if _, exists := lookupWidget(w.Id()); exists {
		return
	}
	w.SetGridPosition(gridRow, gridColumn)
	c.widgets = append(c.widgets, w)
	w.SetParentWidgetId(c.Id())
	w.attachToForm(w, c.form)
	c.form.UpdateLayout()
}

func (c *Widget) setId(id string) {
	c.id = id
}

// self must be the widget's own concrete Widgeter value (not c). c is only
// the embedded Widget when this method is reached via a promoted-method call
// through the Widgeter interface on a struct that embeds Widget (e.g. *Table),
// so registering allwidgets under c instead of self would store the base
// *Widget and silently break dispatch of any method the subtype overrides.
func (c *Widget) attachToForm(self Widgeter, form *Form) {
	c.form = form
	if form != nil {
		registerWidget(self)
		// Sizes measured before the widget had a form missed the property
		// changes made meanwhile, e.g. SetFontFamily on a label
		self.applyThemeMetrics()
	} else {
		unregisterWidget(c.id)
	}
	for _, w := range c.widgets {
		w.attachToForm(w, form)
	}
	if c.contextMenu != nil {
		c.contextMenu.attachToForm(c.contextMenu, form)
	}
}

func (c *Widget) RemoveWidget(w Widgeter) {
	for i, widget := range c.widgets {
		widgeter := widget
		if widgeter.Id() == w.Id() {
			if c.form != nil {
				c.form.forgetWidgets(w)
			}
			w.SetParentWidgetId("")
			c.widgets = append(c.widgets[:i], c.widgets[i+1:]...)
			c.form.UpdateLayout()
			return
		}
	}
}

func (c *Widget) RemoveAllWidgets() {
	for _, w := range c.widgets {
		if c.form != nil {
			c.form.forgetWidgets(w)
		}
		w.SetParentWidgetId("")
	}
	c.widgets = make([]Widgeter, 0)
	c.form.UpdateLayout()
}

func (c *Widget) FindWidgetByName(name string) Widgeter {
	for _, w := range c.widgets {
		if w.Name() == name {
			return w
		}
	}

	// recursive search in child widgets
	for _, w := range c.widgets {
		childWidget := w.FindWidgetByName(name)
		if childWidget != nil {
			return childWidget
		}
	}
	return nil
}

func (c *Widget) NextGridColumn() int {
	if len(c.widgets) == 0 {
		return 0
	}

	maxX := 0
	for _, w := range c.widgets {
		if w.GridX() >= maxX {
			maxX = w.GridX() + 1
		}
	}
	return maxX
}

func (c *Widget) NextGridRow() int {
	if len(c.widgets) == 0 {
		return 0
	}

	maxY := 0
	for _, w := range c.widgets {
		if w.GridY() >= maxY {
			maxY = w.GridY() + 1
		}
	}
	return maxY
}

func (c *Widget) SetForegroundColor(col color.Color) {
	c.foregroundColor = col
}

func (c *Widget) SetBackgroundColor(col color.Color) {
	c.backgroundColor = col
}

func (c *Widget) SetAllowScroll(allowX bool, allowY bool) {
	c.allowScrollX = allowX
	c.allowScrollY = allowY
}

func MouseCursorToString(c MouseCursor) string {
	switch c {
	case MouseCursorNotDefined:
		return ""
	case MouseCursorArrow:
		return "arrow"
	case MouseCursorPointer:
		return "pointer"
	case MouseCursorResizeHor:
		return "resize-hor"
	case MouseCursorResizeVer:
		return "resize-ver"
	case MouseCursorIBeam:
		return "ibeam"
	}
	return ""
}

func MouseCursorFromString(s string) MouseCursor {
	switch s {
	case "arrow":
		return MouseCursorArrow
	case "pointer":
		return MouseCursorPointer
	case "resize-hor":
		return MouseCursorResizeHor
	case "resize-ver":
		return MouseCursorResizeVer
	case "ibeam":
		return MouseCursorIBeam
	}
	return MouseCursorArrow
}

func (c *Widget) SetMouseCursor(cursor MouseCursor) {
	c.SetProp("cursor", MouseCursorToString(cursor))
}

func (c *Widget) MouseCursor() MouseCursor {
	return MouseCursorFromString(c.GetPropString("cursor", ""))
}

// layoutIfNeeded lays the form out if it was asked for: the position and the
// size of a widget are always those of the current widgets
func (c *Widget) layoutIfNeeded() {
	if c.form != nil && c.form.layoutPending {
		c.form.layoutNow()
	}
}

func (c *Widget) X() int {
	c.layoutIfNeeded()
	return c.x
}

func (c *Widget) Y() int {
	c.layoutIfNeeded()
	return c.y
}

func (c *Widget) Width() int {
	c.layoutIfNeeded()
	return c.w
}

func (c *Widget) Height() int {
	c.layoutIfNeeded()
	return c.h
}

// Update repaints the widget with the next frame: its rectangle of the
// window, with what is under and over it there. On the UI thread only, see
// RequestRepaint.
func (c *Widget) Update() {
	f := c.form
	if f == nil || f.wnd == nil {
		return
	}
	// Where the widget is now: a layout that moves it repaints its parent
	// (see geometryChanged)
	f.updateRect(c.windowRect())
}

// windowRect returns the rectangle of the widget in the form's client
// area, as RectClientAreaOnWindow, without laying the form out first
func (c *Widget) windowRect() image.Rectangle {
	x, y := c.x, c.y
	for w := c; !w.isOpenPopupWidget(); {
		parent := w.ParentWidget()
		if parent == nil {
			break
		}
		w = parent.widgetBase()
		x += w.x - w.scrollX
		y += w.y - w.scrollY
	}
	return image.Rect(x, y, x+c.w, y+c.h)
}

// geometryChanged repaints what a widget moved or resized changes: its
// parent, where it was and is, and what the parent draws around it; all
// for a widget of no parent
func (c *Widget) geometryChanged() {
	f := c.form
	if f == nil || f.wnd == nil {
		return
	}
	parent := c.ParentWidget()
	if parent == nil || c.isOpenPopupWidget() {
		f.Update()
		return
	}
	if b := parent.widgetBase(); !slices.Contains(f.repaint.moved, b) {
		f.repaint.moved = append(f.repaint.moved, b)
	}
	// Many (a window not painted for long, a big layout): all
	if len(f.repaint.moved) > 32 {
		f.repaint.moved = f.repaint.moved[:0]
		f.repaint.all = true
	}
	f.requestFrame()
}

// UpdateLayout lays the widgets of the form out again with the next frame,
// e.g. after the widget's own minimum size changed, and repaints the
// widget; the widgets the layout moves are repainted too (see
// Form.UpdateLayout)
func (c *Widget) UpdateLayout() {
	if c.form == nil {
		return
	}
	c.form.requestLayout()
	c.Update()
}

// RequestRepaint repaints the widget with the next frame, from any
// goroutine: e.g. a worker that changed the data the widget paints. Many
// requests before the frame make one repaint.
func (c *Widget) RequestRepaint() {
	f := c.form
	if f == nil {
		return
	}
	if platforms.IsUIThread() {
		c.Update()
		return
	}
	f.repaint.mu.Lock()
	if !slices.Contains(f.repaint.posted, c) {
		f.repaint.posted = append(f.repaint.posted, c)
	}
	f.repaint.mu.Unlock()
	if f.repaintPosted.Swap(true) {
		return
	}
	platforms.Post(func() {
		f.repaintPosted.Store(false)
		f.repaint.mu.Lock()
		posted := f.repaint.posted
		f.repaint.posted = nil
		f.repaint.mu.Unlock()
		for _, w := range posted {
			w.Update()
		}
	})
}

func (c *Widget) InnerWidth() int {
	c.layoutIfNeeded()
	if c.innerWidth == 0 {
		return c.w
	}
	return c.innerWidth
}

func (c *Widget) InnerHeight() int {
	c.layoutIfNeeded()
	if c.innerHeight == 0 {
		return c.h
	}
	return c.innerHeight
}

func (c *Widget) SetInnerSize(width, height int) {
	c.innerWidth = width
	c.innerHeight = height
}

///////////////////////////////////////////////////////////
// Scroll bars
///////////////////////////////////////////////////////////

// scrollBarSize is the thickness of the scroll bars, also the size of their
// square arrow buttons
const scrollBarSize = 14

// scrollBarMinThumb is the shortest a scroll bar thumb gets, so it can
// still be grabbed when the content is very long
const scrollBarMinThumb = 16

// scrollBarsVisible tells which scroll bars are shown. A bar has its own
// room at the edge of the widget and takes it from the view, so one bar
// can make the other one needed: the content fits the width only until
// the vertical bar appears. A bar never goes away when the other one
// appears, so the loop settles in two passes.
func (c *Widget) scrollBarsVisible() (barX, barY bool) {
	canX := c.allowScrollX && !c.hideScrollbarX
	canY := c.allowScrollY && !c.hideScrollbarY
	if !canX && !canY {
		return false, false
	}
	for i := 0; i < 3; i++ {
		newY := canY && c.innerHeight > c.h-c.scrollBarXRoom(barX)
		newX := canX && c.innerWidth > c.w-c.scrollBarYRoom(newY)
		if newX == barX && newY == barY {
			break
		}
		barX, barY = newX, newY
	}
	return
}

// scrollBarXRoom is the height the horizontal bar takes from the view
func (c *Widget) scrollBarXRoom(visible bool) int {
	if !visible {
		return 0
	}
	return c.scrollBarXSize + c.scrollBarInset
}

// scrollBarYRoom is the width the vertical bar takes from the view
func (c *Widget) scrollBarYRoom(visible bool) int {
	if !visible {
		return 0
	}
	return c.scrollBarYSize + c.scrollBarInset
}

// viewportSize is the size of the visible content area: the widget without
// its scroll bars
func (c *Widget) viewportSize() (int, int) {
	barX, barY := c.scrollBarsVisible()
	return max(0, c.w-c.scrollBarYRoom(barY)), max(0, c.h-c.scrollBarXRoom(barX))
}

// ViewportWidth is the width of the visible content area: the widget's
// width without the vertical scroll bar
func (c *Widget) ViewportWidth() int {
	w, _ := c.viewportSize()
	return w
}

// ViewportHeight is the height of the visible content area: the widget's
// height without the horizontal scroll bar
func (c *Widget) ViewportHeight() int {
	_, h := c.viewportSize()
	return h
}

// The parts of a scroll bar, along it: the arrow buttons at the ends, the
// track between them and the thumb on the track
const (
	scrollPartNone = iota
	scrollPartLineBack
	scrollPartLineForward
	scrollPartPageBack
	scrollPartPageForward
	scrollPartThumb
)

// scrollBarLineStep is how far an arrow button scrolls
const scrollBarLineStep = 20

// A press on an arrow button or the track repeats while held: first after
// the delay, then at the interval
const (
	scrollBarRepeatDelay    = 350 * time.Millisecond
	scrollBarRepeatInterval = 50 * time.Millisecond
)

// scrollBar is the geometry of one scroll bar. Along its axis: the bar from
// barPos and barLen long, the arrow buttons of btnLen at its ends, the
// track between them from trackPos and trackLen long, the thumb on the
// track. Across: the strip from crossPos and crossLen thick. All in the
// widget's coordinates.
type scrollBar struct {
	visible  bool
	vertical bool
	barPos   int
	barLen   int
	btnLen   int
	trackPos int
	trackLen int
	crossPos int
	crossLen int
	thumbPos int
	thumbLen int
	view     int // visible length of the content
	content  int // full length of the content
	scroll   int
}

// scrollRange is how far the content scrolls
func (b scrollBar) scrollRange() int {
	return max(0, b.content-b.view)
}

// scrollPerPixel is how much the content scrolls when the thumb moves by
// one pixel
func (b scrollBar) scrollPerPixel() float64 {
	free := b.trackLen - b.thumbLen
	if free <= 0 {
		return 0
	}
	return float64(b.scrollRange()) / float64(free)
}

// contains tells if the point in the widget's coordinates is on the bar
func (b scrollBar) contains(x, y int) bool {
	along, cross := b.axes(x, y)
	return b.visible && cross >= b.crossPos && cross < b.crossPos+b.crossLen && along >= b.barPos && along < b.barPos+b.barLen
}

// axes splits the point into the coordinate along the bar and across it
func (b scrollBar) axes(x, y int) (along, cross int) {
	if b.vertical {
		return y, x
	}
	return x, y
}

// partAt is the part of the bar at the point in the widget's coordinates
func (b scrollBar) partAt(x, y int) int {
	if !b.contains(x, y) {
		return scrollPartNone
	}
	along, _ := b.axes(x, y)
	switch {
	case along < b.trackPos:
		return scrollPartLineBack
	case along >= b.trackPos+b.trackLen:
		return scrollPartLineForward
	case b.thumbLen == 0:
		return scrollPartNone
	case along < b.thumbPos:
		return scrollPartPageBack
	case along >= b.thumbPos+b.thumbLen:
		return scrollPartPageForward
	}
	return scrollPartThumb
}

func (c *Widget) makeScrollBar(visible, vertical bool, barPos, barLen, crossPos, crossLen, view, content, scroll int) scrollBar {
	barLen = max(0, barLen)
	// The buttons are square, unless the bar is too short for them
	btnLen := min(crossLen, barLen/2)
	b := scrollBar{
		visible:  visible,
		vertical: vertical,
		barPos:   barPos,
		barLen:   barLen,
		btnLen:   btnLen,
		trackPos: barPos + btnLen,
		trackLen: barLen - btnLen*2,
		crossPos: crossPos,
		crossLen: crossLen,
		view:     view,
		content:  content,
		scroll:   scroll,
	}
	if !visible || b.trackLen == 0 || content <= 0 {
		return b
	}
	b.thumbLen = min(b.trackLen, max(scrollBarMinThumb, b.trackLen*view/content))
	if r := b.scrollRange(); r > 0 {
		b.thumbPos = b.trackPos + (b.trackLen-b.thumbLen)*min(max(scroll, 0), r)/r
	} else {
		b.thumbPos = b.trackPos
	}
	return b
}

// scrollBarX and scrollBarY are the geometry of the horizontal and the
// vertical scroll bars. Both bars stop short of the corner between them.
func (c *Widget) scrollBarX() scrollBar {
	barX, barY := c.scrollBarsVisible()
	vw, _ := c.viewportSize()
	inset := c.scrollBarInset
	right := c.w - inset
	if barY {
		right -= c.scrollBarYSize
	}
	return c.makeScrollBar(barX, false, inset, right-inset, c.h-inset-c.scrollBarXSize, c.scrollBarXSize, vw, c.innerWidth, c.scrollX)
}

func (c *Widget) scrollBarY() scrollBar {
	barX, barY := c.scrollBarsVisible()
	_, vh := c.viewportSize()
	inset := c.scrollBarInset
	bottom := c.h - inset
	if barX {
		bottom -= c.scrollBarXSize
	}
	return c.makeScrollBar(barY, true, inset, bottom-inset, c.w-inset-c.scrollBarYSize, c.scrollBarYSize, vh, c.innerHeight, c.scrollY)
}

func (c *Widget) scrollBarOf(vertical bool) scrollBar {
	if vertical {
		return c.scrollBarY()
	}
	return c.scrollBarX()
}

// inScrollBars tells if the point in the widget's coordinates is outside
// the view: on a scroll bar, the corner between them or the frame next to
// them
func (c *Widget) inScrollBars(x, y int) bool {
	vw, vh := c.viewportSize()
	return (vw < c.w && x >= vw) || (vh < c.h && y >= vh)
}

// clipToViewport limits the drawing to the view, keeping the content
// coordinates. Post-paint covers the whole widget and uses it for what
// must not go over the scroll bars, e.g. the header of a table.
func (c *Widget) clipToViewport(cnv *Canvas) {
	vw, vh := c.viewportSize()
	cnv.TranslateAndClip(c.scrollX, c.scrollY, vw, vh)
	cnv.translateBy(-c.scrollX, -c.scrollY)
}

// drawScrollBars draws the visible scroll bars: the tracks in their own
// room, the arrow buttons at their ends, the thumbs and the corner between
// the bars
func (c *Widget) drawScrollBars(cnv *Canvas) {
	bx, by := c.scrollBarX(), c.scrollBarY()
	for _, b := range []scrollBar{bx, by} {
		if b.visible {
			c.drawScrollBar(cnv, b)
		}
	}
	if bx.visible && by.visible {
		drawScrollBarTrack(cnv, by.crossPos, bx.crossPos, by.crossLen, bx.crossLen)
	}
}

// scrollBarHover returns the parts of the scroll bars at the point of the
// widget, as drawScrollBar highlights them
func (c *Widget) scrollBarHover(x, y int) [2]int {
	parts := [2]int{scrollPartNone, scrollPartNone}
	for i, b := range []scrollBar{c.scrollBarX(), c.scrollBarY()} {
		if b.visible {
			parts[i] = b.partAt(x, y)
		}
	}
	return parts
}

func (c *Widget) drawScrollBar(cnv *Canvas, b scrollBar) {
	// rect makes a rectangle from the coordinates along and across the bar
	rect := func(along, alongLen int) (int, int, int, int) {
		if b.vertical {
			return b.crossPos, along, b.crossLen, alongLen
		}
		return along, b.crossPos, alongLen, b.crossLen
	}
	hoverPart := scrollPartNone
	if c.IsHovered() {
		hoverPart = b.partAt(c.lastMouseAbsPosX, c.lastMouseAbsPosY)
	}
	pressedPart := scrollPartNone
	if c.scrollPressPart != scrollPartNone && c.scrollPressVertical == b.vertical {
		pressedPart = c.scrollPressPart
	}

	x, y, w, h := rect(b.barPos, b.barLen)
	drawScrollBarTrack(cnv, x, y, w, h)

	// A pressed page part of the track is shaded, as in the classic bars
	if pressedPart == scrollPartPageBack {
		x, y, w, h = rect(b.trackPos, b.thumbPos-b.trackPos)
		drawScrollBarTrack(cnv, x, y, w, h)
	}
	if pressedPart == scrollPartPageForward {
		x, y, w, h = rect(b.thumbPos+b.thumbLen, b.trackPos+b.trackLen-b.thumbPos-b.thumbLen)
		drawScrollBarTrack(cnv, x, y, w, h)
	}

	if b.btnLen > 0 {
		backDir, forwardDir := arrowLeft, arrowRight
		if b.vertical {
			backDir, forwardDir = arrowUp, arrowDown
		}
		x, y, w, h = rect(b.barPos, b.btnLen)
		drawScrollBarButton(cnv, x, y, w, h, backDir, hoverPart == scrollPartLineBack, pressedPart == scrollPartLineBack, b.scroll > 0)
		x, y, w, h = rect(b.trackPos+b.trackLen, b.btnLen)
		drawScrollBarButton(cnv, x, y, w, h, forwardDir, hoverPart == scrollPartLineForward, pressedPart == scrollPartLineForward, b.scroll < b.scrollRange())
	}

	if b.thumbLen > 0 {
		dragging := (b.vertical && c.scrollingY) || (!b.vertical && c.scrollingX)
		x, y, w, h = rect(b.thumbPos, b.thumbLen)
		drawScrollBarThumb(cnv, x, y, w, h, hoverPart == scrollPartThumb || dragging)
	}
}

// scrollBarMouseDown handles a press on the scroll bars: on a thumb it
// starts dragging it, on an arrow button it scrolls by a line, on the
// track by a page towards the press; the buttons and the track repeat
// while held. It returns false when the press is in the view.
func (c *Widget) scrollBarMouseDown(button MouseButton, x, y int) bool {
	if !c.inScrollBars(x, y) {
		return false
	}
	if button != MouseButtonLeft {
		return true
	}
	c.lastMouseAbsPosX = x
	c.lastMouseAbsPosY = y
	for _, b := range []scrollBar{c.scrollBarX(), c.scrollBarY()} {
		part := b.partAt(x, y)
		switch part {
		case scrollPartNone:
			continue
		case scrollPartThumb:
			if b.vertical {
				c.scrollingY = true
				c.scrollingYInitial = c.scrollY
				c.scrollingYInitialMousePos = y
			} else {
				c.scrollingX = true
				c.scrollingXInitial = c.scrollX
				c.scrollingXInitialMousePos = x
			}
		default:
			c.scrollPressPart = part
			c.scrollPressVertical = b.vertical
			c.scrollPressNext = time.Now().Add(scrollBarRepeatDelay)
			c.scrollBarStep(b.vertical, part)
		}
		return true
	}
	return true
}

// scrollBarStep scrolls as the part of the bar does: by a line for an arrow
// button, by a page for the track. A repeated step is made only while the
// mouse is still on the part: the paging stops when the thumb reaches it.
func (c *Widget) scrollBarStep(vertical bool, part int) {
	b := c.scrollBarOf(vertical)
	if b.partAt(c.lastMouseAbsPosX, c.lastMouseAbsPosY) != part {
		return
	}
	delta := 0
	line := scrollBarLineStep
	if c.scrollLineStep > 0 {
		line = c.scrollLineStep
	}
	switch part {
	case scrollPartLineBack:
		delta = -line
	case scrollPartLineForward:
		delta = line
	case scrollPartPageBack:
		delta = -b.view
	case scrollPartPageForward:
		delta = b.view
	}
	if vertical {
		c.setScrollY(c.scrollY + delta)
	} else {
		c.setScrollX(c.scrollX + delta)
	}
	c.checkScrolls()
	if c.form != nil {
		c.form.Update()
	}
}

// scrollBarRepeat repeats the step of the held arrow button or track
func (c *Widget) scrollBarRepeat() {
	if c.scrollPressPart == scrollPartNone {
		return
	}
	// The release went elsewhere, e.g. out of the window
	if c.form == nil || !c.form.mouseLeftButtonPressed {
		c.scrollPressPart = scrollPartNone
		return
	}
	if now := time.Now(); !now.Before(c.scrollPressNext) {
		c.scrollPressNext = now.Add(scrollBarRepeatInterval)
		c.scrollBarStep(c.scrollPressVertical, c.scrollPressPart)
	}
}

///////////////////////////////////////////////////////////
// Properties
///////////////////////////////////////////////////////////

func (c *Widget) SetProp(key string, value any) {
	c.props[key] = value

	if c.form != nil {
		w := c.form.WidgetById(c.Id())
		if w != nil {
			w.ProcessPropChange(key, value)
		}
	}
}

func (c *Widget) ProcessPropChange(key string, value interface{}) {
	// Default implementation does nothing
}

func (c *Widget) SetPropFunction(key string, f func()) {
	c.propsFunctions[key] = f
}

func (c *Widget) GetProp(key string) any {
	if value, ok := c.props[key]; ok {
		return value
	}
	return nil
}

func (c *Widget) GetPropFunction(key string) func() {
	if f, ok := c.propsFunctions[key]; ok {
		return f
	}
	return nil
}

func (c *Widget) GetPropString(key string, defaultValue string) string {
	v := c.GetProp(key)
	if v != nil {
		return fmt.Sprint(v)
	}
	return defaultValue
}

func (c *Widget) GetPropInt(key string, defaultValue int) int {
	v := c.GetProp(key)
	if v != nil {
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(rv.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return int(rv.Uint())
		case reflect.Float32, reflect.Float64:
			return int(math.Round(rv.Float()))
		case reflect.String:
			i, err := strconv.Atoi(rv.String())
			if err == nil {
				return i
			}
		}
	}
	return defaultValue
}

func (c *Widget) GetPropFloat64(key string, defaultValue float64) float64 {
	v := c.GetProp(key)
	if v != nil {
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Float32, reflect.Float64:
			return rv.Float()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return float64(rv.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return float64(rv.Uint())
		case reflect.String:
			var f float64
			f, err := strconv.ParseFloat(rv.String(), 64)
			if err == nil {
				return f
			}
		}
	}
	return defaultValue
}

func (c *Widget) GetPropBool(key string, defaultValue bool) bool {
	v := c.GetProp(key)
	if v != nil {
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Bool:
			return rv.Bool()
		case reflect.String:
			strVal := rv.String()
			strVal = strings.ToLower(strVal)
			if strVal == "true" || strVal == "1" {
				return true
			} else if strVal == "false" || strVal == "0" {
				return false
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return rv.Int() != 0
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return rv.Uint() != 0
		case reflect.Float32, reflect.Float64:
			return rv.Float() != 0.0
		}
	}
	return defaultValue
}

func (c *Widget) GetPropColor(key string, defaultValue string) color.Color {
	v := c.GetProp(key)
	if v != nil {
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.String {
			return ColorFromHex(rv.String())
		}
		return ColorFromHex(defaultValue)
	}
	return ColorFromHex(defaultValue)
}

func (c *Widget) GetHAlign(key string, defaultValue HAlign) HAlign {
	v := c.GetProp(key)
	if v != nil {
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.String:
			vStr := strings.ToLower(rv.String())
			switch vStr {
			case "left":
				return HAlignLeft
			case "center":
				return HAlignCenter
			case "right":
				return HAlignRight
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			intVal := int(rv.Int())
			if intVal >= int(HAlignLeft) && intVal <= int(HAlignRight) {
				return HAlign(intVal)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			uintVal := int(rv.Uint())
			if uintVal >= int(HAlignLeft) && uintVal <= int(HAlignRight) {
				return HAlign(uintVal)
			}
		}
	}
	return defaultValue
}

func (c *Widget) GetVAlign(key string, defaultValue VAlign) VAlign {
	v := c.GetProp(key)
	if v != nil {
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.String:
			vStr := strings.ToLower(rv.String())
			switch vStr {
			case "top":
				return VAlignTop
			case "center":
				return VAlignCenter
			case "bottom":
				return VAlignBottom
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			intVal := int(rv.Int())
			if intVal >= int(VAlignTop) && intVal <= int(VAlignBottom) {
				return VAlign(intVal)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			uintVal := int(rv.Uint())
			if uintVal >= int(VAlignTop) && uintVal <= int(VAlignBottom) {
				return VAlign(uintVal)
			}
		}
	}
	return defaultValue
}

////////////////////////////////////////////////////////////

func (c *Widget) SetOnFocused(onFocused func()) {
	c.onFocused = onFocused
}

func (c *Widget) SetOnFocusLost(onFocusLost func()) {
	c.onFocusLost = onFocusLost
}

func (c *Widget) Focus() {
	if !c.canBeFocused {
		return
	}
	if c.form == nil {
		return
	}
	// fmt.Println("Widget Focused", c.Name(), "Id:", c.Id(), "Type:", c.TypeName())
	widgetToFocus := c.form.WidgetById(c.Id())
	if widgetToFocus == nil {
		return
	}
	focusChanged := false
	previousFocusedWidget := c.form.focusedWidget

	if (c.form.focusedWidget != nil && c.form.focusedWidget.Id() != widgetToFocus.Id()) || previousFocusedWidget == nil {
		focusChanged = true
	}

	if focusChanged {
		if previousFocusedWidget != nil {
			previousFocusedWidget.ProcessFocusLost()
		}

		c.form.focusedWidget = widgetToFocus
		c.form.syncTextInput()
		c.form.Update()

		widgetToFocus.ProcessFocused()
	}
}

func (c *Widget) ProcessFocused() {
	if c.onFocused != nil {
		c.onFocused()
	}
	c.OnFocusChanged.Emit(true)
}

func (c *Widget) ProcessFocusLost() {
	if c.onFocusLost != nil {
		c.onFocusLost()
	}
	c.OnFocusChanged.Emit(false)
}

// widgetBase returns the Widget the widget is built on
func (c *Widget) widgetBase() *Widget {
	return c
}

// widgetLink is a connection of linkWhileShown: connect makes it and
// returns what undoes it
type widgetLink struct {
	connect    func() (disconnect func())
	disconnect func()
}

// linkWhileShown keeps a connection to something that outlives the widget
// (a model, an action, a data source) only while the widget is in an open
// form: made now if it is, when it gets into one, made again when a closed
// form is shown again; undone when the form closes or the widget leaves
// it. So a closed form isn't kept in memory, nor updated, by what it
// showed. connect also brings the widget up to date: what changed while it
// was not linked wasn't told. The function returned removes the link.
func (c *Widget) linkWhileShown(connect func() (disconnect func())) (remove func()) {
	l := &widgetLink{connect: connect}
	c.links = append(c.links, l)
	if c.linked {
		l.disconnect = connect()
	}
	return func() {
		if l.disconnect != nil {
			l.disconnect()
			l.disconnect = nil
		}
		c.links = slices.DeleteFunc(c.links, func(o *widgetLink) bool { return o == l })
	}
}

// setLinked makes or undoes the links of the widget (see linkWhileShown)
func (c *Widget) setLinked(linked bool) {
	if c.linked == linked {
		return
	}
	c.linked = linked
	for _, l := range slices.Clone(c.links) {
		if linked && l.disconnect == nil {
			l.disconnect = l.connect()
		} else if !linked && l.disconnect != nil {
			l.disconnect()
			l.disconnect = nil
		}
	}
}

func (c *Widget) IsFocused() bool {
	if c.form == nil {
		return false
	}
	return c.form.focusedWidget == c.form.WidgetById(c.Id())
}

func (c *Widget) IsHovered() bool {
	if c.form == nil {
		return false
	}
	return c.form.hoverWidget == c.form.WidgetById(c.Id())
}

func (c *Widget) Name() string {
	return c.name
}

// SetPosition places the widget, in its parent's coordinates. The layout of
// a grid places its children itself: their own positions last until the
// next layout.
func (c *Widget) SetPosition(x, y int) {
	c.layoutIfNeeded() // the changes made before are laid out first
	if x != c.x || y != c.y {
		c.geometryChanged()
	}
	c.x = x
	c.y = y
}

func (c *Widget) SetSize(w, h int) {
	c.layoutIfNeeded() // the changes made before are laid out first
	oldW := c.w
	oldH := c.h
	if w != oldW || h != oldH {
		c.geometryChanged()
	}
	c.w = w
	c.h = h
	c.updateLayout(oldW, oldH, w, h)
	c.checkScrolls()
	if w != oldW || h != oldH {
		c.OnResize.Emit(Size{w, h})
	}
}

func (c *Widget) SetMinSize(minWidth, minHeight int) {
	c.themeHeight = nil
	c.setSizeLimit(&c.minWidth, minWidth)
	c.setSizeLimit(&c.minHeight, minHeight)
	c.checkScrolls()
}

func (c *Widget) SetMaxSize(maxWidth, maxHeight int) {
	c.themeHeight = nil
	c.setSizeLimit(&c.maxWidth, maxWidth)
	c.setSizeLimit(&c.maxHeight, maxHeight)
	c.checkScrolls()
}

// setSizeLimit sets a minimum or maximum size; a change lays the form out
// again
func (c *Widget) setSizeLimit(limit *int, value int) {
	if *limit == value {
		return
	}
	*limit = value
	c.UpdateLayout()
}

// SetAnchors sets the edges of the parent the widget keeps its distance to
// when the parent changes its size, for a parent that places its children
// absolutely (SetAbsolutePositioning), as WinForms' Anchor: left and top by
// default; right only moves the widget with the right edge; left and right
// stretch it; none of a pair keeps it at the same place. A grid parent
// lays its children out itself.
func (c *Widget) SetAnchors(left, top, right, bottom bool) {
	c.anchorLeft, c.anchorTop, c.anchorRight, c.anchorBottom = left, top, right, bottom
}

func (c *Widget) SetOnClick(f func()) {
	c.SetPropFunction("onclick", f)
}

func (c *Widget) SetOnScrollChanged(f func(scrollX, scrollY int)) {
	c.onScrollChanged = f
}

func (c *Widget) SetOnPaint(f func(cnv *Canvas)) {
	c.onCustomPaint = f
}

func (c *Widget) SetOnPostPaint(f func(cnv *Canvas)) {
	c.onPostPaint = f
}

func (c *Widget) SetOnMouseDown(f func(button MouseButton, x int, y int, mods KeyModifiers) bool) {
	c.onMouseDown = f
}

func (c *Widget) SetOnMouseUp(f func(button MouseButton, x int, y int, mods KeyModifiers) bool) {
	c.onMouseUp = f
}

func (c *Widget) SetOnMouseDblClick(f func(button MouseButton, x int, y int, mods KeyModifiers) bool) {
	c.onMouseDblClick = f
}

func (c *Widget) SetOnMouseMove(f func(x int, y int, mods KeyModifiers) bool) {
	c.onMouseMove = f
}

func (c *Widget) SetOnMouseLeave(f func()) {
	c.onMouseLeave = f
}

func (c *Widget) SetOnMouseEnter(f func()) {
	c.onMouseEnter = f
}

func (c *Widget) SetOnKeyDown(f func(key Key, mods KeyModifiers) bool) {
	c.onKeyDown = f
}

func (c *Widget) SetOnKeyUp(f func(key Key, mods KeyModifiers) bool) {
	c.onKeyUp = f
}

func (c *Widget) SetOnChar(f func(char rune, mods KeyModifiers) bool) {
	c.onChar = f
}

func (c *Widget) SetOnMouseWheel(f func(deltaX, deltaY int) bool) {
	c.onMouseWheel = f
}

func (c *Widget) setScrollX(scrollX int) {
	if c.scrollX != scrollX {
		c.Update()
		c.scrollX = scrollX
		if c.onScrollChanged != nil {
			c.onScrollChanged(c.scrollX, c.scrollY)
		}
	}
}

func (c *Widget) setScrollY(scrollY int) {
	if c.scrollY != scrollY {
		c.Update()
		c.scrollY = scrollY
		if c.onScrollChanged != nil {
			c.onScrollChanged(c.scrollX, c.scrollY)
		}
	}
}

func (c *Widget) ScrollX() int {
	return c.scrollX
}

func (c *Widget) ScrollY() int {
	return c.scrollY
}

// SetScrollX scrolls the content horizontally to scrollX, kept within the content
func (c *Widget) SetScrollX(scrollX int) {
	c.setScrollX(scrollX)
	c.checkScrolls()
	c.form.Update()
}

// SetScrollY scrolls the content vertically to scrollY, kept within the content
func (c *Widget) SetScrollY(scrollY int) {
	c.setScrollY(scrollY)
	c.checkScrolls()
	c.form.Update()
}

// ScrollEnsureVisible scrolls the content so the point (x1, y1) of it is in
// the view
func (c *Widget) ScrollEnsureVisible(x1, y1 int) {
	vw, vh := c.viewportSize()

	if y1 < c.scrollY {
		c.setScrollY(y1)
	}
	if x1 < c.scrollX {
		c.setScrollX(x1)
	}
	// A widget not laid out yet or hidden has no visible area: scrolled
	// forward to the point, it would show the point at its left (top) edge
	// once it gets its size, the content before the point hidden
	if vh > 0 && y1 > c.scrollY+vh {
		c.setScrollY(y1 - vh)
	}
	if vw > 0 && x1 > c.scrollX+vw {
		c.setScrollX(x1 - vw)
	}
}

// getWidgetAt returns the child at the point, the topmost one (added last)
// where children overlap
func (c *Widget) getWidgetAt(x, y int) Widgeter {
	for i := len(c.widgets) - 1; i >= 0; i-- {
		w := c.widgets[i]
		innerWidth := w.Width()
		innerHeight := w.Height()
		//innerWidth := w.InnerWidth()
		//innerHeight := w.InnerHeight()
		if x >= w.X() && x < w.X()+innerWidth && y >= w.Y() && y < w.Y()+innerHeight {
			//fmt.Println("Widget found at", w.Name(), "at position", w.X(), w.Y(), "with size", innerWidth, innerHeight)
			return w
		}
	}
	return nil
}

func (c *Widget) findWidgetAt(x, y int) Widgeter {
	// The scroll bars belong to the widget itself
	if c.inScrollBars(x, y) {
		return c.form.WidgetById(c.Id())
	}

	x += c.scrollX
	y += c.scrollY

	innerWidget := c.getWidgetAt(x, y)
	if innerWidget != nil {
		return innerWidget.findWidgetAt(x-innerWidget.X(), y-innerWidget.Y())
	}
	return c.form.WidgetById(c.Id())
	//return c
}

// paintCoveredBackgrounds paints the backgrounds covered by an opaque child
// too (coveredByChild, Form.topCover): for the tests, which compare the
// frames painted with and without
var paintCoveredBackgrounds = false

// opaqueBackground reports whether the widget's paint starts by filling
// the whole of it with an opaque color, its background (see ProcessPaint):
// what was painted where it is before is not seen
func (c *Widget) opaqueBackground() bool {
	if !c.visible || c.w <= 0 || c.h <= 0 || !c.GetPropBool("autofillbackground", false) {
		return false
	}
	if c.backgroundColor == nil {
		// The theme's, as BackgroundColor gives it
		return themeBackgroundOpaque(&currentPalette, c.Role())
	}
	_, _, _, a := c.backgroundColor.RGBA()
	return a == 0xFFFF
}

// coveredByChild reports whether a child of the widget fills all of it
// with an opaque background (see opaqueBackground), so the widget's own
// background is not seen. Only at a scale of whole pixels: at a fractional
// one the child's pixels may end a pixel short of the widget's.
func (c *Widget) coveredByChild(cnv *Canvas) bool {
	if paintCoveredBackgrounds || cnv.scale != math.Trunc(cnv.scale) || cnv.state.hasXf {
		return false
	}
	if vw, vh := c.viewportSize(); vw < c.w || vh < c.h {
		return false // the scroll bars are painted over the background
	}
	for _, w := range c.widgets {
		x, y := w.X()-c.scrollX, w.Y()-c.scrollY
		if x <= 0 && y <= 0 && x+w.Width() >= c.w && y+w.Height() >= c.h && w.opaqueBackground() {
			return true
		}
	}
	return false
}

func (c *Widget) ProcessPaint(cnv *Canvas) {
	// Draw the background color if set, unless a child covers it
	autoFillBackground := c.GetPropBool("autofillbackground", false)
	if autoFillBackground && !c.coveredByChild(cnv) {
		backgroundColor := c.BackgroundColor()
		_, _, _, a := backgroundColor.RGBA()
		if a > 0 {
			cnv.SetColor(backgroundColor)
			cnv.FillRect(0, 0, c.w, c.h, backgroundColor)
		}
	}

	// The content is drawn in the view only, out of the scroll bars' room
	cnv.Save()
	if vw, vh := c.viewportSize(); vw < c.w || vh < c.h {
		cnv.TranslateAndClip(0, 0, vw, vh)
	}
	cnv.translateBy(-c.scrollX, -c.scrollY)

	if c.onCustomPaint != nil {
		c.onCustomPaint(cnv)
	}

	// Draw all child widgets; those outside the part of the frame repainted
	// are left as they are
	for _, w := range c.widgets {

		cnv.Save()
		cnv.TranslateAndClip(w.X(), w.Y(), w.Width(), w.Height())
		if !cnv.partial || !cnv.clipEmpty() {
			w.ProcessPaint(cnv)
		}
		cnv.Restore()
	}

	cnv.Restore()

	c.drawScrollBars(cnv)

	// Post-paint covers the whole widget, the scroll bars too: it draws
	// the frames
	if c.onPostPaint != nil {
		cnv.Save()
		cnv.translateBy(-c.scrollX, -c.scrollY)
		c.onPostPaint(cnv)
		cnv.Restore()
	}

	/*if !c.Enabled() {
		backgroundColor := color.RGBA{R: 55, G: 55, B: 55, A: 55}
		_, _, _, a := backgroundColor.RGBA()
		if a > 0 {
			cnv.SetColor(backgroundColor)
			cnv.FillRect(0, 0, c.w, c.h, backgroundColor)
		}
	}*/
}

func (c *Widget) ProcessMouseDown(button MouseButton, x int, y int, mods KeyModifiers) bool {
	if c.scrollBarMouseDown(button, x, y) {
		return true
	}

	// Apply scrolling
	x += c.scrollX
	y += c.scrollY

	// Delegate the mouse down event to the widgets
	processed := false
	childHit := false

	children := slices.Clone(c.widgets)       // a handler may remove children
	for i := len(children) - 1; i >= 0; i-- { // the topmost first
		w := children[i]
		if !c.hasChild(w) {
			continue
		}
		if x >= w.X() && x < w.X()+w.Width() && y >= w.Y() && y < w.Y()+w.Height() {
			processed = w.ProcessMouseDown(button, x-w.X(), y-w.Y(), mods)
			if processed {
				break
			}
			childHit = true
		}
	}

	// A right click on a child that didn't handle it opens this widget's
	// context menu: the click goes up to the nearest parent with a menu
	if !processed {
		contextMenuFound := false
		//if event.Button == MouseButtonRight {
		if button == MouseButtonRight {
			wX, wY := c.RectClientAreaOnWindow()
			if menu := c.ContextMenu(); menu != nil && c.form != nil {
				// A menu shared with a widget that left the form may be
				// detached: it is attached for the time it is open
				c.form.attachPopup(menu)
				menu.ShowMenu(wX+x-c.scrollX, wY+y-c.scrollY)
				contextMenuFound = true
			} /*else {
				if c.OnContextMenuNeed != nil {
					m := c.OnContextMenuNeed(me.X, me.Y)
					if m != nil {
						m.ShowMenu(wX+me.X-c.ScrollOffsetX(), wY+me.Y-c.ScrollOffsetY())
						contextMenuFound = true
					}
				}
			}*/
		}
		if contextMenuFound {
			processed = true
		}
	}

	// Other clicks on a child don't reach this widget's own handler
	if childHit {
		processed = true
	}

	if !processed && c.onMouseDown != nil {
		processed = c.onMouseDown(button, x, y, mods)
	}

	// "onclick" is fired on mouse-up (see Button.buttonProcessMouseUp), not
	// here on mouse-down, so a press can still be cancelled by dragging off
	// the widget before releasing - the standard button click semantics.

	return processed
}

func (c *Widget) ProcessMouseUp(button MouseButton, x int, y int, mods KeyModifiers, onlyForWidgetId string) bool {
	// If scrolling is active, stop it
	if c.scrollingX {
		c.scrollingX = false
		return true
	}

	// If scrolling is active, stop it
	if c.scrollingY {
		c.scrollingY = false
		return true
	}

	// The held arrow button or track stops repeating
	if c.scrollPressPart != scrollPartNone {
		c.scrollPressPart = scrollPartNone
		return true
	}

	x += c.scrollX
	y += c.scrollY

	for _, w := range slices.Clone(c.widgets) { // a handler may remove children
		if c.hasChild(w) {
			w.ProcessMouseUp(button, x-w.X(), y-w.Y(), mods, onlyForWidgetId)
		}
	}

	if c.onMouseUp != nil && onlyForWidgetId == c.Id() {
		c.onMouseUp(button, x, y, mods)
	}

	return false
}

func (c *Widget) ProcessMouseMove(x int, y int, mods KeyModifiers) bool {
	if c.form == nil {
		return false
	}

	if c.scrollingX {
		k := c.scrollBarX().scrollPerPixel()
		c.setScrollX(c.scrollingXInitial + int(math.Round(float64(x-c.scrollingXInitialMousePos)*k)))
		c.checkScrolls()
		return true
	}

	if c.scrollingY {
		k := c.scrollBarY().scrollPerPixel()
		c.setScrollY(c.scrollingYInitial + int(math.Round(float64(y-c.scrollingYInitialMousePos)*k)))
		c.checkScrolls()
		return true
	}

	// The part of the scroll bars under the mouse is highlighted
	if c.scrollBarHover(c.lastMouseAbsPosX, c.lastMouseAbsPosY) != c.scrollBarHover(x, y) {
		c.Update()
	}
	c.lastMouseAbsPosX = x
	c.lastMouseAbsPosY = y

	// While an arrow button or the track is held, the mouse only tells
	// where it is: the repeat goes on while it stays on the part
	if c.scrollPressPart != scrollPartNone {
		return true
	}

	// Over the scroll bars the content gets no moves, unless it is being
	// dragged with the button held
	if c.inScrollBars(x, y) && !c.form.mouseLeftButtonPressed {
		return true
	}

	x += c.scrollX
	y += c.scrollY

	c.lastMouseX = x
	c.lastMouseY = y

	processed := false

	for _, w := range slices.Clone(c.widgets) { // a handler may remove children
		if !c.hasChild(w) {
			continue
		}
		// Temporary process in the all widgets - perrormance issue
		//inWidget := true

		inWidget := x >= w.X() && x < w.X()+w.Width() && y >= w.Y() && y < w.Y()+w.Height()
		if c.form.mouseLeftButtonPressed && c.form.mouseLeftButtonPressedWidget != nil {
			pathToPressedWidget := c.form.mouseLeftButtonPressedWidget.FullPath()
			itemsInPathAsSet := make(map[string]bool)
			for _, item := range pathToPressedWidget {
				itemsInPathAsSet[item] = true
			}
			if _, ok := itemsInPathAsSet[w.Id()]; ok {
				inWidget = true // If the widget is in the path of the pressed widget, process it
			}
		}

		if inWidget {
			processed = w.ProcessMouseMove(x-w.X(), y-w.Y(), mods)
			if processed {
				break
			}
		}
	}

	if !processed && c.onMouseMove != nil {
		processed = c.onMouseMove(x, y, mods)
		// What the handler changed is in the widget: the form repaints
		// only the widgets that asked for it after a move
		c.Update()
		return processed
	}

	return processed
}

func (c *Widget) ProcessMouseLeave() bool {
	if c.onMouseLeave != nil {
		c.onMouseLeave()
	}
	c.Update()
	return true
}

func (c *Widget) ProcessMouseEnter() bool {
	if c.onMouseEnter != nil {
		c.onMouseEnter()
	}
	c.Update()
	return true
}

func (c *Widget) ProcessKeyDown(key Key, mods KeyModifiers) bool {
	processed := false

	if !processed && c.onKeyDown != nil {
		processed = c.onKeyDown(key, mods)
	}

	return processed
}

func (c *Widget) ProcessKeyUp(key Key, mods KeyModifiers) bool {
	processed := false

	/*for _, w := range c.widgets {
		processed = w.ProcessKeyUp(key, mods)
		if processed {
			break
		}
	}*/

	if !processed && c.onKeyUp != nil {
		processed = c.onKeyUp(key, mods)
	}

	return processed
}

func (c *Widget) ProcessMouseDblClick(button MouseButton, x int, y int, mods KeyModifiers) bool {
	// On the scroll bars the second press of a double click is one more
	// press: a quick double click on an arrow scrolls by two lines
	if c.inScrollBars(x, y) {
		c.scrollBarMouseDown(button, x, y)
		return true
	}

	x += c.scrollX
	y += c.scrollY

	processed := false

	children := slices.Clone(c.widgets)       // a handler may remove children
	for i := len(children) - 1; i >= 0; i-- { // the topmost first
		w := children[i]
		if !c.hasChild(w) {
			continue
		}
		if x >= w.X() && x < w.X()+w.Width() && y >= w.Y() && y < w.Y()+w.Height() {
			processed = w.ProcessMouseDblClick(button, x-w.X(), y-w.Y(), mods)
			if processed {
				break
			}
			processed = true
		}
	}

	if !processed && c.onMouseDblClick != nil {
		processed = c.onMouseDblClick(button, x, y, mods)
	}

	return processed
}

func (c *Widget) ProcessChar(char rune, mods KeyModifiers) bool {
	processed := false

	/*for _, w := range c.widgets {
		processed = w.ProcessChar(char, mods)
		if processed {
			break
		}
	}*/

	if !processed && c.onChar != nil {
		processed = c.onChar(char, mods)
	}

	return processed
}

func (c *Widget) ProcessMouseWheel(deltaX, deltaY int) bool {
	hoverWidget := c.getWidgetAt(c.lastMouseX, c.lastMouseY)
	if hoverWidget != nil {
		processed := hoverWidget.ProcessMouseWheel(deltaX, deltaY)
		if processed {
			return true
		}
	}

	if c.onMouseWheel != nil {
		c.onMouseWheel(deltaX, deltaY)
		// As after a move: the form repaints the widgets that ask for it
		c.Update()
		return true
	}

	vw, vh := c.viewportSize()

	if deltaY != 0 && c.allowScrollY && c.InnerHeight() > vh {
		c.setScrollY(c.scrollY - deltaY*30) // Adjust the scroll speed as needed
		c.checkScrolls()
		return true
	}

	if deltaX != 0 && c.allowScrollX && c.InnerWidth() > vw {
		c.setScrollX(c.scrollX - deltaX*30) // Adjust the scroll speed as needed
		c.checkScrolls()
		return true
	}

	/*if (c.allowScrollX || c.allowScrollY) && (c.innerWidth > c.w || c.innerHeight > c.h) {
		if c.allowScrollX {
			c.scrollX -= deltaX * 30
		}
		if c.allowScrollY {
			c.scrollY -= deltaY * 30
		}
		c.checkScrolls()
		return true
	}*/

	return false
}

func (c *Widget) ProcessTimer() {
	c.scrollBarRepeat()

	// A timer may stop (or start) timers: the list may change meanwhile
	for _, t := range slices.Clone(c.timers) {
		t.tick()
	}

	for _, w := range c.widgets {
		w.ProcessTimer()
	}
}

// checkScrolls keeps the scroll offsets within the content: the view can't
// go past its end
func (c *Widget) checkScrolls() {
	vw, vh := c.viewportSize()

	if c.allowScrollX {
		if c.scrollX > c.innerWidth-vw {
			c.setScrollX(c.innerWidth - vw)
		}
		if c.scrollX < 0 {
			c.setScrollX(0)
		}
	}

	if c.allowScrollY {
		if c.scrollY > c.innerHeight-vh {
			c.setScrollY(c.innerHeight - vh)
		}
		if c.scrollY < 0 {
			c.setScrollY(0)
		}
	}
}

// Anchors returns the edges set by SetAnchors
func (c *Widget) Anchors() (left, top, right, bottom bool) {
	return c.anchorLeft, c.anchorTop, c.anchorRight, c.anchorBottom
}

func (c *Widget) SetAbsolutePositioning(absolute bool) {
	c.absolutePositioning = absolute
	c.SetProp("absolutepositioning", absolute)
}

func (c *Widget) SetXExpandable(expandable bool) {
	//c.xExpandable = expandable
	c.SetProp("xexpandable", expandable)
}

func (c *Widget) SetYExpandable(expandable bool) {
	//c.yExpandable = expandable
	c.SetProp("yexpandable", expandable)
}

func (c *Widget) SetMinWidth(minWidth int) {
	c.setSizeLimit(&c.minWidth, minWidth)
}

func (c *Widget) SetMinHeight(minHeight int) {
	c.themeHeight = nil
	c.setSizeLimit(&c.minHeight, minHeight)
}

func (c *Widget) SetMaxWidth(maxWidth int) {
	c.setSizeLimit(&c.maxWidth, maxWidth)
}

func (c *Widget) SetMaxHeight(maxHeight int) {
	c.themeHeight = nil
	c.setSizeLimit(&c.maxHeight, maxHeight)
}

func (c *Widget) AppendPopupWidget(w Widgeter) {
	if w != nil {
		// A popup that is open already moves to the top, it isn't added
		// twice: a copy left in the list would stay open after the close
		for i, p := range c.PopupWidgets {
			if p.Id() == w.Id() {
				c.PopupWidgets = append(c.PopupWidgets[:i], c.PopupWidgets[i+1:]...)
				break
			}
		}
		w.setPreviousFocusedWidget(c.form.focusedWidget)
		c.PopupWidgets = append(c.PopupWidgets, w)
		w.SetParentWidgetId(c.form.Panel().Id())
		registerWidget(w)
		w.attachToForm(w, w.Form())
	}
	c.form.syncPopupWindows()
	c.form.Update()
}

func (c *Widget) CloseAfterPopupWidget(w Widgeter) {
	foundIndex := -1
	for index, popupWidget := range c.PopupWidgets {
		if popupWidget.Id() == w.Id() {
			foundIndex = index
			break
		}
	}

	if foundIndex > -1 {
		foundIndex++

		closed := slices.Clone(c.PopupWidgets[foundIndex:])
		for _, popupWidget := range closed {
			previousFocusedWidget := popupWidget.getPreviousFocusedWidget()
			popupWidget.ProcessClosePopup()
			if previousFocusedWidget != nil {
				previousFocusedWidget.Focus()
			}
		}

		// All the popups above w are closed: all go from the list, not only
		// the first of them
		c.PopupWidgets = c.PopupWidgets[:foundIndex]
		c.ClearFocus()
		c.form.syncPopupWindows()
		c.form.updateHover()
		c.form.Update()
		releasePopups(closed)
	}
}

func (c *Widget) CloseAllPopup() {
	closed := c.PopupWidgets
	for _, popupWidget := range closed {
		previousFocusedWidget := popupWidget.getPreviousFocusedWidget()
		popupWidget.ProcessClosePopup()
		if previousFocusedWidget != nil {
			previousFocusedWidget.Focus()
		}
	}

	c.ClearFocus()

	c.PopupWidgets = make([]Widgeter, 0)
	c.form.syncPopupWindows()
	c.form.updateHover()
	c.form.Update()
	releasePopups(closed)
}

func (c *Widget) CloseTopPopup() {
	if len(c.PopupWidgets) == 0 {
		return

	}

	c.ClearFocus()

	top := c.PopupWidgets[len(c.PopupWidgets)-1]
	previousFocusedWidget := top.getPreviousFocusedWidget()
	top.ProcessClosePopup()
	c.PopupWidgets = c.PopupWidgets[:len(c.PopupWidgets)-1]
	c.form.syncPopupWindows()
	if previousFocusedWidget != nil {
		previousFocusedWidget.Focus()
	}
	// The mouse is now over what was under the popup
	c.form.updateHover()
	releasePopups([]Widgeter{top})
}

// releasePopups detaches from the form the closed popups that were attached
// only to be shown (see Form.attachPopup): a menu built for one right click
// leaves the registry of the widgets, and its items the actions they follow.
// The menus a widget or the menu bar owns stay attached with their owner.
func releasePopups(closed []Widgeter) {
	for _, w := range closed {
		b := w.widgetBase()
		if b.detachOnPopupClose && !b.isOpenPopupWidget() {
			b.detachOnPopupClose = false
			w.attachToForm(w, nil)
		}
	}
}

func (c *Widget) ProcessClosePopup() {
}

func (c *Widget) ClearFocus() {
	if c.form != nil && c.form.focusedWidget != nil {
		c.form.focusedWidget.ProcessFocusLost()
		c.form.focusedWidget = nil
		c.form.syncTextInput()
		c.form.Update()
	}
}

// var updateLayoutStack int

func (c *Widget) updateLayout(oldWidth, oldHeight, newWidth, newHeight int) {
	//fmt.Println("Begin Widget", c.name, "layout updated:", "Width:", c.w, "Height:", c.h, "InnerWidth:", c.innerWidth, "InnerHeight:", c.innerHeight)

	if c.form == nil {
		return
	}

	if c.form.layoutingBlockStack > 0 {
		return
	}

	for _, popupWidget := range c.PopupWidgets {
		popupWidget.updateLayout(oldWidth, oldHeight, newWidth, newHeight)
	}

	if c.absolutePositioning {
		// The children follow the anchored edges of the change of the size
		dw, dh := 0, 0
		if oldWidth > 0 && oldHeight > 0 {
			dw, dh = newWidth-oldWidth, newHeight-oldHeight
		}
		for _, w := range c.widgets {
			b := w.widgetBase()
			x, width := anchored(w.X(), w.Width(), dw, b.anchorLeft, b.anchorRight)
			y, height := anchored(w.Y(), w.Height(), dh, b.anchorTop, b.anchorBottom)
			w.SetSize(width, height)
			w.SetPosition(x, y)
		}
	} else {
		c.layoutGridInViewport()
	}

	/*duration := time.Since(dt)
	prefix := ""
	for i := 0; i < updateLayoutStack; i++ {
		prefix += "."
	}
	fmt.Println(prefix+"Widget", c.name, "layout updated:", "type", c.typeName, "Width:", c.w, "Height:", c.h, "InnerWidth:", c.innerWidth, "InnerHeight:", c.innerHeight, "Duration:", duration)*/
}

// layoutGridInViewport lays the children out in the view. The view depends
// on the scroll bars and the bars on the size of the laid out content, so
// the layout is repeated while the view changes. The content doesn't
// shrink when the view does, so a bar that appears stays and two repeats
// are enough; the last one keeps the smaller view in any case, so the
// content is never under a bar.
func (c *Widget) layoutGridInViewport() {
	vw, vh := c.w, c.h
	if c.allowScrollX || c.allowScrollY {
		vw, vh = c.viewportSize()
	}
	for pass := 0; ; pass++ {
		c.layoutGrid(vw, vh)
		if len(c.widgets) == 0 {
			return
		}
		c.updateInnerSizeFromChildren(vw, vh)
		newW, newH := c.viewportSize()
		if newW == vw && newH == vh {
			break
		}
		if pass == 2 {
			// Still changing: lay out once more in the smaller view
			vw, vh = min(vw, newW), min(vh, newH)
			c.layoutGrid(vw, vh)
			c.updateInnerSizeFromChildren(vw, vh)
			break
		}
		vw, vh = newW, newH
	}
	c.checkScrolls()
}

// layoutGrid places the children in the grid cells within the area of
// fullWidth x fullHeight
func (c *Widget) layoutGrid(fullWidth, fullHeight int) {
	panelPadding := c.GetPropInt("padding", 2)
	cellPadding := c.GetPropInt("spacing", 2)

	cells := c.gridCells()
	_, _, maxX, allCellPaddingX := c.makeColumnsInfo(fullWidth, cells)
	columnsInfo, _, _, _ := c.makeColumnsInfo(fullWidth-(panelPadding+allCellPaddingX+panelPadding), cells)

	_, _, maxY, allCellPaddingY := c.makeRowsInfo(fullHeight, cells)
	rowsInfo, _, _, _ := c.makeRowsInfo(fullHeight-(panelPadding+allCellPaddingY+panelPadding+c.insetTop), cells)

	/*if strings.Contains(c.name, "Top") {
		fmt.Println("RowsInfo:")
		for yy := minY; yy <= maxY; yy++ {
			if rowInfo, ok := rowsInfo[yy]; ok {
				fmt.Printf("Row %d: minHeight=%d, maxHeight=%d, expandable=%t, height=%d, collapsed=%t\n",
					yy, rowInfo.minHeight, rowInfo.maxHeight, rowInfo.expandable, rowInfo.height, rowInfo.collapsed)
			}
		}
	}*/

	// Where the columns and the rows start, and how large they are
	colX, colW := map[int]int{}, map[int]int{}
	xOffset := panelPadding
	for _, x := range sortedKeys(columnsInfo) {
		if colInfo, ok := columnsInfo[x]; ok {
			colX[x], colW[x] = xOffset, colInfo.width
			xOffset += colInfo.width
			if colInfo.width > 0 && x < maxX {
				xOffset += cellPadding
			}
		}
	}
	rowY, rowH := map[int]int{}, map[int]int{}
	yOffset := panelPadding + c.insetTop
	for _, y := range sortedKeys(rowsInfo) {
		if rowInfo, ok := rowsInfo[y]; ok {
			rowY[y], rowH[y] = yOffset, rowInfo.height
			yOffset += rowInfo.height
			if rowInfo.height > 0 && y < maxY {
				yOffset += cellPadding
			}
		}
	}
	// extent returns the start and the size of the lines [first, first+span)
	// that exist, the padding between them included
	colKeys, rowKeys := sortedKeys(colX), sortedKeys(rowY)
	extent := func(starts, sizes map[int]int, keys []int, first, span int) (int, int) {
		start, end := starts[first], starts[first]+sizes[first]
		if lines := spannedLines(keys, first, span); len(lines) > 0 {
			last := lines[len(lines)-1]
			end = max(end, starts[last]+sizes[last])
		}
		return start, end - start
	}

	for cell, ws := range cells {
		if _, ok := colX[cell.x]; !ok {
			continue
		}
		if _, ok := rowY[cell.y]; !ok {
			continue
		}
		for _, w := range ws {
			b := w.widgetBase()
			cX, wWidth := extent(colX, colW, colKeys, cell.x, b.gridColSpanOrOne())
			cY, wHeight := extent(rowY, rowH, rowKeys, cell.y, b.gridRowSpanOrOne())
			wWidth = min(wWidth, w.MaxWidth())
			wHeight = min(wHeight, w.MaxHeight())
			w.SetPosition(cX, cY)
			w.SetSize(wWidth, wHeight)
		}
	}

	for _, w := range c.widgets {
		if !w.IsVisible() {
			w.SetSize(0, 0)
		}
	}
}

// updateInnerSizeFromChildren sets the content size to what the children
// take, at least the view of vw x vh
func (c *Widget) updateInnerSizeFromChildren(vw, vh int) {
	innerWidth := 0
	innerHeight := 0

	for _, w := range c.widgets {
		if w.IsVisible() {
			if w.X()+w.Width() > innerWidth {
				innerWidth = w.X() + w.Width()
			}
			if w.Y()+w.Height() > innerHeight {
				innerHeight = w.Y() + w.Height()
			}
		}
	}

	c.innerWidth = max(innerWidth, vw)
	c.innerHeight = max(innerHeight, vh)
}

func (c *Widget) makeColumnsInfo(fullWidth int, cells map[gridCell][]Widgeter) (map[int]*ContainerGridColumnInfo, int, int, int) {
	//fmt.Println("makeColumnsInfo", makeColumnsInfoCounter)

	// panelPadding := c.GetPropInt("padding", 2)
	cellPadding := c.GetPropInt("spacing", 2)

	minX := MaxInt
	minY := MaxInt

	maxX := MinInt
	maxY := MinInt

	// Detect range of grid coordinates
	for _, w := range c.widgets {
		if w.GridX() < minX {
			minX = w.GridX()
		}
		if w.GridX() > maxX {
			maxX = w.GridX()
		}
		if w.GridY() < minY {
			minY = w.GridY()
		}
		if w.GridY() > maxY {
			maxY = w.GridY()
		}
	}

	columnsInfo := make(map[int]*ContainerGridColumnInfo)
	hasExpandableColumns := false

	// Fill columnsInfo
	lines := occupiedLines(cells)
	for _, x := range lines.cols {
		var colInfo ContainerGridColumnInfo
		colInfo.minWidth = MinInt
		colInfo.maxWidth = MaxInt
		colInfo.expandable = false
		found := false

		for _, y := range lines.colRows[x] {
			for _, w := range cells[gridCell{x, y}] {
				found = true
				if w.widgetBase().gridColSpanOrOne() > 1 {
					continue
				}
				if w.XExpandable() {
					colInfo.expandable = true // Found expandable by X
					hasExpandableColumns = true
				}
				found = true
			}
		}

		colInfo.stretch = 1
		if stretch := c.columnStretch[x]; stretch > 0 {
			colInfo.stretch = stretch
			colInfo.expandable = true
			hasExpandableColumns = true
		}

		if colInfo.expandable {
			colInfo.minWidth = MinInt
			colInfo.maxWidth = MinInt

			for _, y := range lines.colRows[x] {
				for _, w := range cells[gridCell{x, y}] {
					if w.widgetBase().gridColSpanOrOne() > 1 {
						continue
					}
					wMinWidth := w.MinWidth()
					if wMinWidth > colInfo.minWidth {
						colInfo.minWidth = wMinWidth
					}
					wMaxWidth := w.MaxWidth()
					if wMaxWidth > colInfo.maxWidth {
						colInfo.maxWidth = wMaxWidth
					}
				}
			}

		} else {
			colInfo.minWidth = MinInt
			colInfo.maxWidth = MinInt

			for _, y := range lines.colRows[x] {
				for _, w := range cells[gridCell{x, y}] {
					if w.widgetBase().gridColSpanOrOne() > 1 {
						continue
					}
					wMinWidth := w.MinWidth()
					if wMinWidth > colInfo.minWidth {
						colInfo.minWidth = w.MinWidth()
					}
					if wMinWidth > colInfo.maxWidth {
						colInfo.maxWidth = w.MaxWidth()
					}
					/*if w.MaxWidth() < colInfo.maxWidth {
						colInfo.maxWidth = w.MaxWidth()
					}*/
				}
			}
		}

		// A line with only widgets spanning from it: nothing of its own
		if colInfo.minWidth == MinInt {
			colInfo.minWidth = 0
		}
		if colInfo.maxWidth == MinInt {
			colInfo.maxWidth = 0
			if colInfo.expandable {
				colInfo.maxWidth = MaxInt
			}
		}

		if found {
			columnsInfo[x] = &colInfo
		}
	}

	// The widgets spanning lines: the lines they span get the room they need
	// (the last one gets what is missing), and grow if they do
	colKeys := sortedKeys(columnsInfo)
	for _, ws := range cells {
		for _, w := range ws {
			span := w.widgetBase().gridColSpanOrOne()
			if span <= 1 {
				continue
			}
			var spanned []*ContainerGridColumnInfo
			for _, line := range spannedLines(colKeys, w.GridX(), span) {
				spanned = append(spanned, columnsInfo[line])
			}
			if len(spanned) == 0 {
				continue
			}
			have := cellPadding * (len(spanned) - 1)
			expandable := false
			for _, info := range spanned {
				have += info.minWidth
				expandable = expandable || info.expandable
			}
			last := spanned[len(spanned)-1]
			if need := w.MinWidth() - have; need > 0 {
				last.minWidth += need
				last.maxWidth = max(last.maxWidth, last.minWidth)
			}
			if w.XExpandable() && !expandable {
				last.expandable = true
				last.maxWidth = MaxInt
				hasExpandableColumns = true
			}
		}
	}

	if hasExpandableColumns {
		hasNonExpandable := false
		for _, colInfo := range columnsInfo {
			if !colInfo.expandable {
				hasNonExpandable = true
				break
			}
		}
		if hasNonExpandable {
			for _, colInfo := range columnsInfo {
				if !colInfo.expandable {
					colInfo.width = colInfo.minWidth
					colInfo.collapsed = true
				}
			}
		}
	}

	width := fullWidth

	for {
		readyWidth := 0
		for _, colInfo := range columnsInfo {
			readyWidth += colInfo.width
		}
		deltaWidth := width - readyWidth
		countOfColumnCanChange := 0
		for _, colInfo := range columnsInfo {
			if deltaWidth > 0 {
				if colInfo.width < colInfo.maxWidth {
					if !colInfo.collapsed {
						countOfColumnCanChange++
					}
				}
			} else {
				if deltaWidth < 0 {
					if colInfo.width > colInfo.minWidth {
						if !colInfo.collapsed {
							countOfColumnCanChange++
						}
					}
				}
			}
		}

		if countOfColumnCanChange > 0 && deltaWidth != 0 {
			// The columns share the change by their stretch weights (all 1:
			// equally)
			canChange := func(colInfo *ContainerGridColumnInfo) bool {
				return !colInfo.collapsed && (deltaWidth > 0 && colInfo.width < colInfo.maxWidth || deltaWidth < 0 && colInfo.width > colInfo.minWidth)
			}
			weights := 0
			for _, colInfo := range columnsInfo {
				if canChange(colInfo) {
					weights += colInfo.stretch
				}
			}
			// Only the columns counted in weights get a share: a column at
			// its limit would be clamped back, and a share given to it would
			// count as a move while nothing changed (an endless loop)
			moved := false
			for _, colInfo := range columnsInfo {
				if canChange(colInfo) {
					pix := deltaWidth * colInfo.stretch / weights
					if pix != 0 {
						moved = true
					}
					colInfo.width += pix
				}
			}
			if !moved {
				break
			}
		} else {
			break
		}

		for _, colInfo := range columnsInfo {
			if colInfo.width > colInfo.maxWidth {
				colInfo.width = colInfo.maxWidth
			}
			if colInfo.width < colInfo.minWidth {
				colInfo.width = colInfo.minWidth
			}
		}
	}

	allCellPadding := len(columnsInfo) - 1
	allCellPadding *= cellPadding
	if allCellPadding < 0 {
		allCellPadding = 0
	}

	return columnsInfo, minX, maxX, allCellPadding

}

func (c *Widget) makeRowsInfo(fullHeight int, cells map[gridCell][]Widgeter) (map[int]*ContainerGridRowInfo, int, int, int) {
	cellPadding := c.GetPropInt("spacing", 2)

	// The smallest and the largest index of the rows and columns
	minX := MaxInt
	minY := MaxInt
	maxX := MinInt
	maxY := MinInt
	for _, w := range c.widgets {
		if w.GridX() < minX {
			minX = w.GridX()
		}
		if w.GridX() > maxX {
			maxX = w.GridX()
		}
		if w.GridY() < minY {
			minY = w.GridY()
		}
		if w.GridY() > maxY {
			maxY = w.GridY()
		}
	}

	// Preparing
	rowsInfo := make(map[int]*ContainerGridRowInfo)
	hasExpandableRows := false

	// The main loop over the rows
	lines := occupiedLines(cells)
	for _, y := range lines.rows {
		var rowInfo ContainerGridRowInfo
		rowInfo.minHeight = MinInt // No minimum height of the row yet
		rowInfo.maxHeight = MaxInt // No maximum height of the row yet
		rowInfo.expandable = false // Not expandable until a widget makes it so
		found := false             // Whether the row has any widgets at all

		// If any widget in the row is expandable, set the expandable flag for the row
		for _, x := range lines.rowCols[y] {
			for _, w := range cells[gridCell{x, y}] {
				found = true
				if w.widgetBase().gridRowSpanOrOne() > 1 {
					continue
				}
				if w.YExpandable() {
					rowInfo.expandable = true // Found expandable by Y
					hasExpandableRows = true
				}
				found = true
			}
		}

		rowInfo.stretch = 1
		if stretch := c.rowStretch[y]; stretch > 0 {
			rowInfo.stretch = stretch
			rowInfo.expandable = true
			hasExpandableRows = true
		}

		if rowInfo.expandable {
			rowInfo.minHeight = MinInt
			rowInfo.maxHeight = MinInt

			for _, x := range lines.rowCols[y] {
				for _, w := range cells[gridCell{x, y}] {
					if w.widgetBase().gridRowSpanOrOne() > 1 {
						continue
					}
					wMinHeight := w.MinHeight()
					if wMinHeight > rowInfo.minHeight {
						rowInfo.minHeight = wMinHeight
					}
					wMaxHeight := w.MaxHeight()
					if wMaxHeight > rowInfo.maxHeight {
						rowInfo.maxHeight = wMaxHeight
					}
				}
			}

		} else {
			rowInfo.minHeight = MinInt
			rowInfo.maxHeight = MinInt

			for _, x := range lines.rowCols[y] {
				for _, w := range cells[gridCell{x, y}] {
					if w.widgetBase().gridRowSpanOrOne() > 1 {
						continue
					}
					wMinHeight := w.MinHeight()
					if wMinHeight > rowInfo.minHeight {
						rowInfo.minHeight = wMinHeight
					}
					if wMinHeight > rowInfo.maxHeight {
						rowInfo.maxHeight = w.MaxHeight()
					}
					/*if w.MaxWidth() < colInfo.maxWidth {
						colInfo.maxWidth = w.MaxWidth()
					}*/
				}
			}
		}

		// A line with only widgets spanning from it: nothing of its own
		if rowInfo.minHeight == MinInt {
			rowInfo.minHeight = 0
		}
		if rowInfo.maxHeight == MinInt {
			rowInfo.maxHeight = 0
			if rowInfo.expandable {
				rowInfo.maxHeight = MaxInt
			}
		}

		if found {
			rowsInfo[y] = &rowInfo
		}
	}

	// The widgets spanning lines: the lines they span get the room they need
	// (the last one gets what is missing), and grow if they do
	rowKeys := sortedKeys(rowsInfo)
	for _, ws := range cells {
		for _, w := range ws {
			span := w.widgetBase().gridRowSpanOrOne()
			if span <= 1 {
				continue
			}
			var spanned []*ContainerGridRowInfo
			for _, line := range spannedLines(rowKeys, w.GridY(), span) {
				spanned = append(spanned, rowsInfo[line])
			}
			if len(spanned) == 0 {
				continue
			}
			have := cellPadding * (len(spanned) - 1)
			expandable := false
			for _, info := range spanned {
				have += info.minHeight
				expandable = expandable || info.expandable
			}
			last := spanned[len(spanned)-1]
			if need := w.MinHeight() - have; need > 0 {
				last.minHeight += need
				last.maxHeight = max(last.maxHeight, last.minHeight)
			}
			if w.YExpandable() && !expandable {
				last.expandable = true
				last.maxHeight = MaxInt
				hasExpandableRows = true
			}
		}
	}

	if hasExpandableRows {
		hasNonExpandable := false
		for _, rowInfo := range rowsInfo {
			if !rowInfo.expandable {
				hasNonExpandable = true
				break
			}
		}
		if hasNonExpandable {
			for _, rowsInfo := range rowsInfo {
				if !rowsInfo.expandable {
					rowsInfo.height = rowsInfo.minHeight
					rowsInfo.collapsed = true
				}
			}
		}
	}

	height := fullHeight

	for {
		readyHeight := 0
		for _, rowInfo := range rowsInfo {
			readyHeight += rowInfo.height
		}
		deltaHeight := height - readyHeight
		countOfRowCanChange := 0
		for _, rowInfo := range rowsInfo {
			if deltaHeight > 0 {
				if rowInfo.height < rowInfo.maxHeight {
					if !rowInfo.collapsed {
						countOfRowCanChange++
					}
				}
			} else {
				if deltaHeight < 0 {
					if rowInfo.height > rowInfo.minHeight {
						if !rowInfo.collapsed {
							countOfRowCanChange++
						}
					}
				}
			}
		}

		if countOfRowCanChange > 0 && deltaHeight != 0 {
			// The rows share the change by their stretch weights (all 1:
			// equally)
			canChange := func(rowInfo *ContainerGridRowInfo) bool {
				return !rowInfo.collapsed && (deltaHeight > 0 && rowInfo.height < rowInfo.maxHeight || deltaHeight < 0 && rowInfo.height > rowInfo.minHeight)
			}
			weights := 0
			for _, rowInfo := range rowsInfo {
				if canChange(rowInfo) {
					weights += rowInfo.stretch
				}
			}
			// Only the rows counted in weights get a share (see makeColumnsInfo)
			moved := false
			for _, rowInfo := range rowsInfo {
				if canChange(rowInfo) {
					pix := deltaHeight * rowInfo.stretch / weights
					if pix != 0 {
						moved = true
					}
					rowInfo.height += pix
				}
			}
			if !moved {
				break
			}
		} else {
			break
		}

		for _, rowInfo := range rowsInfo {
			if rowInfo.height > rowInfo.maxHeight {
				rowInfo.height = rowInfo.maxHeight
			}
			if rowInfo.height < rowInfo.minHeight {
				rowInfo.height = rowInfo.minHeight
			}
		}
	}

	allCellPadding := len(rowsInfo) - 1
	allCellPadding *= cellPadding
	if allCellPadding < 0 {
		allCellPadding = 0
	}

	return rowsInfo, minY, maxY, allCellPadding
}

// gridCell is a cell of a container's grid: column x, row y
type gridCell struct{ x, y int }

// gridCells maps the cells of the grid to their widgets, as
// getWidgetInGridCell finds them: the first visible widget of the cell in
// the order they were added. Made once per pass of the layout - looking up
// every cell among all the children made laying out a container of N
// widgets O(N^2), and adding N widgets O(N^3).
// gridCells returns the visible children by grid cell. Several widgets in a
// cell lie on top of each other, the one added last on top, as in Qt's
// QGridLayout: the cell is as large as the largest of them needs.
func (c *Widget) gridCells() map[gridCell][]Widgeter {
	cells := make(map[gridCell][]Widgeter, len(c.widgets))
	for _, w := range c.widgets {
		if !w.IsVisible() {
			continue
		}
		cell := gridCell{w.GridX(), w.GridY()}
		cells[cell] = append(cells[cell], w)
	}
	return cells
}

func (c *Widget) getWidgetInGridCell(x, y int) Widgeter {
	for _, w := range c.widgets {
		if w.GridX() == x && w.GridY() == y {
			if w.IsVisible() {
				return w
			}
		}
	}
	return nil
}

func (c *Widget) XExpandable() bool {
	if c.GetPropBool("xexpandable", false) {
		return true
	}

	if len(c.widgets) == 0 {
		return c.GetPropBool("xexpandable", false)
	}

	if c.layoutCacheXExpandableValid {
		return c.layoutCacheXExpandable
	}

	colsInfo, _, _, _ := c.makeColumnsInfo(1000, c.gridCells())
	for _, ci := range colsInfo {
		if ci.expandable {
			c.layoutCacheXExpandableValid = true
			c.layoutCacheXExpandable = true
			return true
		}
	}

	c.layoutCacheXExpandableValid = true
	c.layoutCacheXExpandable = false

	return false
}

func (c *Widget) YExpandable() bool {
	if c.GetPropBool("yexpandable", false) {
		return true
	}

	if len(c.widgets) == 0 {
		return c.GetPropBool("yexpandable", false)
	}

	if c.layoutCacheYExpandableValid {
		return c.layoutCacheYExpandable
	}

	rowsInfo, _, _, _ := c.makeRowsInfo(1000, c.gridCells())
	for _, ri := range rowsInfo {
		if ri.expandable {
			c.layoutCacheYExpandableValid = true
			c.layoutCacheYExpandable = true
			return true
		}
	}

	c.layoutCacheYExpandableValid = true
	c.layoutCacheYExpandable = false

	return false
}

// SetFontFamily sets the font of the widget, e.g. FontFamilyMono, or a font
// of the system by its name, e.g. "Consolas"; it may name a style, e.g.
// "jetbrainsmono:bold" (see FontStyle). An empty family returns the theme
// font.
func (c *Widget) SetFontFamily(family string) {
	c.SetProp("fontfamily", family)
}

// FontFamily returns the font of the widget with its style, e.g.
// "notosans:bold": pass it to MeasureText and Canvas.SetFontFamily as is.
func (c *Widget) FontFamily() string {
	family := ThemeFontFamily()
	if f, ok := c.GetProp("fontfamily").(string); ok && f != "" {
		family = f
	}
	if bold, ok := c.GetProp("fontbold").(bool); ok {
		family = fontWithStyle(family, FontBold, bold)
	}
	if italic, ok := c.GetProp("fontitalic").(bool); ok {
		family = fontWithStyle(family, FontItalic, italic)
	}
	return family
}

// SetFontBold draws the text of the widget in bold, or not
func (c *Widget) SetFontBold(bold bool) {
	c.SetProp("fontbold", bold)
}

func (c *Widget) FontBold() bool {
	_, style := parseFontFamily(c.FontFamily())
	return style&FontBold != 0
}

// SetFontItalic draws the text of the widget in italic, or not
func (c *Widget) SetFontItalic(italic bool) {
	c.SetProp("fontitalic", italic)
}

func (c *Widget) FontItalic() bool {
	_, style := parseFontFamily(c.FontFamily())
	return style&FontItalic != 0
}

func (c *Widget) SetFontSize(fontSize float64) {
	c.SetProp("fontsize", fontSize)
}

func (c *Widget) FontSize() float64 {
	if c.GetProp("fontsize") != nil {
		if fontSize, ok := c.GetProp("fontsize").(float64); ok {
			return fontSize
		}
	}
	return ThemeFontSize()
}

func (c *Widget) ForegroundColor() color.Color {
	if c.foregroundColor != nil {
		return c.foregroundColor
	}
	return ThemeForegroundColor(c.Role())
}

func (c *Widget) ForegroundColorDisabled() color.Color {
	return ThemeForegroundColorDisabled()
}

func (c *Widget) CurrentElevation() int {
	summedElevation := 0
	for _, wId := range c.FullPath() {
		wId := c.form.WidgetById(wId)
		if wId != nil {
			summedElevation += wId.Elevation()
		}
	}
	return summedElevation
}

func (c *Widget) BackgroundColorWithAddElevation(elevation int) color.Color {
	if c.backgroundColor != nil {
		return c.backgroundColor
	}
	summedElevation := elevation
	for _, wId := range c.FullPath() {
		wId := c.form.WidgetById(wId)
		if wId != nil {
			summedElevation += wId.Elevation()
		}
	}
	return ThemeBackgroundColor(summedElevation, c.Role())
}

func (c *Widget) BackgroundColor() color.Color {
	if c.backgroundColor != nil {
		return c.backgroundColor
	}
	summedElevation := 0
	for _, wId := range c.FullPath() {
		wId := c.form.WidgetById(wId)
		if wId != nil {
			summedElevation += wId.Elevation()
		}
	}
	return ThemeBackgroundColor(summedElevation, c.Role())
}

func (c *Widget) BackgroundColorForRole(role string) color.Color {
	return ThemeBackgroundColor(c.CurrentElevation(), role)
}

// SetContextMenu sets the menu a right click on the widget opens; nil
// takes it away. The menu replaced leaves the form (when it is open, at its
// close): one shared by several widgets is attached again when it is shown.
func (c *Widget) SetContextMenu(menu *ContextMenu) {
	old := c.contextMenu
	c.contextMenu = menu
	if old != nil && old != menu && old.form != nil {
		if old.isOpenPopupWidget() {
			old.detachOnPopupClose = true
		} else {
			old.attachToForm(old, nil)
		}
	}
	if menu != nil && c.form != nil {
		menu.attachToForm(menu, c.form)
	}
}

func (c *Widget) ContextMenu() *ContextMenu {
	return c.contextMenu
}

func (c *Widget) ParentWidget() Widgeter {
	parentWidgetId := c.parentWidgetId
	if parentWidgetId == "" {
		return nil
	}
	return c.form.WidgetById(parentWidgetId)
}

func (c *Widget) RectClientAreaOnWindow() (x, y int) {
	x = c.X()
	y = c.Y()
	// A popup widget is positioned in the form's client coordinates, not in
	// those of the form's panel it's registered under (the panel is below
	// the menu bar)
	if c.isOpenPopupWidget() {
		return x, y
	}
	parentWidget := c.ParentWidget()
	if parentWidget != nil {
		xx, yy := parentWidget.RectClientAreaOnWindow()
		x += xx
		y += yy

		x -= parentWidget.ScrollX()
		y -= parentWidget.ScrollY()
	}

	return x, y
}

func (c *Widget) isOpenPopupWidget() bool {
	if c.form == nil || c.form.topWidget == nil {
		return false
	}
	for _, w := range c.form.topWidget.PopupWidgets {
		if w.Id() == c.id {
			return true
		}
	}
	return false
}

func (c *Widget) ClearLayoutCache() {
	c.layoutCacheXExpandableValid = false
	c.layoutCacheYExpandableValid = false
	c.layoutCacheMinWidthValid = false
	c.layoutCacheMinHeightValid = false

	for _, w := range c.Widgets() {
		w.ClearLayoutCache()
	}

	for _, popupWidget := range c.PopupWidgets {
		popupWidget.ClearLayoutCache()
	}
}

func (c *Widget) AllChildren() []Widgeter {
	var all []Widgeter
	for _, w := range c.widgets {
		all = append(all, w)
		if len(w.Widgets()) > 0 {
			all = append(all, w.AllChildren()...)
		}
	}
	return all
}

func (c *Widget) nextFocus(reverse bool) {
	children := c.AllChildren()
	if len(children) == 0 {
		return
	}

	focusedWidgetIndex := -1
	var focusableWidgets []Widgeter
	focused := c.form.FocusedWidget()
	for _, w := range children {
		isFocused := focused != nil && focused.Id() == w.Id()
		// A disabled widget is skipped; the focused one (that may have been
		// disabled since) stays in the list, so Tab goes on from its place
		if w.IsCanBeFocused() && w.IsVisible() && (w.Enabled() || isFocused) {
			focusableWidgets = append(focusableWidgets, w)
			if isFocused {
				focusedWidgetIndex = len(focusableWidgets) - 1
			}
		}
	}

	if len(focusableWidgets) == 0 {
		return
	}

	nextIndexToFocus := focusedWidgetIndex
	for {
		if reverse {
			nextIndexToFocus--
			if nextIndexToFocus < 0 {
				nextIndexToFocus = len(focusableWidgets) - 1
			}
		} else {
			nextIndexToFocus++
			if nextIndexToFocus >= len(focusableWidgets) {
				nextIndexToFocus = 0
			}
		}
		if nextIndexToFocus == focusedWidgetIndex {
			return
		}
		if focusableWidgets[nextIndexToFocus].IsVisible() {
			focusableWidgets[nextIndexToFocus].Focus()
			return
		}
	}

}

// left, right, up, down focus navigation
func (c *Widget) nextFocusByDirection(dir string) {
	children := c.AllChildren()
	if len(children) == 0 {
		return
	}

	focusWidget := c.form.FocusedWidget()

	var focusableWidgets []Widgeter
	for _, w := range children {
		if w.IsCanBeFocused() && w.IsVisible() && w.Enabled() {
			focusableWidgets = append(focusableWidgets, w)
		}
	}

	if focusWidget == nil || len(focusableWidgets) == 0 {
		return
	}

	focusedWidgetClientX, focusedWidgetClientY := focusWidget.RectClientAreaOnWindow()
	focusXAvg := focusedWidgetClientX + focusWidget.Width()/2
	focusYAvg := focusedWidgetClientY + focusWidget.Height()/2

	// find nearest focusable widget above the currently focused widget
	var nearestWidget Widgeter
	minDistance := 1000000000.0
	for _, w := range focusableWidgets {
		if w.Id() == focusWidget.Id() {
			continue
		}
		wClientX, wClientY := w.RectClientAreaOnWindow()
		wXAvg := wClientX + w.Width()/2
		wYAvg := wClientY + w.Height()/2

		distance := math.Sqrt(math.Pow(float64(wXAvg-focusXAvg), 2) + math.Pow(float64(wYAvg-focusYAvg), 2))
		if dir == "up" && wYAvg < focusYAvg && distance < minDistance {
			if wXAvg > focusedWidgetClientX && wXAvg < focusedWidgetClientX+focusWidget.Width() {
				minDistance = distance
				nearestWidget = w
			}
		}
		if dir == "down" && wYAvg > focusYAvg && distance < minDistance {
			if wXAvg > focusedWidgetClientX && wXAvg < focusedWidgetClientX+focusWidget.Width() {
				minDistance = distance
				nearestWidget = w
			}
		}
		if dir == "left" && wXAvg < focusXAvg && distance < minDistance {
			if wYAvg > focusedWidgetClientY && wYAvg < focusedWidgetClientY+focusWidget.Height() {
				minDistance = distance
				nearestWidget = w
			}
		}
		if dir == "right" && wXAvg > focusXAvg && distance < minDistance {
			if wYAvg > focusedWidgetClientY && wYAvg < focusedWidgetClientY+focusWidget.Height() {
				minDistance = distance
				nearestWidget = w
			}
		}
	}

	if nearestWidget != nil {
		nearestWidget.Focus()
	}
}

func (c *Widget) setPreviousFocusedWidget(w Widgeter) {
	c.previousFocusedWidget = w
}

func (c *Widget) getPreviousFocusedWidget() Widgeter {
	return c.previousFocusedWidget
}

// anchored returns the place and the size of a child along one axis after
// the parent grew by delta, with its anchors to the near and the far edge
func anchored(pos, size, delta int, near, far bool) (int, int) {
	switch {
	case near && far:
		return pos, max(0, size+delta)
	case far:
		return pos + delta, size
	case !near:
		return pos + delta/2, size
	}
	return pos, size
}

func (c *Widget) gridColSpanOrOne() int { return max(1, c.gridColSpan) }
func (c *Widget) gridRowSpanOrOne() int { return max(1, c.gridRowSpan) }

// SetGridSpan makes the widget take rowSpan rows and colSpan columns of its
// parent's grid, from its own cell to the right and down (QGridLayout's
// spans). The columns it spans get the width it needs.
func (c *Widget) SetGridSpan(rowSpan, colSpan int) {
	c.gridRowSpan, c.gridColSpan = max(1, rowSpan), max(1, colSpan)
	c.form.UpdateLayout()
}

// GridSpan returns the rows and the columns the widget takes in the grid
func (c *Widget) GridSpan() (rowSpan, colSpan int) {
	return c.gridRowSpanOrOne(), c.gridColSpanOrOne()
}

// AddWidgetSpan adds the widget to the grid at row, col, taking rowSpan
// rows and colSpan columns
func (c *Widget) AddWidgetSpan(row, col, rowSpan, colSpan int, w Widgeter) {
	w.widgetBase().gridRowSpan, w.widgetBase().gridColSpan = max(1, rowSpan), max(1, colSpan)
	c.AddWidget(row, col, w)
}

// SetColumnStretch sets the share of the free width the column gets (or
// gives up) against the other columns: 2 grows twice as fast as 1. A
// weight makes the column expandable; 0 returns it to its widgets. Weights
// above maxStretch are taken as maxStretch.
func (c *Widget) SetColumnStretch(col, weight int) {
	if c.columnStretch == nil {
		c.columnStretch = map[int]int{}
	}
	c.columnStretch[col] = clampStretch(weight)
	c.form.UpdateLayout()
}

// SetRowStretch is SetColumnStretch for a row
func (c *Widget) SetRowStretch(row, weight int) {
	if c.rowStretch == nil {
		c.rowStretch = map[int]int{}
	}
	c.rowStretch[row] = clampStretch(weight)
	c.form.UpdateLayout()
}

// maxStretch is the largest stretch weight: the layout adds the weights
// and multiplies the free room by them, so huge weights overflowed int (a
// sum of 0 divided by zero)
const maxStretch = 1 << 16

func clampStretch(weight int) int {
	return min(max(0, weight), maxStretch)
}

// gridLines are the occupied columns and rows of a grid, sorted: the layout
// goes over these only, not over all the numbers between the first and the
// last (a widget in column 1 000 000 used to cost a million empty columns)
type gridLines struct {
	cols, rows       []int
	colRows, rowCols map[int][]int // the rows of a column, the columns of a row
}

func occupiedLines(cells map[gridCell][]Widgeter) gridLines {
	l := gridLines{colRows: map[int][]int{}, rowCols: map[int][]int{}}
	for cell := range cells {
		l.colRows[cell.x] = append(l.colRows[cell.x], cell.y)
		l.rowCols[cell.y] = append(l.rowCols[cell.y], cell.x)
	}
	for x, rows := range l.colRows {
		slices.Sort(rows)
		l.cols = append(l.cols, x)
	}
	for y, cols := range l.rowCols {
		slices.Sort(cols)
		l.rows = append(l.rows, y)
	}
	slices.Sort(l.cols)
	slices.Sort(l.rows)
	return l
}

// spannedLines returns the lines of keys (sorted) within [first, first+span):
// it goes over the lines that exist, not over the numbers of the span, which
// may be huge (a span from a layout file), and first+span does not overflow
func spannedLines(keys []int, first, span int) []int {
	end := math.MaxInt
	if first < 0 || span < math.MaxInt-first {
		end = first + span
	}
	lo, _ := slices.BinarySearch(keys, first)
	hi, _ := slices.BinarySearch(keys, end)
	if hi < lo {
		return nil
	}
	return keys[lo:hi]
}

// sortedKeys returns the keys of the map, sorted
func sortedKeys[V any](m map[int]V) []int {
	keys := make([]int, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
