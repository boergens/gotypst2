package container

type InlineCallback struct {
	Captured Content
	F        interface{}
}

type BlockSingleCallback struct {
	Captured Content
	F        interface{}
}

type BlockMultiCallback struct {
	Captured Content
	F        interface{}
}

func (r BlockMultiCallback) New(captured Packed, f interface{}) BlockMultiCallback {
	panic("unimplemented")
}

func (r BlockMultiCallback) Call(engine Engine, locator Locator, styles StyleChain, regions Regions) SourceResult {
	panic("unimplemented")
}

func (r BlockSingleCallback) New(captured Packed, f interface{}) BlockSingleCallback {
	panic("unimplemented")
}

func (r BlockSingleCallback) Call(engine Engine, locator Locator, styles StyleChain, region Region) SourceResult {
	panic("unimplemented")
}

func (r InlineCallback) New(captured Packed, f interface{}) InlineCallback { panic("unimplemented") }

func (r InlineCallback) Call(engine Engine, locator Locator, styles StyleChain, region Size) SourceResult {
	panic("unimplemented")
}
