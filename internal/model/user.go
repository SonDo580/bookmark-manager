package model

type User struct {
	Base
	Username    string `gorm:"type:varchar(100);uniqueIndex:uq_users_username;not null;column:username" json:"username"`
	Password    string `gorm:"type:text;not null;column:password" json:"-"`
	Email       string `gorm:"type:varchar(255);uniqueIndex:uq_users_email;not null;column:email" json:"email"`
	DisplayName string `gorm:"type:varchar(100);not null;column:display_name" json:"display_name"`
}
