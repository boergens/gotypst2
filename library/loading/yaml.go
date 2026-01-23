package loading

type Yaml struct{}

func NewYaml(engine Engine, source Spanned) SourceResult { panic("unimplemented") }

func FormatYamlError(error Error) LoadError { panic("unimplemented") }

func (r Yaml) Data() NativeFuncData { panic("unimplemented") }

func (r Yaml) Decode(engine Engine, data Spanned) SourceResult { panic("unimplemented") }

func (r Yaml) Encode(value Spanned) SourceResult { panic("unimplemented") }

func (r Yaml) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Yaml) Scope() Scope { panic("unimplemented") }
