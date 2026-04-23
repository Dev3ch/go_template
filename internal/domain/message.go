package domain

import (
	"encoding/json"
	"time"
)

// MessageType representa el tipo de mensaje WebSocket.
type MessageType string

const (
	MessageTypeText        MessageType = "text"
	MessageTypeNotification MessageType = "notification"
	MessageTypeSystem      MessageType = "system"
)

// Message es la entidad central del servicio — representa un mensaje en tiempo real.
// Esta capa no tiene dependencias externas: no importa HTTP, Redis ni DB.
type Message struct {
	ID        string      `json:"id"`
	Type      MessageType `json:"type"`
	UserID    string      `json:"userId"`
	RoomID    string      `json:"roomId,omitempty"`
	Payload   any         `json:"payload"`
	CreatedAt time.Time   `json:"createdAt"`
}

// Encode serializa el mensaje a JSON para enviarlo por WebSocket o Redis Pub/Sub.
func (m *Message) Encode() ([]byte, error) {
	return json.Marshal(m)
}

// DecodeMessage deserializa bytes JSON a una entidad Message.
func DecodeMessage(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
