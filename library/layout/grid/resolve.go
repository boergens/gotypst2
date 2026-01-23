package grid

type Line struct {
	Index    uint
	Start    uint
	End      *NonZeroUsize
	Stroke   *Stroke
	Position LinePosition
}

type Header struct {
	Range     Range
	Level     NonZeroU32
	ShortLived bool
}

type Footer struct {
	Start uint
	End   uint
	Level uint32
}

type Repeatable struct {
	Inner    interface{}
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
	Body             Content
	Fill             *Paint
	Colspan          NonZeroUsize
	Rowspan          NonZeroUsize
	Stroke           Sides
	StrokeOverridden Sides
	Breakable        bool
}

type LinePosition int

const (
	LinePositionBefore LinePosition = iota
	LinePositionAfter
)

type Entry interface{ isEntry() }

type EntryCell struct{ V Cell }
type EntryMerged struct {
	Parent uint
}

func (EntryCell) isEntry()   {}
func (EntryMerged) isEntry() {}

type ResolvableGridChild int

type CellGrid struct {
	Entries   []Entry
	Cols      []Sizing
	Rows      []Sizing
	Vlines    [][]Line
	Hlines    [][]Line
	Headers   []Repeatable
	Footer    *Repeatable
	HasGutter bool
}

type PackedGridCell struct{}

type PackedTableCell struct{}

type rowGroupKind int

const (
	rowGroupKindHeader rowGroupKind = iota
	rowGroupKindFooter
)

func GridToCellgrid(elem Packed, engine Engine, styles StyleChain) (CellGrid, error) {
	tracks := Axes{}
	gutter := Axes{}
	return ResolveCellgrid(tracks, gutter, nil, nil, nil, nil, nil, engine, styles, Span{})
}

func TableToCellgrid(elem Packed, engine Engine, styles StyleChain) (CellGrid, error) {
	tracks := Axes{}
	gutter := Axes{}
	return ResolveCellgrid(tracks, gutter, nil, nil, nil, nil, nil, engine, styles, Span{})
}

func ResolveCellgrid(tracks Axes, gutter Axes, children interface{}, fill interface{}, align interface{}, inset interface{}, stroke interface{}, engine interface{}, styles StyleChain, span Span) (CellGrid, error) {
	resolver := cellGridResolver{
		tracks:  tracks,
		gutter:  gutter,
		fill:    fill,
		align:   align,
		inset:   inset,
		stroke:  stroke,
		engine:  engine,
		styles:  styles,
		span:    span,
	}
	return resolver.resolve(children)
}

type cellGridResolver struct {
	tracks Axes
	gutter Axes
	fill   interface{}
	align  interface{}
	inset  interface{}
	stroke interface{}
	engine interface{}
	styles StyleChain
	span   Span
}

type rowGroupData struct {
	rangeVal        *Range
	span            Span
	kind            rowGroupKind
	repeat          bool
	repeatableLevel NonZeroU32
	topHlinesStart  uint
	topHlinesEnd    *uint
}

func (r *cellGridResolver) resolve(children interface{}) (CellGrid, error) {
	columns := uint(1)
	if tracksX, ok := r.tracks.X.([]Sizing); ok && uint(len(tracksX)) > 1 {
		columns = uint(len(tracksX))
	}

	var pendingHlines []pendingHline
	var pendingVlines []pendingVline

	hasGutter := false
	if gutterX, ok := r.gutter.X.([]Sizing); ok && len(gutterX) > 0 {
		hasGutter = true
	}
	if !hasGutter {
		if gutterY, ok := r.gutter.Y.([]Sizing); ok && len(gutterY) > 0 {
			hasGutter = true
		}
	}

	var headers []Repeatable
	var footer *footerData
	var repeatFooter bool
	var autoIndex uint
	var resolvedCells [](*Entry)

	if items, ok := children.([]interface{}); ok {
		for _, item := range items {
			_ = item
			autoIndex++
		}
	}

	entries := r.fixupCells(resolvedCells, columns)

	rowAmount := uint(0)
	if columns > 0 {
		rowAmount = uint(len(entries)) / columns
		if uint(len(entries))%columns != 0 {
			rowAmount++
		}
	}

	hlines, vlines := r.collectLines(pendingHlines, pendingVlines, hasGutter, columns, rowAmount)

	finalFooter := r.finalizeFooter(hasGutter, &headers, footer, repeatFooter, rowAmount)

	return CellGrid{}.NewInternal(r.tracks, r.gutter, vlines, hlines, headers, finalFooter, entries), nil
}

type pendingHline struct {
	span    Span
	line    Line
	autoY   bool
}

type pendingVline struct {
	span Span
	line Line
}

type footerData struct {
	end    uint
	span   Span
	footer Footer
}

func (r *cellGridResolver) fixupCells(resolvedCells [](*Entry), columns uint) []Entry {
	var entries []Entry
	for i, cell := range resolvedCells {
		if cell != nil {
			entries = append(entries, *cell)
		} else {
			x := uint(i) % columns
			y := uint(i) / columns
			_ = x
			_ = y
			entries = append(entries, EntryCell{V: Cell{}.New(Content{})})
		}
	}
	return entries
}

