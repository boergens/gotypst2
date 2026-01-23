package pdf


type AttachElem struct {
	Path         PathOrStr
	Data         Bytes
	Relationship Settable
	MimeType     Settable
	Description  Settable
}

type AttachedFileRelationship int

const (
	AttachedFileRelationshipSource AttachedFileRelationship = iota
	AttachedFileRelationshipData
	AttachedFileRelationshipAlternative
	AttachedFileRelationshipSupplement
)

func (r AttachElem) New(path PathOrStr, data Bytes) AttachElem {
	return AttachElem{Path: path, Data: data}
}

func (r *AttachElem) WithRelationship(relationship *AttachedFileRelationship) AttachElem {
	r.Relationship = Settable{Value: relationship, IsSet: true}
	return *r
}

func (r *AttachElem) WithMimeType(mimeType *string) AttachElem {
	r.MimeType = Settable{Value: mimeType, IsSet: true}
	return *r
}

func (r *AttachElem) WithDescription(description *string) AttachElem {
	r.Description = Settable{Value: description, IsSet: true}
	return *r
}
