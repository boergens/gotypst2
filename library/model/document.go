package model

type DocumentElem struct{}

type Author struct {
	Field0 []string
}

type Keywords struct {
	Field0 []string
}

type DocumentInfo struct {
	Title       *string
	Author      []string
	Description *string
	Keywords    []string
	Date        Smart
	Locale      Smart
}

func (r DocumentElem) New() DocumentElem { panic("unimplemented") }

func (r DocumentInfo) Populate(styles Styles) {}

func (r DocumentInfo) PopulateLocale(styles Styles) {}
