package model

type Bookmark struct {
	Base
	Code        string `gorm:"type:varchar(10);uniqueIndex:uq_bookmarks_code;not null;column:code" json:"code"`
	URL         string `gorm:"type:text;not null;column:url" json:"url"`
	Description string `gorm:"type:varchar(255);not null;column:description" json:"description"`
	UserID      string `gorm:"type:uuid;not null;index:idx_bookmarks_user_id;column:user_id" json:"user_id"`
}
