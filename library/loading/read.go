package loading


type Encoding int

const (
	EncodingUtf8 Encoding = iota
)

type Read struct{}

func NewRead(engine Engine, path Spanned, encoding *Encoding) (Readable, error) { panic("unimplemented") }

func (r Read) Data() NativeFuncData { panic("unimplemented") }
