package service

import (
	"context"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

func TestSupportSendsStaffNotificationToConfiguredRecipient(t *testing.T) {
	repository := &supportRepositoryFake{}
	mailer := &supportMailerFake{}
	support := NewSupport(
		repository, nil, mailer, supportAuditFake{}, supportClock{},
		"fallback@example.test", supportRecipientFake("configured@example.test"),
	)

	_, err := support.SendFeedback(context.Background(), FeedbackInput{
		Name: "Пассажир", Email: "passenger@example.test", Phone: "+7 900 000-00-00",
		Topic: "Транспортная карта", Message: "Пожалуйста, помогите с картой.",
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("SendFeedback() error = %v", err)
	}
	if len(mailer.messages) != 2 {
		t.Fatalf("sent messages = %d, want confirmation and staff notification", len(mailer.messages))
	}
	if mailer.messages[1].To != "configured@example.test" {
		t.Fatalf("staff recipient = %q, want configured address", mailer.messages[1].To)
	}
}

type supportRepositoryFake struct{ ports.SupportRepository }

func (*supportRepositoryFake) CreateFeedback(_ context.Context, feedback domain.Feedback) (domain.Feedback, error) {
	feedback.ID = "feedback-1"
	return feedback, nil
}

type supportMailerFake struct{ messages []ports.Message }

func (m *supportMailerFake) Send(_ context.Context, message ports.Message) error {
	m.messages = append(m.messages, message)
	return nil
}

type supportRecipientFake string

func (recipient supportRecipientFake) SupportRecipient(context.Context) string {
	return string(recipient)
}

type supportAuditFake struct{ ports.AuditRepository }

func (supportAuditFake) AppendAudit(context.Context, domain.AuditEntry) error { return nil }

type supportClock struct{}

func (supportClock) Now() time.Time {
	return time.Date(2026, time.September, 5, 12, 0, 0, 0, time.UTC)
}
