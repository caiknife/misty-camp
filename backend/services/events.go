package services

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/caiknife/misty-camp/backend/enums"
	"github.com/caiknife/misty-camp/backend/types"
)

// emit sends a download log message to every window. Wails v3 routes events
// through the application instead of the per-call context used by v2.
func emit(event enums.Event, title, msg string) {
	app := application.Get()
	if app == nil {
		return
	}
	app.Event.Emit(event.String(), types.NewMessage(title, msg).String())
}
