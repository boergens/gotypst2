package foundations


type PathOrStr interface { isPathOrStr() }

type PathOrStrPath struct { V RootedPath }
type PathOrStrStr struct { V Str }

func (PathOrStrPath) isPathOrStr() {}
func (PathOrStrStr) isPathOrStr() {}

type RootedPath struct{}

func (r RootedPath) Construct(path Spanned) (RootedPath, error) { panic("unimplemented") }

func (r RootedPath) Constructor() *NativeFuncData { panic("unimplemented") }

func (r RootedPath) Scope() Scope { panic("unimplemented") }

func (r RootedPath) Repr() string { panic("unimplemented") }
