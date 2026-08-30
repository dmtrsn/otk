package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Account struct {
	cards        ports.CardRepository
	payments     ports.PaymentRepository
	cipher       ports.CardCipher
	transport    ports.TransportGateway
	gateway      ports.PaymentGateway
	mailer       ports.Mailer
	audit        ports.AuditRepository
	clock        ports.Clock
	publicURL    string
	providerName string
}

type AddCardInput struct {
	Number string
	Name   string
	City   string
}

func NewAccount(
	cards ports.CardRepository,
	payments ports.PaymentRepository,
	cipher ports.CardCipher,
	transport ports.TransportGateway,
	gateway ports.PaymentGateway,
	mailer ports.Mailer,
	audit ports.AuditRepository,
	clock ports.Clock,
	publicURL, providerName string,
) *Account {
	return &Account{
		cards: cards, payments: payments, cipher: cipher, transport: transport,
		gateway: gateway, mailer: mailer, audit: audit, clock: clock,
		publicURL: strings.TrimRight(publicURL, "/"), providerName: providerName,
	}
}

func (a *Account) Overview(ctx context.Context, user domain.User) (domain.AccountOverview, error) {
	cards, err := a.cards.CardsByUser(ctx, user.ID)
	if err != nil {
		return domain.AccountOverview{}, err
	}
	trips := make(map[string][]domain.Trip, len(cards))
	now := a.clock.Now()
	for index := range cards {
		number, err := a.cipher.Decrypt(cards[index].EncryptedNumber)
		if err != nil {
			continue
		}
		snapshot, err := a.transport.CardSnapshot(ctx, number, now.AddDate(0, -1, 0), now)
		if err != nil {
			continue
		}
		cards[index].BalanceKopeks = snapshot.BalanceKopeks
		cards[index].LastSyncedAt = now
		trips[cards[index].ID] = snapshot.Trips
		_ = a.cards.UpdateCardSnapshot(ctx, cards[index].ID, snapshot.BalanceKopeks, now)
	}
	payments, err := a.payments.PaymentsByUser(ctx, user.ID, 30)
	if err != nil {
		return domain.AccountOverview{}, err
	}
	return domain.AccountOverview{Cards: cards, Trips: trips, Payments: payments}, nil
}

func (a *Account) AddCard(
	ctx context.Context,
	user domain.User,
	input AddCardInput,
	ip string,
) (domain.TransportCard, error) {
	number, err := normalizeCardNumber(input.Number)
	if err != nil {
		return domain.TransportCard{}, domain.ValidationErrors{{Field: "number", Message: err.Error()}}
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		name = "Моя карта"
	}
	if len([]rune(name)) > 120 {
		return domain.TransportCard{}, domain.ValidationErrors{{Field: "name", Message: "Не более 120 символов"}}
	}
	city := strings.TrimSpace(input.City)
	if city == "" {
		city = "Самара"
	}
	if err := a.transport.ValidateCard(ctx, number); err != nil {
		if errors.Is(err, domain.ErrInvalidCardNumber) {
			return domain.TransportCard{}, domain.ValidationErrors{{Field: "number", Message: err.Error()}}
		}
		return domain.TransportCard{}, err
	}
	encrypted, err := a.cipher.Encrypt(number)
	if err != nil {
		return domain.TransportCard{}, err
	}
	now := a.clock.Now()
	snapshot, err := a.transport.CardSnapshot(ctx, number, now.AddDate(0, -1, 0), now)
	if err != nil {
		return domain.TransportCard{}, err
	}
	card, err := a.cards.CreateCard(ctx, domain.TransportCard{
		UserID: user.ID, EncryptedNumber: encrypted,
		NumberFingerprint: a.cipher.Fingerprint(number),
		MaskedNumber:      maskCardNumber(number), Name: name, City: city,
		BalanceKopeks: snapshot.BalanceKopeks, LastSyncedAt: now,
	})
	if errors.Is(err, domain.ErrConflict) {
		return domain.TransportCard{}, domain.ValidationErrors{{Field: "number", Message: "Эта карта уже добавлена"}}
	}
	if err != nil {
		return domain.TransportCard{}, err
	}
	a.writeAudit(ctx, user.ID, "create", "transport_card", card.ID, ip, nil)
	return card, nil
}

