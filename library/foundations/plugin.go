package foundations


type PluginFunc struct {
	Plugin Plugin
	NameField string
}

type Plugin struct{}

func NewPlugin(engine Engine, source Spanned) (Module, error) { panic("unimplemented") }

func (r Plugin) Data() NativeFuncData { panic("unimplemented") }

func (r Plugin) Transition(funcVal PluginFunc, arguments []Bytes) (Module, error) { panic("unimplemented") }

func (r Plugin) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Plugin) Scope() Scope { panic("unimplemented") }

func (r PluginFunc) Name() string { panic("unimplemented") }

func (r PluginFunc) Call(args []Bytes) (Bytes, error) { panic("unimplemented") }

func (r PluginFunc) Transition(args []Bytes) (Module, error) { panic("unimplemented") }
