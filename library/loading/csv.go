package loading

import "fmt"

type Delimiter struct {
	Field0 rune
}

type RowType int

const (
	RowTypeArray RowType = iota
	RowTypeDict
)

type Csv struct{}

func NewCsv(engine Engine, source Spanned, delimiter Delimiter, rowType RowType) (Array, error) {
	return Array{}, fmt.Errorf("not yet implemented: CSV parsing")
}

func (r Csv) Data() NativeFuncData {
	return NativeFuncData{}
}

func (r Csv) Decode(engine Engine, data Spanned, delimiter Delimiter, rowType RowType) (Array, error) {
	return NewCsv(engine, data, delimiter, rowType)
}

func (r Csv) Constructor() *NativeFuncData {
	return nil
}

func (r Csv) Scope() Scope {
	return Scope{}
}
