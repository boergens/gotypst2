package foundations

type Datetime int

type DisplayPattern struct {
	Field0 Str
	Field1 OwnedFormatItem
}

func (r Datetime) FromYmd(year int32, month uint8, day uint8) *Datetime { panic("unimplemented") }

func (r Datetime) FromHms(hour uint8, minute uint8, second uint8) *Datetime { panic("unimplemented") }

func (r Datetime) FromYmdHms(year int32, month uint8, day uint8, hour uint8, minute uint8, second uint8) *Datetime {
	panic("unimplemented")
}

func (r Datetime) FromTomlDict(dict Dict) *Datetime { panic("unimplemented") }

func (r Datetime) Kind() interface{} { panic("unimplemented") }

func (r Datetime) Construct(year *int32, month *Month, day *uint8, hour *uint8, minute *uint8, second *uint8) HintedStrResult {
	panic("unimplemented")
}

func (r Datetime) Today(engine Engine, offset Smart) StrResult { panic("unimplemented") }

func (r Datetime) Display(pattern Smart) StrResult { panic("unimplemented") }

func (r Datetime) Year() *int32 { panic("unimplemented") }

func (r Datetime) Month() *uint8 { panic("unimplemented") }

func (r Datetime) Weekday() *uint8 { panic("unimplemented") }

func (r Datetime) Day() *uint8 { panic("unimplemented") }

func (r Datetime) Hour() *uint8 { panic("unimplemented") }

func (r Datetime) Minute() *uint8 { panic("unimplemented") }

func (r Datetime) Second() *uint8 { panic("unimplemented") }

func (r Datetime) Ordinal() *uint16 { panic("unimplemented") }

func (r Datetime) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Datetime) Scope() Scope { panic("unimplemented") }

func (r Datetime) Repr() string { panic("unimplemented") }

func (r Datetime) Add(rhs Duration) Output { panic("unimplemented") }

func (r Datetime) Sub(rhs Duration) Output { panic("unimplemented") }
