package middleware

const (
	OK                  = 200
	BadRequest          = 400
	Unauthorized        = 401
	NotFound            = 404
	Conflict            = 409
	InternalServerError = 500
)

const CtxAdminID = "adminID"

const HSTSValue = "max-age=31536000; includeSubDomains"