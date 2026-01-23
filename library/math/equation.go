package math

type EquationElem struct {
	Block       Settable
	Numbering   Settable
	NumberAlign Settable
	Supplement  Settable
	Alt         Settable
	Body        Content
	Locale      *Locale
}

type PackedEquation struct{}

func (r EquationElem) New(body Content) EquationElem { panic("unimplemented") }

func (r EquationElem) WithBlock(block bool) EquationElem { panic("unimplemented") }

func (r EquationElem) WithNumbering(numbering *Numbering) EquationElem { panic("unimplemented") }

func (r EquationElem) WithNumberAlign(numberAlign SpecificAlignment) EquationElem {
	panic("unimplemented")
}

func (r EquationElem) WithSupplement(supplement Smart) EquationElem { panic("unimplemented") }

func (r EquationElem) WithAlt(alt *string) EquationElem { panic("unimplemented") }

func (r EquationElem) WithLocale(locale Locale) EquationElem { panic("unimplemented") }

func (r PackedEquation) Synthesize(engine Engine, styles StyleChain) SourceResult {
	panic("unimplemented")
}

func (r PackedEquation) ShowSet(styles StyleChain) Styles { panic("unimplemented") }

func (r PackedEquation) Update() *CounterUpdate { panic("unimplemented") }

func (r PackedEquation) Supplement() Content { panic("unimplemented") }

func (r PackedEquation) Counter() Counter { panic("unimplemented") }

func (r PackedEquation) Numbering() *Numbering { panic("unimplemented") }

func (r PackedEquation) Outlined() bool { panic("unimplemented") }

func (r PackedEquation) Prefix(numbers Content) Content { panic("unimplemented") }

func (r PackedEquation) Body() Content { panic("unimplemented") }
