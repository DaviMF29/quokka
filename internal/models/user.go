package models

type User struct {
	ID         string   `json:"id" bson:"_id,omitempty"`
	Username   string   `json:"username" bson:"username"`
	Email      string   `json:"email" bson:"email"`
	Image      string   `json:"image" bson:"image"`
	Password   string   `json:"-" bson:"password"`
	Following  []string `json:"following" bson:"following"`
	Followers  []string `json:"followers" bson:"followers"`
	Favorites  []string `json:"favorites" bson:"favorites"`
	LikedPosts []string `json:"liked_posts" bson:"liked_posts"`
	Posts      []string `json:"posts" bson:"posts"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Image    string `json:"image"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token  string `json:"token"`
	UserID string `json:"userId"`
}

type UpdateUserRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Image    *string `json:"image"`
}
