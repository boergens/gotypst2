package loading


type Toml struct{}

func NewToml(engine Engine, source Spanned) (Dict, error) { panic("unimplemented") }

func (r Toml) Data() NativeFuncData { panic("unimplemented") }

func (r Toml) Decode(engine Engine, data Spanned) (Dict, error) { panic("unimplemented") }

func (r Toml) Encode(value Spanned, pretty bool) (Str, error) { panic("unimplemented") }

func (r Toml) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Toml) Scope() Scope { panic("unimplemented") }
