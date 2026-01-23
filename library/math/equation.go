package math


type EquationElem struct {
	Block Settable
	Numbering Settable
	NumberAlign Settable
	Supplement Settable
	Alt Settable
	Body Content
	Locale *Locale
}

type PackedEquation struct{}

func (r EquationElem) New(body Content) EquationElem {
	return EquationElem{Body: body}
}

func (r *EquationElem) WithBlock(block bool) EquationElem {
	r.Block = Settable{Value: block, IsSet: true}
	return *r
}

func (r *EquationElem) WithNumbering(numbering *Numbering) EquationElem {
	r.Numbering = Settable{Value: numbering, IsSet: true}
	return *r
}

func (r *EquationElem) WithNumberAlign(numberAlign SpecificAlignment) EquationElem {
	r.NumberAlign = Settable{Value: numberAlign, IsSet: true}
	return *r
}

func (r *EquationElem) WithSupplement(supplement Smart) EquationElem {
	r.Supplement = Settable{Value: supplement, IsSet: true}
	return *r
}

func (r *EquationElem) WithAlt(alt *string) EquationElem {
	r.Alt = Settable{Value: alt, IsSet: true}
	return *r
}

func (r *EquationElem) WithLocale(locale Locale) EquationElem {
	r.Locale = &locale
	return *r
}

func (r *PackedEquation) Synthesize(engine Engine, styles StyleChain) error {
	// Resolves the supplement and locale during synthesis.
	return nil
}

func (r PackedEquation) ShowSet(styles StyleChain) Styles {
	return Styles{}
}

func (r PackedEquation) Update() *CounterUpdate {
	return nil
}

func (r PackedEquation) Supplement() Content {
	return Content{}
}

func (r PackedEquation) Counter() Counter {
	return Counter{}
}

func (r PackedEquation) Numbering() *Numbering {
	return nil
}

func (r PackedEquation) Outlined() bool {
	return false
}

func (r PackedEquation) Prefix(numbers Content) Content {
	supplement := r.Supplement()
	_ = supplement
	return numbers
}

func (r PackedEquation) Body() Content {
	return Content{}
}
