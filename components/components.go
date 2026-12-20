// Package components moved into liveview as its ui package,
// github.com/liveforge/laravel-go-liveview/ui, released with the engine
// at one version. Each name here is an alias of ui's, so an app that
// hasn't moved yet still builds.
//
// Deprecated: import github.com/liveforge/laravel-go-liveview/ui in Go
// and "live/ui" in templates; laravel live:upgrade rewrites an app's
// imports. livelaravel brings the kit, so a blank import of this package
// can simply go.
package components

import "github.com/liveforge/laravel-go-liveview/ui"

type (
	AlertDialog   = ui.AlertDialog
	AlertTone     = ui.AlertTone
	Backdrop      = ui.Backdrop
	Badge         = ui.Badge
	BadgeVariant  = ui.BadgeVariant
	Button        = ui.Button
	ButtonGroup   = ui.ButtonGroup
	ButtonSize    = ui.ButtonSize
	ButtonType    = ui.ButtonType
	ButtonVariant = ui.ButtonVariant
	Card          = ui.Card
	Cell          = ui.Cell
	Checkbox      = ui.Checkbox
	Col           = ui.Col
	Collapsible   = ui.Collapsible
	Column        = ui.Column
	Combobox      = ui.Combobox
	ComboboxFetch = ui.ComboboxFetch
	DataTable     = ui.DataTable
	DatePicker    = ui.DatePicker
	Dialog        = ui.Dialog
	DialogSize    = ui.DialogSize
	DropdownMenu  = ui.DropdownMenu
	Empty         = ui.Empty
	Gap           = ui.Gap
	Heading       = ui.Heading
	HeadingLevel  = ui.HeadingLevel
	Input         = ui.Input
	InputType     = ui.InputType
	MenuAlign     = ui.MenuAlign
	MenuItem      = ui.MenuItem
	MenuLabel     = ui.MenuLabel
	MenuLink      = ui.MenuLink
	MenuSeparator = ui.MenuSeparator
	MenuTone      = ui.MenuTone
	Option        = ui.Option
	Orientation   = ui.Orientation
	PickerMode    = ui.PickerMode
	Row           = ui.Row
	RowAlign      = ui.RowAlign
	RowSpan       = ui.RowSpan
	Separator     = ui.Separator
	Side          = ui.Side
	Skeleton      = ui.Skeleton
	SkeletonShape = ui.SkeletonShape
	Span          = ui.Span
	Switch        = ui.Switch
	TabPanel      = ui.TabPanel
	Table         = ui.Table
	TableQuery    = ui.TableQuery
	Tabs          = ui.Tabs
	TabsVariant   = ui.TabsVariant
	TextVariant   = ui.TextVariant
	Textarea      = ui.Textarea
	Toast         = ui.Toast
	ToastPosition = ui.ToastPosition
	Toaster       = ui.Toaster
	Toggle        = ui.Toggle
	Tone          = ui.Tone
	Tooltip       = ui.Tooltip
	Typography    = ui.Typography
)

const (
	AlignBottom    = ui.AlignBottom
	AlignCenter    = ui.AlignCenter
	AlignEnd       = ui.AlignEnd
	AlignStart     = ui.AlignStart
	AlignStretch   = ui.AlignStretch
	AlignTop       = ui.AlignTop
	BlockShape     = ui.BlockShape
	BodyText       = ui.BodyText
	Bottom         = ui.Bottom
	BottomCenter   = ui.BottomCenter
	BottomRight    = ui.BottomRight
	CircleShape    = ui.CircleShape
	CloseBackdrop  = ui.CloseBackdrop
	CodeText       = ui.CodeText
	Danger         = ui.Danger
	DangerAlert    = ui.DangerAlert
	DangerItem     = ui.DangerItem
	Date           = ui.Date
	DateMode       = ui.DateMode
	DateTime       = ui.DateTime
	DateTimeMode   = ui.DateTimeMode
	Destructive    = ui.Destructive
	Email          = ui.Email
	FetchOnce      = ui.FetchOnce
	FetchSearch    = ui.FetchSearch
	FullDialog     = ui.FullDialog
	Ghost          = ui.Ghost
	Horizontal     = ui.Horizontal
	IconOnly       = ui.IconOnly
	Info           = ui.Info
	Large          = ui.Large
	LargeDialog    = ui.LargeDialog
	LargeGap       = ui.LargeGap
	LargeText      = ui.LargeText
	LeadText       = ui.LeadText
	Left           = ui.Left
	LineShape      = ui.LineShape
	LineTabs       = ui.LineTabs
	Link           = ui.Link
	Medium         = ui.Medium
	MediumDialog   = ui.MediumDialog
	MediumGap      = ui.MediumGap
	Month          = ui.Month
	MonthMode      = ui.MonthMode
	MutedText      = ui.MutedText
	Neutral        = ui.Neutral
	NeutralAlert   = ui.NeutralAlert
	NeutralItem    = ui.NeutralItem
	NoGap          = ui.NoGap
	Number         = ui.Number
	Off            = ui.Off
	On             = ui.On
	Outline        = ui.Outline
	OutlineBadge   = ui.OutlineBadge
	Password       = ui.Password
	Plain          = ui.Plain
	Primary        = ui.Primary
	QuoteText      = ui.QuoteText
	Reset          = ui.Reset
	Right          = ui.Right
	Search         = ui.Search
	Secondary      = ui.Secondary
	SegmentTabs    = ui.SegmentTabs
	Small          = ui.Small
	SmallDialog    = ui.SmallDialog
	SmallGap       = ui.SmallGap
	SmallText      = ui.SmallText
	SoftBadge      = ui.SoftBadge
	SolidBadge     = ui.SolidBadge
	StaticBackdrop = ui.StaticBackdrop
	Submit         = ui.Submit
	Success        = ui.Success
	Tel            = ui.Tel
	Text           = ui.Text
	Time           = ui.Time
	TimeMode       = ui.TimeMode
	Top            = ui.Top
	TopCenter      = ui.TopCenter
	TopRight       = ui.TopRight
	URL            = ui.URL
	Vertical       = ui.Vertical
	Warning        = ui.Warning
	XLDialog       = ui.XLDialog
	Year           = ui.Year
	YearMode       = ui.YearMode
)

var (
	FirstQuery = ui.FirstQuery
	QueryOf    = ui.QueryOf
)
