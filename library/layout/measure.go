package layout

type Measure struct{}

func NewMeasure(engine Engine, context Tracked, span Span, width Smart, height Smart, content Content) (Dict, error) {
	pod := Region{}.New(
		Size{X: Abs{}.Inf(), Y: Abs{}.Inf()},
		Axes{X: false, Y: false},
	)

	frame, err := engine.Routines.LayoutFrame(engine, content, Locator{}, StyleChain{}, pod)
	if err != nil {
		return Dict{}, err
	}
	size := frame.Size()
	return Dict{}.With("width", size.X).With("height", size.Y), nil
}

func (r Measure) Data() NativeFuncData {
	return NativeFuncData{}
}
