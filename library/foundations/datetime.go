package foundations


type Datetime interface { isDatetime() }

type DatetimeDate struct { V Date }
type DatetimeTime struct { V Time }
type DatetimeDatetime struct { V PrimitiveDateTime }

func (DatetimeDate) isDatetime() {}
func (DatetimeTime) isDatetime() {}
func (DatetimeDatetime) isDatetime() {}

type DisplayPattern struct {
	Field0 Str
	Field1 OwnedFormatItem
}
