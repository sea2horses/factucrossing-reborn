package mail

import (
	"fmt"
	"strings"
)

type EncryptionType uint8

const (
	SSL EncryptionType = iota
	TLS
)

func Parse(s string) (EncryptionType, error) {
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
	SmtpHost       string
	SmtpPort       uint16
	SmtpEncrpytion EncryptionType
	SmtpUsername   string
	SmtpPassword   string
}
