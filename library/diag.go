package library


type Warned struct {
	Output interface{}
	Warnings []SourceDiagnostic
}

type SourceDiagnostic struct {
	Severity Severity
	Span Span
	Message string
	Trace []Spanned
	Hints []Spanned
}

type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
)

type DeprecationSink interface {
	Emit(message string, until *string)
}

type Tracepoint interface { isTracepoint() }

type TracepointCall struct { V *string }
type TracepointShow struct { V string }
type TracepointImport struct{}

func (TracepointCall) isTracepoint() {}
func (TracepointShow) isTracepoint() {}
func (TracepointImport) isTracepoint() {}

type Trace interface {
	Trace(world Tracked, makePoint interface{}, span Span) Self
}

type At interface {
	At(span Span) (interface{}, error)
}

type HintedString struct {
	Field0 []string
}

type Hint interface {
	Hint(hint ImplInto) (interface{}, error)
}

type FileError interface { isFileError() }

type FileErrorNotFound struct { V string }
type FileErrorAccessDenied struct{}
type FileErrorIsDirectory struct{}
type FileErrorNotSource struct{}
type FileErrorInvalidUtf8 struct{}
type FileErrorPackage struct { V PackageError }
type FileErrorOther struct { V *string }

func (FileErrorNotFound) isFileError() {}
func (FileErrorAccessDenied) isFileError() {}
func (FileErrorIsDirectory) isFileError() {}
func (FileErrorNotSource) isFileError() {}
func (FileErrorInvalidUtf8) isFileError() {}
func (FileErrorPackage) isFileError() {}
func (FileErrorOther) isFileError() {}

type PackageError interface { isPackageError() }

type PackageErrorNotFound struct { V PackageSpec }
type PackageErrorVersionNotFound struct {
	V0 PackageSpec
	V1 PackageVersion
}
type PackageErrorNetworkFailed struct { V *string }
type PackageErrorMalformedArchive struct { V *string }
type PackageErrorOther struct { V *string }

func (PackageErrorNotFound) isPackageError() {}
func (PackageErrorVersionNotFound) isPackageError() {}
func (PackageErrorNetworkFailed) isPackageError() {}
func (PackageErrorMalformedArchive) isPackageError() {}
func (PackageErrorOther) isPackageError() {}

type LoadError struct {
	Pos ReportPos
	Message string
}

type LoadedWithin interface {
	Within(loaded Loaded) Output
}

type ReportPos interface { isReportPos() }

type ReportPosFull struct {
	V0 Range
	V1 LineCol
}
type ReportPosRange struct { V Range }
type ReportPosLineCol struct { V LineCol }
type ReportPosNone struct{}

func (ReportPosFull) isReportPos() {}
func (ReportPosRange) isReportPos() {}
func (ReportPosLineCol) isReportPos() {}
func (ReportPosNone) isReportPos() {}

type LineCol struct {
	Line uint32
	Col uint32
}

type ExpectInternal interface {
	ExpectInternal(msg string) (interface{}, error)
}

type E struct{}

type EngineSpan struct{}

type Option struct{}

type Result struct{}

func FormatXMLLikeError(format string, error Error) LoadError { panic("unimplemented") }

func AssertInternal(cond bool, msg string) error { panic("unimplemented") }

func PanicInternal(msg string) error { panic("unimplemented") }

func (r E) Within(loaded Loaded) Output { panic("unimplemented") }

func (r EngineSpan) Emit(message string, version *string) {}

func (r HintedString) New(message string) HintedString { panic("unimplemented") }

func (r HintedString) Message() string { panic("unimplemented") }

func (r HintedString) Hints() []string { panic("unimplemented") }

func (r *HintedString) Hint(hint ImplInto) {}

func (r *HintedString) WithHint(hint ImplInto) HintedString { panic("unimplemented") }

func (r *HintedString) WithHints(hints ImplIntoIterator) HintedString { panic("unimplemented") }

func (r LineCol) ZeroBased(line uint, col uint) LineCol { panic("unimplemented") }

func (r LineCol) OneBased(line uint, col uint) LineCol { panic("unimplemented") }

func (r LineCol) TryFromBytePos(pos uint, bytes []uint8) *LineCol { panic("unimplemented") }

func (r LineCol) Indices() (uint, uint) { panic("unimplemented") }

func (r LineCol) Numbers() (uint, uint) { panic("unimplemented") }

func (r LoadError) New(pos ImplInto, message Display, error Display) LoadError { panic("unimplemented") }

func (r Option) ExpectInternal(msg string) (interface{}, error) { panic("unimplemented") }

func (r Result) At(span Span) (interface{}, error) { panic("unimplemented") }

func (r Result) Hint(hint ImplInto) (interface{}, error) { panic("unimplemented") }

func (r Result) Within(loaded Loaded) Output { panic("unimplemented") }

func (r SourceDiagnostic) Error(span Span, message ImplInto) SourceDiagnostic { panic("unimplemented") }

func (r SourceDiagnostic) Warning(span Span, message ImplInto) SourceDiagnostic { panic("unimplemented") }

func (r *SourceDiagnostic) Hint(hint ImplInto) {}

func (r *SourceDiagnostic) SpannedHint(hint ImplInto, span Span) {}

func (r *SourceDiagnostic) WithHint(hint ImplInto) SourceDiagnostic { panic("unimplemented") }

func (r *SourceDiagnostic) WithSpannedHint(hint ImplInto, span Span) SourceDiagnostic { panic("unimplemented") }

func (r *SourceDiagnostic) WithHints(hints ImplIntoIterator) SourceDiagnostic { panic("unimplemented") }

func (r *SourceDiagnostic) WithTracepoint(tracepoint Tracepoint, span Span) SourceDiagnostic { panic("unimplemented") }

func (r Warned) Map(f interface{}) Warned { panic("unimplemented") }
