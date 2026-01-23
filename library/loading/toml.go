package loading

type Toml struct{}

func NewToml(engine Engine, source Spanned) SourceResult { panic("unimplemented") }

func (r Toml) Data() NativeFuncData { panic("unimplemented") }

func (r Toml) Decode(engine Engine, data Spanned) SourceResult { panic("unimplemented") }

func (r Toml) Encode(value Spanned, pretty bool) SourceResult { panic("unimplemented") }

func (r Toml) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Toml) Scope() Scope { panic("unimplemented") }
