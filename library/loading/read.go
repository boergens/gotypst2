package loading

type Encoding int

type Read struct{}

func NewRead(engine Engine, path Spanned, encoding *Encoding) SourceResult { panic("unimplemented") }

func (r Read) Data() NativeFuncData { panic("unimplemented") }
