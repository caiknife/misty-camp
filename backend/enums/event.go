package enums

type Event string

const (
	TaskStart    Event = "task-start"
	TaskFinish   Event = "task-finish"
	FileDownload Event = "file-download"
)

func (e Event) String() string {
	return string(e)
}

var AllEvents = []struct {
	Value  Event
	TSName string
}{
	{TaskStart, "TaskStart"},
	{TaskFinish, "TaskFinish"},
	{FileDownload, "FileDownload"},
}
