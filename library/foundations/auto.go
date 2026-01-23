package foundations

// AutoValue represents the auto type, which has exactly one value: auto.
type AutoValue struct{}

// Smart represents a value that can be automatically determined.
// It is either Auto (zero value) or Custom (holding a value).
type Smart struct {
	isCustom bool
	value    interface{}
}

// SmartAuto returns a Smart in the Auto state.
func SmartAuto() Smart { return Smart{} }

// SmartCustom returns a Smart holding a custom value.
func SmartCustom(v interface{}) Smart { return Smart{isCustom: true, value: v} }

func (r AutoValue) Repr() string { return "auto" }

func (r Smart) IsAuto() bool { return !r.isCustom }

func (r Smart) IsCustom() bool { return r.isCustom }

func (r Smart) IsCustomAnd(f interface{}) bool {
	if !r.isCustom {
		return false
	}
	if fn, ok := f.(func(interface{}) bool); ok {
		return fn(r.value)
	}
	return false
}

func (r Smart) AsRef() Smart { return r }

func (r Smart) Custom() interface{} {
	if !r.isCustom {
		return nil
	}
	return r.value
}

func (r Smart) Map(f interface{}) Smart {
	if !r.isCustom {
		return Smart{}
	}
	if fn, ok := f.(func(interface{}) interface{}); ok {
		return Smart{isCustom: true, value: fn(r.value)}
	}
	return Smart{}
}

func (r Smart) MapOr(defaultVal interface{}, f interface{}) interface{} {
	if !r.isCustom {
		return defaultVal
	}
	if fn, ok := f.(func(interface{}) interface{}); ok {
		return fn(r.value)
	}
	return defaultVal
}

func (r Smart) Or(other Smart) Smart {
	if r.isCustom {
		return r
	}
	return other
}

func (r Smart) OrElse(f interface{}) Smart {
	if r.isCustom {
		return r
	}
	if fn, ok := f.(func() Smart); ok {
		return fn()
	}
	return Smart{}
}

func (r Smart) AndThen(f interface{}) Smart {
	if !r.isCustom {
		return Smart{}
	}
	if fn, ok := f.(func(interface{}) Smart); ok {
		return fn(r.value)
	}
	return Smart{}
}

func (r Smart) UnwrapOr(defaultVal interface{}) interface{} {
	if !r.isCustom {
		return defaultVal
	}
	return r.value
}

func (r Smart) UnwrapOrElse(f interface{}) interface{} {
	if !r.isCustom {
		if fn, ok := f.(func() interface{}); ok {
			return fn()
		}
		return nil
	}
	return r.value
}

func (r Smart) UnwrapOrDefault() interface{} {
	if !r.isCustom {
		return nil
	}
	return r.value
}

func (r Smart) Flatten() Smart {
	if !r.isCustom {
		return Smart{}
	}
	if inner, ok := r.value.(Smart); ok {
		return inner
	}
	return Smart{}
}