func (r *cellGridResolver) collectLines(pendingHlines []pendingHline, pendingVlines []pendingVline, hasGutter bool, columns uint, rowAmount uint) ([][]Line, [][]Line) {
	var hlines [][]Line
	var vlines [][]Line

	for _, ph := range pendingHlines {
		line := ph.line
		y := line.Index
		if y > rowAmount {
			continue
		}
		if line.Position == LinePositionAfter && (!hasGutter || y+1 == rowAmount) {
			line = Line{
				Index:    y + 1,
				Start:    line.Start,
				End:      line.End,
				Stroke:   line.Stroke,
				Position: LinePositionBefore,
			}
		}
		y = line.Index
		for uint(len(hlines)) <= y {
			hlines = append(hlines, nil)
		}
		hlines[y] = append(hlines[y], line)
	}

	for _, pv := range pendingVlines {
		line := pv.line
		x := line.Index
		if x > columns {
			continue
		}
		if line.Position == LinePositionAfter && (!hasGutter || x+1 == columns) {
			line = Line{
				Index:    x + 1,
				Start:    line.Start,
				End:      line.End,
				Stroke:   line.Stroke,
				Position: LinePositionBefore,
			}
		}
		x = line.Index
		for uint(len(vlines)) <= x {
			vlines = append(vlines, nil)
		}
		vlines[x] = append(vlines[x], line)
	}

	return hlines, vlines
}

func (r *cellGridResolver) finalizeFooter(hasGutter bool, headers *[]Repeatable, footer *footerData, repeatFooter bool, rowAmount uint) *Repeatable {
	if footer == nil {
		return nil
	}
	rep := &Repeatable{
		Inner:    footer.footer,
		Repeated: repeatFooter,
	}
	return rep
}

func (r Cell) New(body Content) Cell {
	return Cell{
		Body:             body,
		Fill:             nil,
		Colspan:          NonZeroUsize(1),
		Rowspan:          NonZeroUsize(1),
		Stroke:           Sides{},
		StrokeOverridden: Sides{},
		Breakable:        true,
	}
}

func (r CellGrid) New(tracks Axes, gutter Axes, cells ImplIntoIterator) CellGrid {
	var entries []Entry
	if items, ok := cells.([]Cell); ok {
		for _, cell := range items {
			entries = append(entries, EntryCell{V: cell})
		}
	}
	return CellGrid{}.NewInternal(tracks, gutter, nil, nil, nil, nil, entries)
}

func (r CellGrid) NewInternal(tracks Axes, gutter Axes, vlines [][]Line, hlines [][]Line, headers []Repeatable, footer *Repeatable, entries []Entry) CellGrid {
	var cols []Sizing
	var rows []Sizing

	var tracksX []Sizing
	if tx, ok := tracks.X.([]Sizing); ok {
		tracksX = tx
	}
	var tracksY []Sizing
	if ty, ok := tracks.Y.([]Sizing); ok {
		tracksY = ty
	}
	var gutterX []Sizing
	if gx, ok := gutter.X.([]Sizing); ok {
		gutterX = gx
	}
	var gutterY []Sizing
	if gy, ok := gutter.Y.([]Sizing); ok {
		gutterY = gy
	}

	numCols := len(tracksX)
	if numCols < 1 {
		numCols = 1
	}

	numRows := len(tracksY)
	if len(entries) > 0 {
		needed := len(entries) / numCols
		if len(entries)%numCols != 0 {
			needed++
		}
		if needed > numRows {
			numRows = needed
		}
	}

	hasGutter := len(gutterX) > 0 || len(gutterY) > 0

	for x := 0; x < numCols; x++ {
		cols = append(cols, getOrSizing(tracksX, x, Sizing{}))
		if hasGutter {
			cols = append(cols, getOrSizing(gutterX, x, Sizing{}))
		}
	}

	for y := 0; y < numRows; y++ {
		rows = append(rows, getOrSizing(tracksY, y, Sizing{}))
		if hasGutter {
			rows = append(rows, getOrSizing(gutterY, y, Sizing{}))
		}
	}

	if hasGutter {
		if len(cols) > 0 {
			cols = cols[:len(cols)-1]
		}
		if len(rows) > 0 {
			rows = rows[:len(rows)-1]
		}
	}

	return CellGrid{
		Entries:   entries,
		Cols:      cols,
		Rows:      rows,
		Vlines:    vlines,
		Hlines:    hlines,
		Headers:   headers,
		Footer:    footer,
		HasGutter: hasGutter,
	}
}

func getOrSizing(tracks []Sizing, idx int, defaultVal Sizing) Sizing {
	if idx < len(tracks) {
		return tracks[idx]
	}
	if len(tracks) > 0 {
		return tracks[len(tracks)-1]
	}
	return defaultVal
}

