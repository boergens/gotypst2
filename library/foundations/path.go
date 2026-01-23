package foundations

type PathOrStr int

type RootedPath struct{}

func (r PathOrStr) Resolve(within FileId) HintedStrResult { panic("unimplemented") }

func (r PathOrStr) ResolveIfSome(within *FileId) HintedStrResult { panic("unimplemented") }

func (r RootedPath) Construct(path Spanned) SourceResult { panic("unimplemented") }

func (r RootedPath) Constructor() *NativeFuncData { panic("unimplemented") }

func (r RootedPath) Scope() Scope { panic("unimplemented") }

func (r RootedPath) Repr() string { panic("unimplemented") }
