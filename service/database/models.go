package database

import (
	"time"
)

// translation of the components/schemas into Go structs
// ---- User Model ----
type User struct {
	UserId   string `json:"id"`
	Name     string `json:"name"`
	PhotoUrl string `json:"photoUrl"`
}

// ---- Group Model ----
type Group struct {
	GroupId   string    `json:"id"` //
	Name      string    `json:"name"`
	PhotoUrl  string    `json:"photoUrl"`
	Members   []User    `json:"members"`
	CreatedAt time.Time `json:"createdAt"`
	CreatedBy User      `json:"createdBy"`
}

// ---- Conversation Summary Model ----
type ConversationSummary struct {
	ConversationId string    `json:"id"`
	Kind           string    `json:"kind"`
	Title          string    `json:"title"`
	PhotoUrl       string    `json:"photoUrl"`
	LastMessageAt  time.Time `json:"lastMessageAt"`
	LastSnippet    string    `json:"lastSnippet"`
	UnreadCount    int       `json:"unreadCount"`
}

// ---- Mesage Model ----
type Message struct {
	MessageId      string    `json:"id"`
	ConversationId string    `json:"conversationId"`
	SenderId       string    `json:"senderId"`
	SenderName     string    `json:"senderName"`
	SentAt         time.Time `json:"sentAt"`
	Kind           string    `json:"kind"`

	Text     string `json:"text,omitempty"` // if empty, it will not appera in the JSON
	MediaUrl string `json:"mediaUrl,omitempty"`

	ReplyTo       string `json:"replyToMessageId,omitempty"`
	ForwardedFrom string `json:"forwardedFromMessageId,omitempty"`

	Status    string     `json:"status"`
	Reactions []Reaction `json:"reactions"`
}

// ---- Reaction Model ----
type Reaction struct {
	ReactionId string    `json:"id"`
	MessageId  string    `json:"messageId"`
	UserId     string    `json:"userId"`
	UserName   string    `json:"userName"`
	Emoji      string    `json:"emoji"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Request body for POST /session
type LoginRequest struct {
	Name string `json:"name"`
}

// Request body for POST /conversations/.../messages
type SendMessageRequest struct {
	Kind             string `json:"kind"`
	Text             string `json:"text"`
	ReplyToMessageID string `json:"replyToMessageId,omitempty"`
}

// Request body for POST /messages/.../forward
type ForwardMessageRequest struct {
	TargetConversationID string `json:"targetConversationId"`
}

// Request body for POST /messages/.../reactions
type ReactionRequest struct {
	Emoji string `json:"emoji"`
}

// Request body for PUT /groups/.../name
type SetGroupNameRequest struct {
	Name string `json:"name"`
}
