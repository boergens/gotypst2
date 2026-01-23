package foundations

import "fmt"

type Version struct {
	Field0 []uint32
}

type VersionComponents interface{ isVersionComponents() }

type VersionComponentsSingle struct{ V uint32 }
type VersionComponentsMultiple struct{ V []uint32 }

func (VersionComponentsSingle) isVersionComponents()  {}
func (VersionComponentsMultiple) isVersionComponents() {}

var versionComponentNames = [3]string{"major", "minor", "patch"}

func (r Version) New() Version {
	return Version{}
}

func (r Version) Component(name string) (int64, error) {
	for i, compName := range versionComponentNames {
		if compName == name {
			if i < len(r.Field0) {
				return int64(r.Field0[i]), nil
			}
			return 0, nil
		}
	}
	return 0, fmt.Errorf("unknown version component")
}

func (r *Version) Push(component uint32) {
	r.Field0 = append(r.Field0, component)
}

func (r Version) Values() []uint32 {
	return r.Field0
}

func (r Version) Construct(components []VersionComponents) Version {
	version := Version{}
	for _, c := range components {
		switch v := c.(type) {
		case VersionComponentsSingle:
			version.Field0 = append(version.Field0, v.V)
		case VersionComponentsMultiple:
			version.Field0 = append(version.Field0, v.V...)
		}
	}
	return version
}

func (r Version) At(index int64) (int64, error) {
	idx := index
	if idx < 0 {
		posIdx := int64(len(r.Field0)) + idx
		if posIdx < 0 {
			return 0, fmt.Errorf("component index out of bounds (index: %d, len: %d)", index, len(r.Field0))
		}
		idx = posIdx
	}
	if idx >= 0 && int(idx) < len(r.Field0) {
		return int64(r.Field0[idx]), nil
	}
	return 0, nil
}

func (r Version) Constructor() *NativeFuncData {
	return &NativeFuncData{}
}

func (r Version) Scope() Scope {
	return Scope{}
}

func (r Version) Repr() string {
	parts := make([]string, len(r.Field0))
	for i, v := range r.Field0 {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return fmt.Sprintf("version%s", PrettyArrayLike(parts, false))
}
