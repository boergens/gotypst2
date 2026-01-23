package visualize


type Paint interface { isPaint() }

type PaintSolid struct { V Color }
type PaintGradient struct { V Gradient }
type PaintTiling struct { V Tiling }

func (PaintSolid) isPaint() {}
func (PaintGradient) isPaint() {}
func (PaintTiling) isPaint() {}
