package models

import "time"

type Notification struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	UserID    string    `json:"userId" bson:"userId"`
	Type      string    `json:"type" bson:"type"`
	FromUser  string    `json:"fromUser" bson:"fromUser"`
	PostID    string    `json:"postId,omitempty" bson:"postId,omitempty"`
	Message   string    `json:"message" bson:"message"`
	Read      bool      `json:"read" bson:"read"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
}

type CreateNotificationRequest struct {
	UserID   string `json:"userId" binding:"required"`
	Type     string `json:"type" binding:"required"`
	FromUser string `json:"fromUser" binding:"required"`
	PostID   string `json:"postId"`
	Message  string `json:"message" binding:"required"`
}
