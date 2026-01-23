package foundations

type Str struct {
	Field0 string
}

type ToStr int

type Base int

type UnicodeNormalForm int

type Regex struct {
	Field0 Regex
}

type StrPattern int

type StrSide int

type Replacement int

type Char struct{}

type EcoString struct{}

func (r Base) Value() int64 { panic("unimplemented") }

func (r Char) Repr() string { panic("unimplemented") }

func (r EcoString) Repr() string { panic("unimplemented") }

func (r Regex) New(re string) StrResult { panic("unimplemented") }

func (r Regex) Construct(regex Spanned) SourceResult { panic("unimplemented") }

func (r Regex) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Regex) Scope() Scope { panic("unimplemented") }

func (r Regex) Repr() string { panic("unimplemented") }

func (r Str) New() Str { panic("unimplemented") }

func (r Str) IsEmpty() bool { panic("unimplemented") }

func (r Str) Repeat(n uint) StrResult { panic("unimplemented") }

func (r Str) AsStr() string { panic("unimplemented") }

func (r Str) Construct(value ToStr, base Spanned) SourceResult { panic("unimplemented") }

func (r Str) Len() uint { panic("unimplemented") }

func (r Str) First(defaultVal *Str) StrResult { panic("unimplemented") }

func (r Str) Last(defaultVal *Str) StrResult { panic("unimplemented") }

func (r Str) At(index int64, defaultVal *Value) StrResult { panic("unimplemented") }

func (r Str) Slice(start int64, end *int64, count *int64) StrResult { panic("unimplemented") }

func (r Str) Clusters() Array { panic("unimplemented") }

func (r Str) Codepoints() Array { panic("unimplemented") }

func (r Str) ToUnicode(character rune) uint32 { panic("unimplemented") }

func (r Str) FromUnicode(value uint32) StrResult { panic("unimplemented") }

func (r Str) Normalize(form UnicodeNormalForm) Str { panic("unimplemented") }

func (r Str) Contains(pattern StrPattern) bool { panic("unimplemented") }

func (r Str) StartsWith(pattern StrPattern) bool { panic("unimplemented") }

func (r Str) EndsWith(pattern StrPattern) bool { panic("unimplemented") }

func (r Str) Find(pattern StrPattern) *Str { panic("unimplemented") }

func (r Str) Position(pattern StrPattern) *uint { panic("unimplemented") }

func (r Str) Match(pattern StrPattern) *Dict { panic("unimplemented") }

func (r Str) Matches(pattern StrPattern) Array { panic("unimplemented") }

func (r Str) Replace(engine Engine, context Tracked, pattern StrPattern, replacement Replacement, count *uint) SourceResult {
	panic("unimplemented")
}

func (r Str) Trim(pattern *StrPattern, at *StrSide, repeat bool) Str { panic("unimplemented") }

func (r Str) Split(pattern *StrPattern) Array { panic("unimplemented") }

func (r Str) Rev() Str { panic("unimplemented") }

func (r Str) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Str) Scope() Scope { panic("unimplemented") }

func (r Str) Repr() string { panic("unimplemented") }

func (r Str) Add(rhs Str) Output { panic("unimplemented") }

func (r Str) AddAssign(rhs Str) {}

func (r Str) Borrow() string { panic("unimplemented") }
