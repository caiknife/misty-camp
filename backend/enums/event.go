package enums

type Event string

const (
	Download Event = "download"
	Errors   Event = "errors"
)

func (e Event) String() string {
	return string(e)
}

var AllEvents = []struct {
	Value  Event
	TSName string
}{
	{Download, "Download"},
	{Errors, "Errors"},
}
