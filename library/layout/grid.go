package layout


type GridElem struct {
	Columns Settable
	Rows Settable
	ColumnGutter Settable
	RowGutter Settable
	Inset Settable
	Align Settable
	Fill Settable
	Stroke Settable
	Children []GridChild
	Grid *CellGrid
}

type TrackSizings struct {
	Field0 []Sizing
}

type GridChild interface { isGridChild() }

type GridChildHeader struct { V Packed }
type GridChildFooter struct { V Packed }
type GridChildItem struct { V GridItem }

func (GridChildHeader) isGridChild() {}
func (GridChildFooter) isGridChild() {}
func (GridChildItem) isGridChild() {}

type GridItem interface { isGridItem() }

type GridItemHLine struct { V Packed }
type GridItemVLine struct { V Packed }
type GridItemCell struct { V Packed }

func (GridItemHLine) isGridItem() {}
func (GridItemVLine) isGridItem() {}
func (GridItemCell) isGridItem() {}

type GridHeader struct {
	Repeat Settable
	Level Settable
	Children []GridItem
}

type GridFooter struct {
	Repeat Settable
	Children []GridItem
}

type GridHLine struct {
	Y Settable
	Start Settable
	End Settable
	Stroke Settable
	Position Settable
}

type GridVLine struct {
	X Settable
	Start Settable
	End Settable
	Stroke Settable
	Position Settable
}

type GridCell struct {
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
	IsRepeated Settable
}

type Celled int

type ResolvedCelled struct {
	Field0 Celled
}

type PackedGrid struct{}

func (r GridCell) New(body Content) GridCell { panic("unimplemented") }

func (r *GridCell) WithX(x Smart) GridCell { panic("unimplemented") }

func (r *GridCell) WithY(y Smart) GridCell { panic("unimplemented") }

func (r *GridCell) WithColspan(colspan NonZeroUsize) GridCell { panic("unimplemented") }

func (r *GridCell) WithRowspan(rowspan NonZeroUsize) GridCell { panic("unimplemented") }

func (r *GridCell) WithInset(inset Smart) GridCell { panic("unimplemented") }

func (r *GridCell) WithAlign(align Smart) GridCell { panic("unimplemented") }

func (r *GridCell) WithFill(fill Smart) GridCell { panic("unimplemented") }

func (r *GridCell) WithStroke(stroke Sides) GridCell { panic("unimplemented") }

func (r *GridCell) WithBreakable(breakable Smart) GridCell { panic("unimplemented") }

func (r *GridCell) WithIsRepeated(isRepeated bool) GridCell { panic("unimplemented") }

func (r GridElem) New(children []GridChild) GridElem { panic("unimplemented") }

func (r *GridElem) WithColumns(columns TrackSizings) GridElem { panic("unimplemented") }

func (r *GridElem) WithRows(rows TrackSizings) GridElem { panic("unimplemented") }

func (r *GridElem) WithColumnGutter(columnGutter TrackSizings) GridElem { panic("unimplemented") }

func (r *GridElem) WithRowGutter(rowGutter TrackSizings) GridElem { panic("unimplemented") }

func (r *GridElem) WithInset(inset Celled) GridElem { panic("unimplemented") }

func (r *GridElem) WithAlign(align Celled) GridElem { panic("unimplemented") }

func (r *GridElem) WithFill(fill Celled) GridElem { panic("unimplemented") }

func (r *GridElem) WithStroke(stroke Celled) GridElem { panic("unimplemented") }

func (r *GridElem) WithGrid(grid CellGrid) GridElem { panic("unimplemented") }

func (r GridElem) Constructor() *NativeFuncData { panic("unimplemented") }

func (r GridElem) Scope() Scope { panic("unimplemented") }

func (r GridFooter) New(children []GridItem) GridFooter { panic("unimplemented") }

func (r *GridFooter) WithRepeat(repeat bool) GridFooter { panic("unimplemented") }

func (r GridHLine) New() GridHLine { panic("unimplemented") }

func (r *GridHLine) WithY(y Smart) GridHLine { panic("unimplemented") }

func (r *GridHLine) WithStart(start uint) GridHLine { panic("unimplemented") }

func (r *GridHLine) WithEnd(end *NonZeroUsize) GridHLine { panic("unimplemented") }

func (r *GridHLine) WithStroke(stroke *Stroke) GridHLine { panic("unimplemented") }

func (r *GridHLine) WithPosition(position OuterVAlignment) GridHLine { panic("unimplemented") }

func (r GridHeader) New(children []GridItem) GridHeader { panic("unimplemented") }

func (r *GridHeader) WithRepeat(repeat bool) GridHeader { panic("unimplemented") }

func (r *GridHeader) WithLevel(level NonZeroU32) GridHeader { panic("unimplemented") }

func (r GridVLine) New() GridVLine { panic("unimplemented") }

func (r *GridVLine) WithX(x Smart) GridVLine { panic("unimplemented") }

func (r *GridVLine) WithStart(start uint) GridVLine { panic("unimplemented") }

func (r *GridVLine) WithEnd(end *NonZeroUsize) GridVLine { panic("unimplemented") }

func (r *GridVLine) WithStroke(stroke *Stroke) GridVLine { panic("unimplemented") }

func (r *GridVLine) WithPosition(position OuterHAlignment) GridVLine { panic("unimplemented") }

func (r *PackedGrid) Synthesize(engine Engine, styles StyleChain) error { panic("unimplemented") }

func (r ResolvedCelled) Resolve(engine Engine, styles StyleChain, x uint, y uint) (Output, error) { panic("unimplemented") }
