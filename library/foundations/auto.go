package foundations

type AutoValue struct{}

type Smart int

func (r AutoValue) Repr() string { panic("unimplemented") }

func (r Smart) IsAuto() bool { panic("unimplemented") }

func (r Smart) IsCustom() bool { panic("unimplemented") }

func (r Smart) IsCustomAnd(f interface{}) bool { panic("unimplemented") }

func (r Smart) AsRef() Smart { panic("unimplemented") }

func (r Smart) Custom() interface{} { panic("unimplemented") }

func (r Smart) Map(f interface{}) Smart { panic("unimplemented") }

func (r Smart) MapOr(defaultVal interface{}, f interface{}) interface{} { panic("unimplemented") }

func (r Smart) Or(other Smart) Smart { panic("unimplemented") }

func (r Smart) OrElse(f interface{}) Smart { panic("unimplemented") }

func (r Smart) AndThen(f interface{}) Smart { panic("unimplemented") }

func (r Smart) UnwrapOr(defaultVal interface{}) interface{} { panic("unimplemented") }

func (r Smart) UnwrapOrElse(f interface{}) interface{} { panic("unimplemented") }

func (r Smart) UnwrapOrDefault() interface{} { panic("unimplemented") }

func (r Smart) Flatten() Smart { panic("unimplemented") }
