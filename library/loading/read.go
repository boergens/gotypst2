package loading

type Encoding int

const (
	EncodingUtf8 Encoding = iota
)

type Read struct{}

func NewRead(engine Engine, path Spanned, encoding *Encoding) (Readable, error) {
	// Map path to DataSource::Path, preserving span
	source := Spanned{V: DataSourcePath{V: path.V}, Span: path.Span}
	// Load data from the engine's world
	loaded, err := source.Load(engine.World)
	if err != nil {
		return nil, err
	}
	// Match on encoding
	if encoding == nil {
		return ReadableBytes{V: loaded.Data}, nil
	}
	switch *encoding {
	case EncodingUtf8:
		s, err := loaded.Data.ToStr()
		if err != nil {
			return nil, loaded.Within(err)
		}
		return ReadableStr{V: s}, nil
	default:
		return ReadableBytes{V: loaded.Data}, nil
	}
}

func (r Read) Data() NativeFuncData { return NativeFuncData{} }
