package model

type Bookmark struct {
	Base
	CodeInt     int64   `gorm:"type:bigint;uniqueIndex:uq_bookmarks_code_int;not null;autoIncrement;column:code_int" json:"-"`
	Code        *string `gorm:"type:varchar(16);uniqueIndex:uq_bookmarks_code;column:code" json:"code"`
	URL         string  `gorm:"type:text;not null;uniqueIndex:uq_bookmarks_user_id_url;column:url" json:"url"`
	Description string  `gorm:"type:varchar(255);not null;column:description" json:"description"`
	UserID      string  `gorm:"type:uuid;not null;index:idx_bookmarks_user_id;uniqueIndex:uq_bookmarks_user_id_url;column:user_id" json:"user_id"`
}
