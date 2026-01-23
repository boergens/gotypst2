package text


type Locale struct {
	Lang Lang
	Region *Region
}

type Lang struct {
	Field0 [3]uint8
	Field1 uint8
}

type Region struct {
	Field0 [2]uint8
}

type WritingScript struct {
	Field0 [4]uint8
	Field1 uint8
}

type LocalName interface {
	LocalName(lang Lang, region *Region) interface{}
	LocalNameIn(styles StyleChain) interface{}
}

func LocalizedStr(lang Lang, region *Region, key string) interface{} { panic("unimplemented") }

func (r Lang) AsStr() string { panic("unimplemented") }

func (r Lang) Dir() Dir { panic("unimplemented") }

func (r Lang) FromStr(iso string) (Lang, error) { panic("unimplemented") }

func (r Locale) New(lang Lang, region *Region) Locale { panic("unimplemented") }

func (r Locale) GetIn(styles StyleChain) Locale { panic("unimplemented") }

func (r Locale) Rfc3066() string { panic("unimplemented") }

func (r Region) AsStr() string { panic("unimplemented") }

func (r Region) FromStr(iso string) (Region, error) { panic("unimplemented") }

func (r WritingScript) AsStr() string { panic("unimplemented") }

func (r WritingScript) AsBytes() [4]uint8 { panic("unimplemented") }

func (r WritingScript) FromStr(iso string) (WritingScript, error) { panic("unimplemented") }
