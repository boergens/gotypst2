package foundations

import "fmt"

type PathOrStr interface{ isPathOrStr() }

type PathOrStrPath struct{ V RootedPath }
type PathOrStrStr struct{ V Str }

func (PathOrStrPath) isPathOrStr() {}
func (PathOrStrStr) isPathOrStr() {}

type RootedPath struct{}

func (r RootedPath) Construct(path Spanned) (RootedPath, error) {
	pos, ok := path.V.(PathOrStr)
	if !ok {
		return RootedPath{}, fmt.Errorf("expected path or string")
	}
	switch v := pos.(type) {
	case PathOrStrPath:
		return v.V, nil
	case PathOrStrStr:
		fileID := path.Span.ID()
		if fileID == nil {
			return RootedPath{}, fmt.Errorf("cannot access file system from here")
		}
		resolved, err := resolvePathStr(v.V, *fileID)
		if err != nil {
			return RootedPath{}, err
		}
		return resolved, nil
	default:
		return RootedPath{}, fmt.Errorf("expected path or string")
	}
}

func (r RootedPath) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r RootedPath) Scope() Scope {
	return Scope{}
}

func (r RootedPath) Repr() string {
	vpath := r.VPath()
	return fmt.Sprintf("path(%q)", vpath.GetWithSlash())
}

func resolvePathStr(s Str, within FileId) (RootedPath, error) {
	root := within.Root()
	base := within.VPath()
	parent := base.Parent()
	var resolved VirtualPath
	var err error
	if parent != nil {
		resolved, err = parent.Join(string(s))
	} else {
		resolved, err = base.Join(string(s))
	}
	if err != nil {
		return RootedPath{}, err
	}
	return NewRootedPath(root, resolved), nil
}
