package model


type TableElem struct {
	Columns Settable
	Rows Settable
	ColumnGutter Settable
	RowGutter Settable
	Inset Settable
	Align Settable
	Fill Settable
	Stroke Settable
	Children []TableChild
	Summary Settable
	Grid *CellGrid
}

type TableChild interface { isTableChild() }

type TableChildHeader struct { V Packed }
type TableChildFooter struct { V Packed }
type TableChildItem struct { V TableItem }

func (TableChildHeader) isTableChild() {}
func (TableChildFooter) isTableChild() {}
func (TableChildItem) isTableChild() {}

type TableItem interface { isTableItem() }

type TableItemHLine struct { V Packed }
type TableItemVLine struct { V Packed }
type TableItemCell struct { V Packed }

func (TableItemHLine) isTableItem() {}
func (TableItemVLine) isTableItem() {}
func (TableItemCell) isTableItem() {}

type TableHeader struct {
	Repeat Settable
	Level Settable
	Children []TableItem
}

type TableFooter struct {
	Repeat Settable
	Children []TableItem
}

type TableHLine struct {
	Y Settable
	Start Settable
	End Settable
	Stroke Settable
	Position Settable
}

type TableVLine struct {
	X Settable
	Start Settable
	End Settable
	Stroke Settable
	Position Settable
}

type TableCell struct {
	Body Content
	X Settable
	Y Settable
	Colspan Settable
	Rowspan Settable
	Inset Settable
	Align Settable
	Fill Settable
	Stroke Settable
	Breakable Settable
	Kind Settable
	IsRepeated Settable
}

type PackedTable struct{}

func (r *PackedTable) Synthesize(engine Engine, styles StyleChain) error { panic("unimplemented") }

func (r TableCell) New(body Content) TableCell { panic("unimplemented") }

func (r *TableCell) WithX(x Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithY(y Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithColspan(colspan NonZeroUsize) TableCell { panic("unimplemented") }

func (r *TableCell) WithRowspan(rowspan NonZeroUsize) TableCell { panic("unimplemented") }

func (r *TableCell) WithInset(inset Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithAlign(align Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithFill(fill Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithStroke(stroke Sides) TableCell { panic("unimplemented") }

func (r *TableCell) WithBreakable(breakable Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithKind(kind Smart) TableCell { panic("unimplemented") }

func (r *TableCell) WithIsRepeated(isRepeated bool) TableCell { panic("unimplemented") }

func (r TableElem) New(children []TableChild) TableElem { panic("unimplemented") }

func (r *TableElem) WithColumns(columns TrackSizings) TableElem { panic("unimplemented") }

func (r *TableElem) WithRows(rows TrackSizings) TableElem { panic("unimplemented") }

func (r *TableElem) WithColumnGutter(columnGutter TrackSizings) TableElem { panic("unimplemented") }

func (r *TableElem) WithRowGutter(rowGutter TrackSizings) TableElem { panic("unimplemented") }

func (r *TableElem) WithInset(inset Celled) TableElem { panic("unimplemented") }

func (r *TableElem) WithAlign(align Celled) TableElem { panic("unimplemented") }

func (r *TableElem) WithFill(fill Celled) TableElem { panic("unimplemented") }

func (r *TableElem) WithStroke(stroke Celled) TableElem { panic("unimplemented") }

func (r *TableElem) WithSummary(summary *string) TableElem { panic("unimplemented") }

func (r *TableElem) WithGrid(grid CellGrid) TableElem { panic("unimplemented") }

func (r TableElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r TableElem) Scope() Scope { panic("unimplemented") }

func (r TableFooter) New(children []TableItem) TableFooter { panic("unimplemented") }

func (r *TableFooter) WithRepeat(repeat bool) TableFooter { panic("unimplemented") }

func (r TableHLine) New() TableHLine { panic("unimplemented") }

func (r *TableHLine) WithY(y Smart) TableHLine { panic("unimplemented") }

func (r *TableHLine) WithStart(start uint) TableHLine { panic("unimplemented") }

func (r *TableHLine) WithEnd(end *NonZeroUsize) TableHLine { panic("unimplemented") }

func (r *TableHLine) WithStroke(stroke *Stroke) TableHLine { panic("unimplemented") }

func (r *TableHLine) WithPosition(position OuterVAlignment) TableHLine { panic("unimplemented") }

func (r TableHeader) New(children []TableItem) TableHeader { panic("unimplemented") }

func (r *TableHeader) WithRepeat(repeat bool) TableHeader { panic("unimplemented") }

func (r *TableHeader) WithLevel(level NonZeroU32) TableHeader { panic("unimplemented") }

func (r TableVLine) New() TableVLine { panic("unimplemented") }

func (r *TableVLine) WithX(x Smart) TableVLine { panic("unimplemented") }

func (r *TableVLine) WithStart(start uint) TableVLine { panic("unimplemented") }

func (r *TableVLine) WithEnd(end *NonZeroUsize) TableVLine { panic("unimplemented") }

func (r *TableVLine) WithStroke(stroke *Stroke) TableVLine { panic("unimplemented") }

func (r *TableVLine) WithPosition(position OuterHAlignment) TableVLine { panic("unimplemented") }
