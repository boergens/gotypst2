package foundations

func FieldsOn(ty Type) []interface{} {
	switch ty.Name() {
	case "version":
		return []interface{}{"major", "minor", "patch"}
	case "length":
		return []interface{}{"em", "abs"}
	case "relative":
		return []interface{}{"ratio", "length"}
	case "stroke":
		return []interface{}{"paint", "thickness", "cap", "join", "dash", "miter-limit"}
	case "alignment":
		return []interface{}{"x", "y"}
	default:
		return nil
	}
}
