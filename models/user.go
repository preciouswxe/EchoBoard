package models

type User struct {
	UserID       int64  `db:"user_id"`
	Username     string `db:"username"`
	Password     string `db:"password"`
	Avatar       string `db:"avatar" json:"avatar"`
	Token        string // access_token
	RefreshToken string
}

type UserProfile struct {
	UserID   int64  `db:"user_id" json:"user_id,string"`
	Username string `db:"username" json:"username"`
	Avatar   string `db:"avatar" json:"avatar"`
	Bio      string `db:"bio" json:"bio"`
}