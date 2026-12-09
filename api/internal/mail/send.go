package mail

import (
	"online-store-api/internal/logs"

	"github.com/k3a/html2text"
	gomail "gopkg.in/mail.v2"
)

type MailHandler struct {
	configuration *SMTPConfig
	dialer        *gomail.Dialer
}

type BodyType uint8

const (
	TEXT BodyType = iota
	HTML
)

func (bt BodyType) TypeString() string {
	switch bt {
	case TEXT:
		return "text/plain"
	case HTML:
		return "text/html"
	default:
		logs.Logger().Warn("mail body type not recognized, defaulting to plain text", "body_type", bt)
		return "text/plain"
	}
}

type MessageBody struct {
	Content string
	Type    BodyType
}

/* Method to make an automatic fallback on plain text for each message type */
func (mb MessageBody) Fallback() *MessageBody {
	switch mb.Type {
	case TEXT:
		return nil
	case HTML:
		return &MessageBody{
			Content: html2text.HTML2Text(mb.Content),
			Type:    TEXT,
		}
	default:
		return nil
	}
}

func NewHandler(config SMTPConfig) *MailHandler {
	return &MailHandler{
		configuration: &config,
		dialer:        gomail.NewDialer(config.Host, int(config.Port), config.Username, config.Password),
	}
}

func (mh *MailHandler) SendMessage(recipient string, subject string, body MessageBody) error {
	/* compose message */
	message := gomail.NewMessage()

	message.SetHeader("From", mh.configuration.Username)
	message.SetHeader("To", recipient)
	message.SetHeader("Subject", subject)

	message.SetBody(body.Type.TypeString(), body.Content)

	fallback := body.Fallback()
	if fallback != nil {
		message.AddAlternative(fallback.Type.TypeString(), fallback.Content)
	}

	logs.Logger().Debug("sending email message", "recipient", recipient, "body", body)

	/* Send it! */
	var err error
	if err = mh.dialer.DialAndSend(message); err != nil {
		logs.Logger().Error("error sending email message", "error", err)
	}
	return err
}
