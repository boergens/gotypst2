package library


type DataSource interface { isDataSource() }

type DataSourcePath struct { V PathOrStr }
type DataSourceBytes struct { V Bytes }

func (DataSourcePath) isDataSource() {}
func (DataSourceBytes) isDataSource() {}

type Load interface {
	Load(world Tracked) (Output, error)
}

type Loaded struct {
	Source Spanned
	Data Bytes
}

type LoadSource interface { isLoadSource() }

type LoadSourcePath struct { V FileId }
type LoadSourceBytes struct{}

func (LoadSourcePath) isLoadSource() {}
func (LoadSourceBytes) isLoadSource() {}

type Readable interface { isReadable() }

type ReadableStr struct { V Str }
type ReadableBytes struct { V Bytes }

func (ReadableStr) isReadable() {}
func (ReadableBytes) isReadable() {}

type Spanned struct{}

type SpannedDataSource struct{}

func (r Loaded) New(source Spanned, bytes Bytes) Loaded { panic("unimplemented") }

func (r Spanned) Load(world Tracked) (Output, error) { panic("unimplemented") }

func (r SpannedDataSource) Load(world Tracked) (Output, error) { panic("unimplemented") }