func (r CellGrid) Entry(x uint, y uint) *Entry {
	if r.HasGutter {
		if x%2 == 0 && y%2 == 0 {
			c := uint(1 + len(r.Cols)/2)
			idx := (y/2)*c + x/2
			if int(idx) < len(r.Entries) {
				e := r.Entries[idx]
				return &e
			}
		}
		return nil
	}
	c := uint(len(r.Cols))
	idx := y*c + x
	if int(idx) < len(r.Entries) {
		e := r.Entries[idx]
		return &e
	}
	return nil
}

func (r CellGrid) Cell(x uint, y uint) *Cell {
	entry := r.Entry(x, y)
	if entry == nil {
		return nil
	}
	if ec, ok := (*entry).(EntryCell); ok {
		return &ec.V
	}
	return nil
}

func (r CellGrid) ParentCellPosition(x uint, y uint) *Axes {
	entry := r.Entry(x, y)
	if entry == nil {
		return nil
	}
	switch e := (*entry).(type) {
	case EntryCell:
		result := Axes{X: x, Y: y}
		return &result
	case EntryMerged:
		c := r.NonGutterColumnCount()
		factor := uint(1)
		if r.HasGutter {
			factor = 2
		}
		px := factor * (e.Parent % c)
		py := factor * (e.Parent / c)
		result := Axes{X: px, Y: py}
		return &result
	}
	return nil
}

func (r CellGrid) EffectiveParentCellPosition(x uint, y uint) *Axes {
	if r.HasGutter {
		adjX := x + x%2
		adjY := y + y%2
		parent := r.ParentCellPosition(adjX, adjY)
		if parent == nil {
			return nil
		}
		px, _ := parent.X.(uint)
		py, _ := parent.Y.(uint)
		if px <= x && py <= y {
			return parent
		}
		return nil
	}
	return r.ParentCellPosition(x, y)
}

func (r CellGrid) IsGutterTrack(index uint) bool {
	return r.HasGutter && index%2 == 1
}

func (r CellGrid) EffectiveColspanOfCell(cell Cell) uint {
	if r.HasGutter {
		return 2*uint(cell.Colspan) - 1
	}
	return uint(cell.Colspan)
}

func (r CellGrid) EffectiveRowspanOfCell(cell Cell) uint {
	if r.HasGutter {
		return 2*uint(cell.Rowspan) - 1
	}
	return uint(cell.Rowspan)
}

func (r CellGrid) NonGutterColumnCount() uint {
	if r.HasGutter {
		return uint(1 + len(r.Cols)/2)
	}
	return uint(len(r.Cols))
}

func (r CellGrid) NonGutterRowCount() uint {
	if r.HasGutter {
		return uint(1 + len(r.Rows)/2)
	}
	return uint(len(r.Rows))
}

func (r CellGrid) HasRepeatedHeaders() bool {
	for _, h := range r.Headers {
		if h.Repeated {
			return true
		}
	}
	return false
}

func (r Footer) Range() Range {
	return Range{Start: r.Start, End: r.End}
}

func (r *PackedGridCell) ResolveCell(x uint, y uint, fill *Paint, align Smart, inset Sides, stroke Sides, breakable bool, styles StyleChain, _ Smart) Cell {
	return Cell{
		Body:             Content{},
		Fill:             fill,
		Colspan:          NonZeroUsize(1),
		Rowspan:          NonZeroUsize(1),
		Stroke:           stroke,
		StrokeOverridden: Sides{},
		Breakable:        breakable,
	}
}

func (r PackedGridCell) X(styles StyleChain) Smart {
	return Smart{}
}

func (r PackedGridCell) Y(styles StyleChain) Smart {
	return Smart{}
}

func (r PackedGridCell) Colspan(styles StyleChain) NonZeroUsize {
	return NonZeroUsize(1)
}

func (r PackedGridCell) Rowspan(styles StyleChain) NonZeroUsize {
	return NonZeroUsize(1)
}

func (r PackedGridCell) Span() Span {
	return Span{}
}

func (r *PackedTableCell) ResolveCell(x uint, y uint, fill *Paint, align Smart, inset Sides, stroke Sides, breakable bool, styles StyleChain, kind Smart) Cell {
	return Cell{
		Body:             Content{},
		Fill:             fill,
		Colspan:          NonZeroUsize(1),
		Rowspan:          NonZeroUsize(1),
		Stroke:           stroke,
		StrokeOverridden: Sides{},
		Breakable:        breakable,
	}
}

func (r PackedTableCell) X(styles StyleChain) Smart {
	return Smart{}
}

func (r PackedTableCell) Y(styles StyleChain) Smart {
	return Smart{}
}

func (r PackedTableCell) Colspan(styles StyleChain) NonZeroUsize {
	return NonZeroUsize(1)
}

func (r PackedTableCell) Rowspan(styles StyleChain) NonZeroUsize {
	return NonZeroUsize(1)
}

func (r PackedTableCell) Span() Span {
	return Span{}
}

func (r Repeatable) AsRepeated() interface{} {
	if r.Repeated {
		return r.Inner
	}
	return nil
}
