package server

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// nowString returns time.Now as a UTC formatted string.
func nowString() string {
	return time.Now().UTC().Format("02 Jan 2006 15:04:05 GMT")
}

// GlobalChatMessage manages the global chat functionality.
type GlobalChatMessage struct {
	// Speaker is the name of the speaker.
	Speaker string `json:"speaker"`
	// Message is the text of the chat message.
	Message string `json:"message"`
	// Timestamp is the time the message was received by the server in UTC
	Timestamp string `json:"timestamp"`
}

// Tag implements the MessageHandler interface.
func (h *GlobalChatMessage) Tag() string {
	return "gChat"
}

// NewMessageObject implements the MessageHandler interface.
func (h *GlobalChatMessage) NewMessageObject() any {
	return &GlobalChatMessage{}
}

// HandleMessage implements the MessageHandler interface.
func (h *GlobalChatMessage) HandleMessage(c *wsClient, v any) error {
	msg := v.(*GlobalChatMessage)
	if len(msg.Message) < 1 {
		return nil
	}
	msg.Timestamp = nowString()
	msg.Speaker = c.r.Player.Name
	broadcast("gChat", msg)
	return nil
}

func init() {
	registerMessageHandler(&GlobalChatMessage{})
}

// RenameCharacterMessage forces the client to prompt the user for a new character
// name.
type RenameCharacterMessage struct {
	// Name is the new name for the character.
	Name string `json:"name"`
}

// Tag implements the MessageHandler interface.
func (h *RenameCharacterMessage) Tag() string {
	return "setName"
}

// NewMessageObject implements the MessageHandler interface.
func (h *RenameCharacterMessage) NewMessageObject() any {
	return &RenameCharacterMessage{}
}

// HandleMessage implements the MessageHandler interface.
func (h *RenameCharacterMessage) HandleMessage(c *wsClient, v any) error {
	msg := v.(*RenameCharacterMessage)
	msg.Name = strings.TrimSpace(msg.Name)
	if !characterNameRegExp.Match([]byte(msg.Name)) {
		c.send(&RenameCharacterMessage{})
		return nil
	}
	c.r.Player.Name = msg.Name
	c.send(&DisplayUIMessage{})
	return nil
}

// characterNameRegExp is a pre-compiled regular expression for validating
// character names.
var characterNameRegExp = regexp.MustCompile("[a-zA-Z ']{2,}")

func init() {
	registerMessageHandler(&RenameCharacterMessage{})
}

// DisplayUIMessage forces the client to close all modals and display the UI.
type DisplayUIMessage struct{}

// Tag implements the MessageHandler interface.
func (h *DisplayUIMessage) Tag() string {
	return "showUI"
}

// NewMessageObject implements the MessageHandler interface.
func (h *DisplayUIMessage) NewMessageObject() any {
	return &DisplayUIMessage{}
}

// HandleMessage implements the MessageHandler interface.
func (h *DisplayUIMessage) HandleMessage(c *wsClient, v any) error {
	return errors.New("showUI message sent by client")
}

func init() {
	registerMessageHandler(&DisplayUIMessage{})
}
