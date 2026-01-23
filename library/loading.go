package library

type DataSource int

type Load interface{}

type Loaded struct {
	Source Spanned
	Data   Bytes
}

type LoadSource int

type Readable int

type Spanned struct{}

type SpannedDataSource struct{}

func (r Loaded) New(source Spanned, bytes Bytes) Loaded { panic("unimplemented") }

func (r Readable) IntoBytes() Bytes { panic("unimplemented") }

func (r Readable) IntoSource() DataSource { panic("unimplemented") }

func (r Spanned) Load(world Tracked) SourceResult { panic("unimplemented") }

func (r SpannedDataSource) Load(world Tracked) SourceResult { panic("unimplemented") }
