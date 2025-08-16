package server

func init() {
	registerMessageHandler("gChat", &GlobalChat{})
}

// GlobalChat manages the global chat functionality.
type GlobalChat struct {
	// Message is the text of the chat message.
	Message string `json:"message"`
}

// NewMessageObject implements the MessageHandler interface.
func (h *GlobalChat) NewMessageObject() any {
	return &GlobalChat{}
}

// HandleMessage implements the MessageHandler interface.
func (h *GlobalChat) HandleMessage(c *wsClient, v any) error {
	msg := v.(*GlobalChat)
	if len(msg.Message) < 1 {
		return nil
	}
	broadcast("gChat", msg)
	return nil
}
