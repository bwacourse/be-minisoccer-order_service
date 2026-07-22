package constants

type FieldStatusString string

const (
	AvailableStatus FieldStatusString = "available"
	BookedStatus    FieldStatusString = "settlement"
)

func (p FieldStatusString) String() string {
	return string(p)
}
