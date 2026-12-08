package mail

import (
	"fmt"
	"online-store-api/internal/environment"
	"strings"
)

type EncryptionType uint8

const (
	SSL EncryptionType = iota
	TLS
)

func ParseEncryptionType(s string) (EncryptionType, error) {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "ssl":
		return SSL, nil
	case "tls":
		return TLS, nil
	default:
		return 0, fmt.Errorf("encryption type '%s' does not exist or is not supported", s)
	}
}

type SMTPConfig struct {
	Host       string
	Port       uint16
	Encryption EncryptionType
	Username   string
	Password   string
}

func (smtp *SMTPConfig) FromConfig(env *environment.EnvConfig) error {
	var err error
	smtp.Encryption, err = ParseEncryptionType(env.SmtpEncryption)
	if err != nil {
		return err
	}
	smtp.Host = env.SmtpHost
	smtp.Port = env.SmtpPort
	smtp.Username = env.SmtpUsername
	smtp.Password = env.SmtpPassword

	return nil
}
