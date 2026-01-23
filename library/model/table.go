package model


type TableElem struct {
	Columns      Settable
	Rows         Settable
	ColumnGutter Settable
	RowGutter    Settable
	Inset        Settable
	Align        Settable
	Fill         Settable
	Stroke       Settable
	Children     []TableChild
	Summary      Settable
	Grid         *CellGrid
}

type TableChild interface{ isTableChild() }

type TableChildHeader struct{ V Packed }
type TableChildFooter struct{ V Packed }
type TableChildItem struct{ V TableItem }

func (TableChildHeader) isTableChild() {}
func (TableChildFooter) isTableChild() {}
func (TableChildItem) isTableChild()   {}

type TableItem interface{ isTableItem() }

type TableItemHLine struct{ V Packed }
type TableItemVLine struct{ V Packed }
type TableItemCell struct{ V Packed }

func (TableItemHLine) isTableItem() {}
func (TableItemVLine) isTableItem() {}
func (TableItemCell) isTableItem()  {}

type TableHeader struct {
	Repeat   Settable
	Level    Settable
	Children []TableItem
}

type TableFooter struct {
	Repeat   Settable
	Children []TableItem
}

type TableHLine struct {
	Y        Settable
	Start    Settable
	End      Settable
	Stroke   Settable
	Position Settable
}

type TableVLine struct {
	X        Settable
	Start    Settable
	End      Settable
	Stroke   Settable
	Position Settable
}

type TableCell struct {
	Body       Content
	X          Settable
	Y          Settable
	Colspan    Settable
	Rowspan    Settable
	Inset      Settable
	Align      Settable
	Fill       Settable
	Stroke     Settable
	Breakable  Settable
	Kind       Settable
	IsRepeated Settable
}

type PackedTable struct{}

func (r *PackedTable) Synthesize(engine Engine, styles StyleChain) error {
	return nil
}

func (r TableCell) New(body Content) TableCell {
	return TableCell{Body: body}
}

func (r *TableCell) WithX(x Smart) TableCell {
	r.X = Settable{Value: x, IsSet: true}
	return *r
}

func (r *TableCell) WithY(y Smart) TableCell {
	r.Y = Settable{Value: y, IsSet: true}
	return *r
}

func (r *TableCell) WithColspan(colspan NonZeroUsize) TableCell {
	r.Colspan = Settable{Value: colspan, IsSet: true}
	return *r
}

func (r *TableCell) WithRowspan(rowspan NonZeroUsize) TableCell {
	r.Rowspan = Settable{Value: rowspan, IsSet: true}
	return *r
}

func (r *TableCell) WithInset(inset Smart) TableCell {
	r.Inset = Settable{Value: inset, IsSet: true}
	return *r
}

func (r *TableCell) WithAlign(align Smart) TableCell {
	r.Align = Settable{Value: align, IsSet: true}
	return *r
}

func (r *TableCell) WithFill(fill Smart) TableCell {
	r.Fill = Settable{Value: fill, IsSet: true}
	return *r
}

func (r *TableCell) WithStroke(stroke Sides) TableCell {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *TableCell) WithBreakable(breakable Smart) TableCell {
	r.Breakable = Settable{Value: breakable, IsSet: true}
	return *r
}

func (r *TableCell) WithKind(kind Smart) TableCell {
	r.Kind = Settable{Value: kind, IsSet: true}
	return *r
}

func (r *TableCell) WithIsRepeated(isRepeated bool) TableCell {
	r.IsRepeated = Settable{Value: isRepeated, IsSet: true}
	return *r
}

func (r TableElem) New(children []TableChild) TableElem {
	return TableElem{Children: children}
}

func (r *TableElem) WithColumns(columns TrackSizings) TableElem {
	r.Columns = Settable{Value: columns, IsSet: true}
	return *r
}

func (r *TableElem) WithRows(rows TrackSizings) TableElem {
	r.Rows = Settable{Value: rows, IsSet: true}
	return *r
}

func (r *TableElem) WithColumnGutter(columnGutter TrackSizings) TableElem {
	r.ColumnGutter = Settable{Value: columnGutter, IsSet: true}
	return *r
}

func (r *TableElem) WithRowGutter(rowGutter TrackSizings) TableElem {
	r.RowGutter = Settable{Value: rowGutter, IsSet: true}
	return *r
}

func (r *TableElem) WithInset(inset Celled) TableElem {
	r.Inset = Settable{Value: inset, IsSet: true}
	return *r
}

func (r *TableElem) WithAlign(align Celled) TableElem {
	r.Align = Settable{Value: align, IsSet: true}
	return *r
}

func (r *TableElem) WithFill(fill Celled) TableElem {
	r.Fill = Settable{Value: fill, IsSet: true}
	return *r
}

func (r *TableElem) WithStroke(stroke Celled) TableElem {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *TableElem) WithSummary(summary *string) TableElem {
	r.Summary = Settable{Value: summary, IsSet: true}
	return *r
}

func (r *TableElem) WithGrid(grid CellGrid) TableElem {
	r.Grid = &grid
	return *r
}

func (r TableElem) Constructor() *NativeFuncData {
	return nil
}

func (r TableElem) Scope() Scope {
	return Scope{}
}

func (r TableFooter) New(children []TableItem) TableFooter {
	return TableFooter{Children: children}
}

func (r *TableFooter) WithRepeat(repeat bool) TableFooter {
	r.Repeat = Settable{Value: repeat, IsSet: true}
	return *r
}

func (r TableHLine) New() TableHLine {
	return TableHLine{}
}

func (r *TableHLine) WithY(y Smart) TableHLine {
	r.Y = Settable{Value: y, IsSet: true}
	return *r
}

func (r *TableHLine) WithStart(start uint) TableHLine {
	r.Start = Settable{Value: start, IsSet: true}
	return *r
}

func (r *TableHLine) WithEnd(end *NonZeroUsize) TableHLine {
	r.End = Settable{Value: end, IsSet: true}
	return *r
}

func (r *TableHLine) WithStroke(stroke *Stroke) TableHLine {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *TableHLine) WithPosition(position OuterVAlignment) TableHLine {
	r.Position = Settable{Value: position, IsSet: true}
	return *r
}

func (r TableHeader) New(children []TableItem) TableHeader {
	return TableHeader{Children: children}
}

func (r *TableHeader) WithRepeat(repeat bool) TableHeader {
	r.Repeat = Settable{Value: repeat, IsSet: true}
	return *r
}

func (r *TableHeader) WithLevel(level NonZeroU32) TableHeader {
	r.Level = Settable{Value: level, IsSet: true}
	return *r
}

func (r TableVLine) New() TableVLine {
	return TableVLine{}
}

func (r *TableVLine) WithX(x Smart) TableVLine {
	r.X = Settable{Value: x, IsSet: true}
	return *r
}

func (r *TableVLine) WithStart(start uint) TableVLine {
	r.Start = Settable{Value: start, IsSet: true}
	return *r
}

func (r *TableVLine) WithEnd(end *NonZeroUsize) TableVLine {
	r.End = Settable{Value: end, IsSet: true}
	return *r
}

func (r *TableVLine) WithStroke(stroke *Stroke) TableVLine {
	r.Stroke = Settable{Value: stroke, IsSet: true}
	return *r
}

func (r *TableVLine) WithPosition(position OuterHAlignment) TableVLine {
	r.Position = Settable{Value: position, IsSet: true}
	return *r
}
