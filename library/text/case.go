package text

type Caseable int

type Case int

type Lower struct{}

type Upper struct{}

func NewLower(text Caseable) Caseable { panic("unimplemented") }

func NewUpper(text Caseable) Caseable { panic("unimplemented") }

func (r Case) Apply(text string) string { panic("unimplemented") }

func (r Lower) Data() NativeFuncData { panic("unimplemented") }

func (r Upper) Data() NativeFuncData { panic("unimplemented") }
