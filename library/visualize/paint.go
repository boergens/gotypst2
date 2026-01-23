package visualize

type Paint int

func (r Paint) UnwrapSolid() Color { panic("unimplemented") }

func (r Paint) Relative() Smart { panic("unimplemented") }

func (r Paint) AsDecoration() Paint { panic("unimplemented") }

func (r Paint) Repr() string { panic("unimplemented") }
