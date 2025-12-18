package models

import "time"

type Post struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	UserID    string    `json:"userId" bson:"userId"`
	Username  string    `json:"username" bson:"username"`
	Text      string    `json:"text" bson:"text"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	Images    []string  `json:"images" bson:"images"`
	Likes     int       `json:"likes" bson:"likes"`
	Comments  []string  `json:"comments" bson:"comments"`
	IsCode    bool      `json:"isCode" bson:"isCode"`
	Language  string    `json:"language,omitempty" bson:"language,omitempty"`
}

type CreatePostRequest struct {
	UserID   string   `json:"userId" binding:"required"`
	Username string   `json:"username" binding:"required"`
	Text     string   `json:"text" binding:"required,max=500"`
	Images   []string `json:"images"`
	IsCode   bool     `json:"isCode"`
	Language string   `json:"language"`
}

type UpdatePostRequest struct {
	Text *string `json:"text" binding:"omitempty,max=500"`
}

type PostResponse struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
	Images    []string  `json:"images"`
	Likes     int       `json:"likes"`
	Comments  int       `json:"comments"`
	IsCode    bool      `json:"isCode"`
	Language  string    `json:"language,omitempty"`
}
