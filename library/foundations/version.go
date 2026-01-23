package foundations


type Version struct {
	Field0 []uint32
}

type VersionComponents interface { isVersionComponents() }

type VersionComponentsSingle struct { V uint32 }
type VersionComponentsMultiple struct { V []uint32 }

func (VersionComponentsSingle) isVersionComponents() {}
func (VersionComponentsMultiple) isVersionComponents() {}

func (r Version) New() Version { panic("unimplemented") }

func (r Version) Component(name string) (int64, error) { panic("unimplemented") }

func (r *Version) Push(component uint32) {}

func (r Version) Values() []uint32 { panic("unimplemented") }

func (r Version) Construct(components []VersionComponents) Version { panic("unimplemented") }

func (r Version) At(index int64) (int64, error) { panic("unimplemented") }

func (r Version) Constructor() *NativeFuncData { panic("unimplemented") }

func (r Version) Scope() Scope { panic("unimplemented") }

func (r Version) Repr() string { panic("unimplemented") }