func (a *Account) DeleteCard(
	ctx context.Context,
	user domain.User,
	cardID, ip string,
) error {
	if err := a.cards.DeleteCard(ctx, cardID, user.ID); err != nil {
		return err
	}
	a.writeAudit(ctx, user.ID, "delete", "transport_card", cardID, ip, nil)
	return nil
}

func (a *Account) StartTopUp(
	ctx context.Context,
	user domain.User,
	cardID string,
	amountKopeks int64,
	ip string,
) (domain.Payment, error) {
	if amountKopeks < 1000 || amountKopeks > 1_500_000 {
		return domain.Payment{}, domain.ValidationErrors{{
			Field: "amount", Message: "Сумма должна быть от 10 до 15 000 рублей",
		}}
	}
	card, err := a.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.Payment{}, err
	}
	if card.UserID != user.ID {
		return domain.Payment{}, domain.ErrForbidden
	}
	payment, err := a.payments.CreatePayment(ctx, domain.Payment{
		UserID: user.ID, CardID: card.ID, AmountKopeks: amountKopeks,
		Status: domain.PaymentPending, Provider: a.providerName,
	})
	if err != nil {
		return domain.Payment{}, err
	}

	result, err := a.gateway.CreatePayment(ctx, ports.PaymentRequest{
		OrderID: payment.ID, AmountKopeks: amountKopeks,
		Description: fmt.Sprintf("Пополнение транспортной карты %s", card.MaskedNumber),
		ReturnURL:   a.publicURL + "/account/payments/" + payment.ID + "/return",
		FailURL:     a.publicURL + "/account?payment=failed",
		ClientEmail: user.Email,
	})
	if err != nil {
		_ = a.payments.SetPaymentStatus(ctx, payment.ID, domain.PaymentFailed, "Не удалось создать платёж", nil)
		return domain.Payment{}, err
	}
	if err := a.payments.SetPaymentProvider(ctx, payment.ID, result.ProviderID, result.PaymentURL); err != nil {
		return domain.Payment{}, err
	}
	payment.ProviderPaymentID = result.ProviderID
	payment.PaymentURL = result.PaymentURL
	a.writeAudit(ctx, user.ID, "create", "payment", payment.ID, ip, map[string]string{
		"amount_kopeks": fmt.Sprint(amountKopeks),
	})
	return payment, nil
}

