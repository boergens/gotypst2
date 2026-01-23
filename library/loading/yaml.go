package loading


type Yaml struct{}

func NewYaml(engine Engine, source Spanned) (Value, error) { panic("unimplemented") }

func FormatYamlError(error Error) LoadError { panic("unimplemented") }

func (r Yaml) Data() NativeFuncData { panic("unimplemented") }

func (r Yaml) Decode(engine Engine, data Spanned) (Value, error) { panic("unimplemented") }

func (r Yaml) Encode(value Spanned) (Str, error) { panic("unimplemented") }

func (r Yaml) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Yaml) Scope() Scope { panic("unimplemented") }
