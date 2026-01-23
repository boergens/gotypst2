package pdf


type AttachElem struct {
	Path PathOrStr
	Data Bytes
	Relationship Settable
	MimeType Settable
	Description Settable
}

type AttachedFileRelationship int

const (
	AttachedFileRelationshipSource AttachedFileRelationship = iota
	AttachedFileRelationshipData
	AttachedFileRelationshipAlternative
	AttachedFileRelationshipSupplement
)

func (r AttachElem) New(path PathOrStr, data Bytes) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithRelationship(relationship *AttachedFileRelationship) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithMimeType(mimeType *string) AttachElem { panic("unimplemented") }

func (r *AttachElem) WithDescription(description *string) AttachElem { panic("unimplemented") }
