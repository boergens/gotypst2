package loading


type Encoding int

const (
	EncodingUtf8 Encoding = iota
)

type Read struct{}

func NewRead(engine Engine, path Spanned, encoding *Encoding) (Readable, error) {
	// Rust: path.map(DataSource::Path).load(engine.world)?
	result, err := path.Load(engine.World)
	if err != nil {
		return nil, err
	}
	loaded := result.(Loaded)

	if encoding == nil {
		// No encoding → return raw bytes
		return ReadableBytes{V: loaded.Data}, nil
	}

	switch *encoding {
	case EncodingUtf8:
		// UTF-8 encoding → convert bytes to string
		// Rust: loaded.data.to_str().within(&loaded)?
		str, err := loaded.Data.ToStr()
		if err != nil {
			return nil, err
		}
		return ReadableStr{V: str}, nil
	default:
		return nil, nil
	}
}

func (r Read) Data() NativeFuncData { panic("unimplemented") }
