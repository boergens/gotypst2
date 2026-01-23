package grid


type Line struct {
	Index uint
	Start uint
	End *NonZeroUsize
	Stroke *Stroke
	Position LinePosition
}

type Header struct {
	Range Range
	Level NonZeroU32
	ShortLived bool
}

type Footer struct {
	Start uint
	End uint
	Level uint32
}

type Repeatable struct {
	Inner interface{}
	Repeated bool
}

type ResolvableCell interface {
	ResolveCell(x uint, y uint, fill *Paint, align Smart, inset Sides, stroke Sides, breakable bool, styles StyleChain, kind Smart) Cell
	X(styles StyleChain) Smart
	Y(styles StyleChain) Smart
	Colspan(styles StyleChain) NonZeroUsize
	Rowspan(styles StyleChain) NonZeroUsize
	Span() Span
}

type ResolvableGridItem int

type Cell struct {
	Body Content
	Fill *Paint
	Colspan NonZeroUsize
	Rowspan NonZeroUsize
	Stroke Sides
	StrokeOverridden Sides
	Breakable bool
}

type LinePosition int

const (
	LinePositionBefore LinePosition = iota
	LinePositionAfter
)

type Entry interface { isEntry() }

type EntryCell struct { V Cell }
type EntryMerged struct {
	Parent uint
}

func (EntryCell) isEntry() {}
func (EntryMerged) isEntry() {}

type ResolvableGridChild int

type CellGrid struct {
	Entries []Entry
	Cols []Sizing
	Rows []Sizing
	Vlines [][]Line
	Hlines [][]Line
	Headers []Repeatable
	Footer *Repeatable
	HasGutter bool
}

type PackedGridCell struct{}

type PackedTableCell struct{}

func GridToCellgrid(elem Packed, engine Engine, styles StyleChain) (CellGrid, error) { panic("unimplemented") }

func TableToCellgrid(elem Packed, engine Engine, styles StyleChain) (CellGrid, error) { panic("unimplemented") }

func ResolveCellgrid(tracks Axes, gutter Axes, children interface{}, fill interface{}, align interface{}, inset interface{}, stroke interface{}, engine interface{}, styles StyleChain, span Span) (CellGrid, error) { panic("unimplemented") }

func (r Cell) New(body Content) Cell { panic("unimplemented") }

func (r CellGrid) New(tracks Axes, gutter Axes, cells ImplIntoIterator) CellGrid { panic("unimplemented") }

func (r CellGrid) NewInternal(tracks Axes, gutter Axes, vlines [][]Line, hlines [][]Line, headers []Repeatable, footer *Repeatable, entries []Entry) CellGrid { panic("unimplemented") }

func (r CellGrid) Entry(x uint, y uint) *Entry { panic("unimplemented") }

func (r CellGrid) Cell(x uint, y uint) *Cell { panic("unimplemented") }

func (r CellGrid) ParentCellPosition(x uint, y uint) *Axes { panic("unimplemented") }

func (r CellGrid) EffectiveParentCellPosition(x uint, y uint) *Axes { panic("unimplemented") }

func (r CellGrid) IsGutterTrack(index uint) bool { panic("unimplemented") }

func (r CellGrid) EffectiveColspanOfCell(cell Cell) uint { panic("unimplemented") }

func (r CellGrid) EffectiveRowspanOfCell(cell Cell) uint { panic("unimplemented") }

func (r CellGrid) NonGutterColumnCount() uint { panic("unimplemented") }

func (r CellGrid) NonGutterRowCount() uint { panic("unimplemented") }

func (r CellGrid) HasRepeatedHeaders() bool { panic("unimplemented") }

func (r Footer) Range() Range { panic("unimplemented") }

func (r *PackedGridCell) ResolveCell(x uint, y uint, fill *Paint, align Smart, inset Sides, stroke Sides, breakable bool, styles StyleChain, p8 Smart) Cell { panic("unimplemented") }

func (r PackedGridCell) X(styles StyleChain) Smart { panic("unimplemented") }

func (r PackedGridCell) Y(styles StyleChain) Smart { panic("unimplemented") }

func (r PackedGridCell) Colspan(styles StyleChain) NonZeroUsize { panic("unimplemented") }

func (r PackedGridCell) Rowspan(styles StyleChain) NonZeroUsize { panic("unimplemented") }

func (r PackedGridCell) Span() Span { panic("unimplemented") }

func (r *PackedTableCell) ResolveCell(x uint, y uint, fill *Paint, align Smart, inset Sides, stroke Sides, breakable bool, styles StyleChain, kind Smart) Cell { panic("unimplemented") }

func (r PackedTableCell) X(styles StyleChain) Smart { panic("unimplemented") }

func (r PackedTableCell) Y(styles StyleChain) Smart { panic("unimplemented") }

func (r PackedTableCell) Colspan(styles StyleChain) NonZeroUsize { panic("unimplemented") }

func (r PackedTableCell) Rowspan(styles StyleChain) NonZeroUsize { panic("unimplemented") }

func (r PackedTableCell) Span() Span { panic("unimplemented") }

func (r Repeatable) AsRepeated() interface{} { panic("unimplemented") }
