package mailer

import "embed"

const (
	FromName            = "SocialNetwork"
	maxRetries          = 3
	UserWelcomeTemplate = "user_invitation.tmpl"
)

//go:embed "templates"
var Fs embed.FS

type Client interface {
	Send(templateFile string, username string, email string, data any, isSandBox bool) (int, error)
}
