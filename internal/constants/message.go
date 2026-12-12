package constants

const (
	MsgOK = "OK"

	MsgInvalidInput        = "Invalid Input"
	MsgTooManyRequests     = "Too Many Requests"
	MsgInternalServerError = "Internal Server Error"

	MsgURLNotFound                = "URL not found"
	MsgUsernameAlreadyExists      = "username already exists"
	MsgEmailAlreadyExists         = "email already exists"
	MsgInvalidToken               = "invalid token"
	MsgCannotExtractToken         = "cannot extract token"
	MsgUserNotFound               = "user not found"
	MsgWrongCredentials           = "wrong username or password"
	MsgLackAuthHeader             = "Authorization header required"
	MsgWrongAuthHeaderFormat      = "Authorization header format must be Bearer"
	MsgCodeAlreadyExists          = "code already exists"
	MsgDuplicateBookmarkURLByUser = "URL already bookmarked by current user"
	MsgBookmarkNotFound           = "bookmark not found"
)