func (a *Account) ConfirmPayment(
	ctx context.Context,
	user domain.User,
	paymentID, ip string,
) (domain.Payment, error) {
	payment, err := a.payments.PaymentByID(ctx, paymentID)
	if err != nil {
		return domain.Payment{}, err
	}
	if payment.UserID != user.ID {
		return domain.Payment{}, domain.ErrForbidden
	}
	if payment.Status == domain.PaymentPaid {
		return payment, nil
	}
	if payment.Status != domain.PaymentPending {
		return domain.Payment{}, domain.ErrPaymentState
	}

	status, err := a.gateway.PaymentStatus(ctx, payment.ProviderPaymentID)
	if err != nil {
		return domain.Payment{}, err
	}
	if status != domain.PaymentPaid {
		if status == domain.PaymentFailed || status == domain.PaymentCancelled {
			_ = a.payments.SetPaymentStatus(ctx, payment.ID, status, "Платёж не завершён", nil)
		}
		payment.Status = status
		return payment, nil
	}

	card, err := a.cards.CardByID(ctx, payment.CardID)
	if err != nil {
		return domain.Payment{}, err
	}
	number, err := a.cipher.Decrypt(card.EncryptedNumber)
	if err != nil {
		return domain.Payment{}, err
	}
	if err := a.transport.ApplyTopUp(ctx, number, payment.AmountKopeks, payment.ID); err != nil {
		return domain.Payment{}, err
	}
	now := a.clock.Now()
	if err := a.payments.SetPaymentStatus(ctx, payment.ID, domain.PaymentPaid, "", &now); err != nil {
		return domain.Payment{}, err
	}
	payment.Status = domain.PaymentPaid
	payment.PaidAt = &now
	_ = a.cards.UpdateCardSnapshot(ctx, card.ID, card.BalanceKopeks+payment.AmountKopeks, now)
	a.writeAudit(ctx, user.ID, "paid", "payment", payment.ID, ip, map[string]string{
		"amount_kopeks": fmt.Sprint(payment.AmountKopeks),
	})
	_ = a.mailer.Send(ctx, ports.Message{
		To:      user.Email,
		Subject: "Пополнение транспортной карты",
		Text:    fmt.Sprintf("Платёж на сумму %.2f ₽ выполнен. Идентификатор операции: %s.", float64(payment.AmountKopeks)/100, payment.ID),
		HTML:    fmt.Sprintf("<p>Платёж на сумму <strong>%.2f ₽</strong> выполнен.</p><p>Идентификатор операции: %s.</p>", float64(payment.AmountKopeks)/100, payment.ID),
	})
	return payment, nil
}

func (a *Account) writeAudit(
	ctx context.Context,
	actorID, action, entity, entityID, ip string,
	metadata map[string]string,
) {
	_ = a.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actorID, Action: action, Entity: entity, EntityID: entityID,
		Metadata: metadata, IP: ip, CreatedAt: a.clock.Now(),
	})
}

func normalizeCardNumber(value string) (string, error) {
	var result strings.Builder
	for _, char := range strings.TrimSpace(value) {
		switch {
		case char >= '0' && char <= '9':
			result.WriteRune(char)
		case unicode.IsSpace(char), char == '-':
			continue
		default:
			return "", errors.New("номер может содержать только цифры")
		}
	}
	number := result.String()
	if len(number) < 8 || len(number) > 24 {
		return "", errors.New("номер должен содержать от 8 до 24 цифр")
	}
	return number, nil
}

func maskCardNumber(number string) string {
	if len(number) <= 4 {
		return number
	}
	hidden := len(number) - 4
	groups := make([]string, 0, (hidden+3)/4+1)
	for hidden > 0 {
		size := min(4, hidden)
		groups = append(groups, strings.Repeat("•", size))
		hidden -= size
	}
	groups = append(groups, number[len(number)-4:])
	return strings.Join(groups, " ")
}

func PaymentAmount(rubles string) (int64, error) {
	value := strings.TrimSpace(strings.ReplaceAll(rubles, ",", "."))
	if value == "" || value == "." || strings.HasSuffix(value, ".") {
		return 0, errors.New("некорректная сумма")
	}
	var whole, fraction int64
	var separator rune
	for _, char := range value {
		if char == '.' {
			if separator != 0 {
				return 0, errors.New("некорректная сумма")
			}
			separator = char
			continue
		}
		if char < '0' || char > '9' {
			return 0, errors.New("некорректная сумма")
		}
		digit := int64(char - '0')
		if separator == 0 {
			whole = whole*10 + digit
			if whole > 1_000_000 {
				return 0, errors.New("слишком большая сумма")
			}
		} else {
			fraction = fraction*10 + digit
			if fraction > 99 {
				return 0, errors.New("не более двух знаков после запятой")
			}
		}
	}
	if separator != 0 {
		parts := strings.SplitN(value, ".", 2)
		if len(parts[1]) == 1 {
			fraction *= 10
		}
	}
	return whole*100 + fraction, nil
}
