package service

import (
	"context"
	"fmt"
	"html"
	"net/mail"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Support struct {
	repository   ports.SupportRepository
	transport    ports.TransportGateway
	mailer       ports.Mailer
	audit        ports.AuditRepository
	clock        ports.Clock
	supportEmail string
	recipient    SupportRecipient
}

type SupportRecipient interface {
	SupportRecipient(context.Context) string
}

type FeedbackInput struct {
	Name    string
	Email   string
	Phone   string
	Topic   string
	Message string
}

func NewSupport(
	repository ports.SupportRepository,
	transport ports.TransportGateway,
	mailer ports.Mailer,
	audit ports.AuditRepository,
	clock ports.Clock,
	supportEmail string,
	recipients ...SupportRecipient,
) *Support {
	result := &Support{
		repository: repository, transport: transport, mailer: mailer,
		audit: audit, clock: clock, supportEmail: supportEmail,
	}
	if len(recipients) != 0 {
		result.recipient = recipients[0]
	}
	return result
}

func (s *Support) SendFeedback(
	ctx context.Context,
	input FeedbackInput,
	ip string,
) (domain.Feedback, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)
	input.Topic = strings.TrimSpace(input.Topic)
	input.Message = strings.TrimSpace(input.Message)

	var validation domain.ValidationErrors
	if input.Name == "" || len([]rune(input.Name)) > 160 {
		validation = append(validation, domain.FieldError{Field: "name", Message: "Введите имя до 160 символов"})
	}
	address, err := mail.ParseAddress(input.Email)
	if err != nil || !strings.EqualFold(address.Address, input.Email) {
		validation = append(validation, domain.FieldError{Field: "email", Message: "Введите корректный адрес"})
	}
	if input.Topic == "" || len([]rune(input.Topic)) > 200 {
		validation = append(validation, domain.FieldError{Field: "topic", Message: "Укажите тему обращения"})
	}
	if len([]rune(input.Message)) < 10 || len([]rune(input.Message)) > 5000 {
		validation = append(validation, domain.FieldError{Field: "message", Message: "От 10 до 5000 символов"})
	}
	if len(validation) > 0 {
		return domain.Feedback{}, validation
	}

	feedback, err := s.repository.CreateFeedback(ctx, domain.Feedback{
		Name: input.Name, Email: input.Email, Phone: input.Phone,
		Topic: input.Topic, Message: input.Message, Status: domain.FeedbackNew,
	})
	if err != nil {
		return domain.Feedback{}, err
	}
	_ = s.mailer.Send(ctx, ports.Message{
		To:      input.Email,
		Subject: "Обращение принято — ОТК",
		Text:    fmt.Sprintf("Обращение №%s принято. Мы ответим на адрес %s.", feedback.ID, input.Email),
		HTML:    fmt.Sprintf("<p>Обращение <strong>№%s</strong> принято.</p><p>Мы ответим на адрес %s.</p>", feedback.ID, input.Email),
	})
	recipient := s.supportEmail
	if s.recipient != nil {
		recipient = s.recipient.SupportRecipient(ctx)
	}
	_ = s.mailer.Send(ctx, ports.Message{
		To:      recipient,
		Subject: "Новое обращение: " + input.Topic,
		Text:    fmt.Sprintf("От: %s <%s>\nТелефон: %s\n\n%s", input.Name, input.Email, input.Phone, input.Message),
		HTML: fmt.Sprintf(
			"<p><strong>От:</strong> %s &lt;%s&gt;<br><strong>Телефон:</strong> %s</p><p>%s</p>",
			html.EscapeString(input.Name), html.EscapeString(input.Email),
			html.EscapeString(input.Phone), html.EscapeString(input.Message),
		),
	})
	_ = s.audit.AppendAudit(ctx, domain.AuditEntry{
		Action: "create", Entity: "feedback", EntityID: feedback.ID,
		IP: ip, CreatedAt: s.clock.Now(),
	})
	return feedback, nil
}

func (s *Support) FindReceipt(
	ctx context.Context,
	ticketNumber, paymentID string,
) (domain.Receipt, error) {
	ticketNumber = strings.TrimSpace(ticketNumber)
	paymentID = strings.TrimSpace(paymentID)
	if ticketNumber == "" && paymentID == "" {
		return domain.Receipt{}, domain.ValidationErrors{
			{Field: "ticket_number", Message: "Укажите номер билета или платежа"},
			{Field: "payment_id", Message: "Укажите номер билета или платежа"},
		}
	}
	if len(ticketNumber) > 100 || len(paymentID) > 160 {
		return domain.Receipt{}, domain.ErrValidation
	}
	return s.transport.FindReceipt(ctx, ticketNumber, paymentID)
}
