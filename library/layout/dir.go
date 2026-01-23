package layout

type Dir int

const (
	DirLTR Dir = iota
	DirRTL
	DirTTB
	DirBTT
)

func (r Dir) IsPositive() bool {
	switch r {
	case DirLTR, DirTTB:
		return true
	case DirRTL, DirBTT:
		return false
	}
	return true
}

func (r Dir) From(side Side) Dir {
	switch side {
	case SideLeft:
		return DirLTR
	case SideRight:
		return DirRTL
	case SideTop:
		return DirTTB
	case SideBottom:
		return DirBTT
	}
	return DirLTR
}

func (r Dir) To(side Side) Dir {
	switch side {
	case SideRight:
		return DirLTR
	case SideLeft:
		return DirRTL
	case SideBottom:
		return DirTTB
	case SideTop:
		return DirBTT
	}
	return DirLTR
}

func (r Dir) Axis() Axis {
	switch r {
	case DirLTR, DirRTL:
		return AxisX
	case DirTTB, DirBTT:
		return AxisY
	}
	return AxisX
}

func (r Dir) Sign() int64 {
	switch r {
	case DirLTR, DirTTB:
		return 1
	case DirRTL, DirBTT:
		return -1
	}
	return 1
}

func (r Dir) Start() Side {
	switch r {
	case DirLTR:
		return SideLeft
	case DirRTL:
		return SideRight
	case DirTTB:
		return SideTop
	case DirBTT:
		return SideBottom
	}
	return SideLeft
}

func (r Dir) End() Side {
	switch r {
	case DirLTR:
		return SideRight
	case DirRTL:
		return SideLeft
	case DirTTB:
		return SideBottom
	case DirBTT:
		return SideTop
	}
	return SideRight
}

func (r Dir) Inv() Dir {
	switch r {
	case DirLTR:
		return DirRTL
	case DirRTL:
		return DirLTR
	case DirTTB:
		return DirBTT
	case DirBTT:
		return DirTTB
	}
	return r
}

func (r Dir) Constructor() *NativeFuncData { return &NativeFuncData{} }

func (r Dir) Scope() Scope { return Scope{} }

func (r Dir) Repr() string {
	switch r {
	case DirLTR:
		return "ltr"
	case DirRTL:
		return "rtl"
	case DirTTB:
		return "ttb"
	case DirBTT:
		return "btt"
	}
	return "ltr"
}
