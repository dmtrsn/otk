package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/ports"
)

type Log struct {
	logger *slog.Logger
}

func NewLog(logger *slog.Logger) *Log {
	return &Log{logger: logger}
}

func (l *Log) Send(_ context.Context, message ports.Message) error {
	l.logger.Info("email",
		"to", message.To,
		"subject", message.Subject,
		"text", message.Text,
	)
	return nil
}

type SMTP struct {
	host     string
	port     int
	username string
	password string
	from     mail.Address
	timeout  time.Duration
}

func NewSMTP(host string, port int, username, password, from string) (*SMTP, error) {
	address, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("MAIL_FROM: %w", err)
	}
	return &SMTP{
		host: host, port: port, username: username, password: password,
		from: *address, timeout: 10 * time.Second,
	}, nil
}

func (s *SMTP) Send(ctx context.Context, message ports.Message) error {
	recipient, err := mail.ParseAddress(message.To)
	if err != nil {
		return fmt.Errorf("получатель письма: %w", err)
	}
	payload, err := buildMessage(s.from, *recipient, message)
	if err != nil {
		return err
	}

	address := net.JoinHostPort(s.host, fmt.Sprint(s.port))
	connection, err := (&net.Dialer{Timeout: s.timeout}).DialContext(ctx, "tcp", address)
	if err != nil {
		return fmt.Errorf("SMTP подключение: %w", err)
	}
	defer connection.Close()

	client, err := smtp.NewClient(connection, s.host)
	if err != nil {
		return fmt.Errorf("SMTP клиент: %w", err)
	}
	defer client.Close()

	ok, _ := client.Extension("STARTTLS")
	if !ok {
		return fmt.Errorf("SMTP сервер не поддерживает обязательный STARTTLS")
	}
	if err := client.StartTLS(&tls.Config{
		ServerName: s.host,
		MinVersion: tls.VersionTLS12,
	}); err != nil {
		return fmt.Errorf("SMTP TLS: %w", err)
	}
	if s.username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.username, s.password, s.host)); err != nil {
			return fmt.Errorf("SMTP авторизация: %w", err)
		}
	}
	if err := client.Mail(s.from.Address); err != nil {
		return fmt.Errorf("SMTP отправитель: %w", err)
	}
	if err := client.Rcpt(recipient.Address); err != nil {
		return fmt.Errorf("SMTP получатель: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA: %w", err)
	}
	if _, err := io.Copy(writer, bytes.NewReader(payload)); err != nil {
		_ = writer.Close()
		return fmt.Errorf("SMTP тело письма: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("SMTP завершение письма: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("SMTP завершение сессии: %w", err)
	}
	return nil
}

func buildMessage(from, to mail.Address, message ports.Message) ([]byte, error) {
	if strings.ContainsAny(message.Subject, "\r\n") {
		return nil, fmt.Errorf("некорректная тема письма")
	}
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return nil, fmt.Errorf("граница MIME: %w", err)
	}
	boundary := "otk-" + hex.EncodeToString(random)

	var output bytes.Buffer
	fmt.Fprintf(&output, "From: %s\r\n", from.String())
	fmt.Fprintf(&output, "To: %s\r\n", to.String())
	fmt.Fprintf(&output, "Subject: %s\r\n", mime.QEncoding.Encode("UTF-8", message.Subject))
	fmt.Fprint(&output, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&output, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", boundary)

	fmt.Fprintf(&output, "--%s\r\n", boundary)
	fmt.Fprint(&output, "Content-Type: text/plain; charset=UTF-8\r\n")
	fmt.Fprint(&output, "Content-Transfer-Encoding: 8bit\r\n\r\n")
	fmt.Fprint(&output, normalizeNewlines(message.Text))
	fmt.Fprint(&output, "\r\n")

	if message.HTML != "" {
		fmt.Fprintf(&output, "--%s\r\n", boundary)
		fmt.Fprint(&output, "Content-Type: text/html; charset=UTF-8\r\n")
		fmt.Fprint(&output, "Content-Transfer-Encoding: 8bit\r\n\r\n")
		fmt.Fprint(&output, normalizeNewlines(message.HTML))
		fmt.Fprint(&output, "\r\n")
	}
	fmt.Fprintf(&output, "--%s--\r\n", boundary)
	return output.Bytes(), nil
}

func normalizeNewlines(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	return strings.ReplaceAll(value, "\n", "\r\n")
}
