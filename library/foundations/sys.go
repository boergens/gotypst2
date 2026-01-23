package foundations

import "gotypst2/utils"

// SysModule creates a module with system-related things.
func SysModule(inputs Dict) Module {
	typstVersion := utils.Version()
	version := Version{Field0: []uint32{
		typstVersion.Major(),
		typstVersion.Minor(),
		typstVersion.Patch(),
	}}

	scope := Scope{}.Deduplicating()
	scope.Define("version", ValueVersion{V: version})
	scope.Define("inputs", ValueDict{V: inputs})
	return Module{}.New("sys", scope)
}
