package types

import (
	"encoding/json"
	"time"
)

type Message struct {
	Title   string    `json:"title"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

func (m *Message) String() string {
	data, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func NewMessage(title, message string) *Message {
	return &Message{
		Time:    time.Now(),
		Title:   title,
		Message: message,
	}
}
