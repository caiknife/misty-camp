package types

import (
	"time"

	"github.com/caiknife/mp3lister/lib/fjson"
)

type Message struct {
	Title   string    `json:"title"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

func (m *Message) String() string {
	toString, _ := fjson.MarshalToString(m)
	return toString
}

func NewMessage(title, message string) *Message {
	return &Message{
		Time:    time.Now(),
		Title:   title,
		Message: message,
	}
}
