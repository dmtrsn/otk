package transport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Mock struct {
	mu      sync.RWMutex
	topUps  map[string]int64
	applied map[string]struct{}
	clock   ports.Clock
}

func NewMock(clock ports.Clock) *Mock {
	return &Mock{
		topUps:  make(map[string]int64),
		applied: make(map[string]struct{}),
		clock:   clock,
	}
}

func (m *Mock) ValidateCard(_ context.Context, number string) error {
	if len(number) < 8 || len(number) > 24 || strings.Trim(number, "0") == "" {
		return domain.ErrInvalidCardNumber
	}
	return nil
}

func (m *Mock) CardSnapshot(
	_ context.Context,
	number string,
	from, to time.Time,
) (ports.CardSnapshot, error) {
	if err := m.ValidateCard(context.Background(), number); err != nil {
		return ports.CardSnapshot{}, err
	}
	hash := sha256.Sum256([]byte(number))
	base := int64(binary.BigEndian.Uint32(hash[:4])%350000 + 5000)
	m.mu.RLock()
	balance := base + m.topUps[number]
	m.mu.RUnlock()

	routes := []string{"24", "41", "67", "Метро", "Трамвай 5"}
	vehicles := []string{"Автобус", "Троллейбус", "Автобус", "Метрополитен", "Трамвай"}
	trips := make([]domain.Trip, 0, 5)
	now := m.clock.Now()
	for index := 0; index < 5; index++ {
		occurred := now.Add(-time.Duration(index*37+12) * time.Hour)
		if occurred.Before(from) || occurred.After(to) {
			continue
		}
		trips = append(trips, domain.Trip{
			ID:    fmt.Sprintf("mock-%x-%d", hash[:4], index),
			Route: routes[index], Vehicle: vehicles[index],
			AmountKopeks: 4000, OccurredAt: occurred,
		})
	}
	return ports.CardSnapshot{BalanceKopeks: balance, Trips: trips}, nil
}

func (m *Mock) ApplyTopUp(
	_ context.Context,
	number string,
	amountKopeks int64,
	idempotencyKey string,
) error {
	if err := m.ValidateCard(context.Background(), number); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.applied[idempotencyKey]; ok {
		return nil
	}
	m.topUps[number] += amountKopeks
	m.applied[idempotencyKey] = struct{}{}
	return nil
}

func (m *Mock) FindReceipt(
	_ context.Context,
	ticketNumber, paymentID string,
) (domain.Receipt, error) {
	if ticketNumber == "" && paymentID == "" {
		return domain.Receipt{}, domain.ErrNotFound
	}
	identity := paymentID
	if identity == "" {
		identity = ticketNumber
	}
	hash := sha256.Sum256([]byte(identity))
	return domain.Receipt{
		Number:    fmt.Sprintf("ЧЕК-%X", hash[:4]),
		PaymentID: paymentID, TicketNumber: ticketNumber,
		AmountKopeks: int64(binary.BigEndian.Uint16(hash[4:6])%5000 + 3500),
		PaidAt:       m.clock.Now().Add(-2 * time.Hour),
		Description:  "Оплата проезда в общественном транспорте",
	}, nil
}

const soapNamespace = "urn:otk:transport:v1"

type SOAP struct {
	endpoint string
	username string
	password string
	client   *http.Client
}

func NewSOAP(endpoint, username, password string) *SOAP {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	return &SOAP{
		endpoint: endpoint, username: username, password: password,
		client: &http.Client{Timeout: 15 * time.Second, Transport: transport},
	}
}

func (s *SOAP) ValidateCard(ctx context.Context, number string) error {
	var response struct {
		Valid bool `xml:"Valid"`
	}
	if err := s.call(ctx, "ValidateCard", element("CardNumber", number), &response); err != nil {
		return err
	}
	if !response.Valid {
		return domain.ErrInvalidCardNumber
	}
	return nil
}

func (s *SOAP) CardSnapshot(
	ctx context.Context,
	number string,
	from, to time.Time,
) (ports.CardSnapshot, error) {
	body := element("CardNumber", number) +
		element("From", from.Format(time.RFC3339)) +
		element("To", to.Format(time.RFC3339))
	var response struct {
		BalanceKopeks int64 `xml:"BalanceKopeks"`
		Trips         []struct {
			ID           string    `xml:"ID"`
			Route        string    `xml:"Route"`
			Vehicle      string    `xml:"Vehicle"`
			AmountKopeks int64     `xml:"AmountKopeks"`
			OccurredAt   time.Time `xml:"OccurredAt"`
		} `xml:"Trips>Trip"`
	}
	if err := s.call(ctx, "GetCardSnapshot", body, &response); err != nil {
		return ports.CardSnapshot{}, err
	}
	snapshot := ports.CardSnapshot{BalanceKopeks: response.BalanceKopeks}
	for _, trip := range response.Trips {
		snapshot.Trips = append(snapshot.Trips, domain.Trip{
			ID: trip.ID, Route: trip.Route, Vehicle: trip.Vehicle,
			AmountKopeks: trip.AmountKopeks, OccurredAt: trip.OccurredAt,
		})
	}
	return snapshot, nil
}

func (s *SOAP) ApplyTopUp(
	ctx context.Context,
	number string,
	amountKopeks int64,
	idempotencyKey string,
) error {
	body := element("CardNumber", number) +
		element("AmountKopeks", fmt.Sprint(amountKopeks)) +
		element("IdempotencyKey", idempotencyKey)
	var response struct {
		Accepted bool `xml:"Accepted"`
	}
	if err := s.call(ctx, "ApplyTopUp", body, &response); err != nil {
		return err
	}
	if !response.Accepted {
		return fmt.Errorf("%w: пополнение отклонено транспортной системой", domain.ErrExternalService)
	}
	return nil
}

func (s *SOAP) FindReceipt(
	ctx context.Context,
	ticketNumber, paymentID string,
) (domain.Receipt, error) {
	body := element("TicketNumber", ticketNumber) + element("PaymentID", paymentID)
	var response struct {
		Found        bool      `xml:"Found"`
		Number       string    `xml:"Number"`
		PaymentID    string    `xml:"PaymentID"`
		TicketNumber string    `xml:"TicketNumber"`
		AmountKopeks int64     `xml:"AmountKopeks"`
		PaidAt       time.Time `xml:"PaidAt"`
		Description  string    `xml:"Description"`
		FiscalURL    string    `xml:"FiscalURL"`
	}
	if err := s.call(ctx, "FindReceipt", body, &response); err != nil {
		return domain.Receipt{}, err
	}
	if !response.Found {
		return domain.Receipt{}, domain.ErrNotFound
	}
	return domain.Receipt{
		Number: response.Number, PaymentID: response.PaymentID,
		TicketNumber: response.TicketNumber, AmountKopeks: response.AmountKopeks,
		PaidAt: response.PaidAt, Description: response.Description,
		FiscalURL: response.FiscalURL,
	}, nil
}

func (s *SOAP) call(ctx context.Context, operation, body string, target any) error {
	envelope := `<?xml version="1.0" encoding="UTF-8"?>` +
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:otk="` + soapNamespace + `">` +
		`<soapenv:Body><otk:` + operation + `>` + body + `</otk:` + operation + `></soapenv:Body></soapenv:Envelope>`
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, strings.NewReader(envelope))
	if err != nil {
		return fmt.Errorf("SOAP запрос: %w", err)
	}
	request.Header.Set("Content-Type", "text/xml; charset=utf-8")
	request.Header.Set("SOAPAction", soapNamespace+"/"+operation)
	if s.username != "" {
		request.SetBasicAuth(s.username, s.password)
	}
	response, err := s.client.Do(request)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: транспортная система недоступна", domain.ErrExternalService)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return fmt.Errorf("%w: чтение SOAP ответа", domain.ErrExternalService)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("%w: SOAP HTTP %d", domain.ErrExternalService, response.StatusCode)
	}

	var envelopeResponse struct {
		Body struct {
			Fault *struct {
				Code   string `xml:"faultcode"`
				Reason string `xml:"faultstring"`
			} `xml:"Fault"`
			Content []byte `xml:",innerxml"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal(payload, &envelopeResponse); err != nil {
		return fmt.Errorf("%w: некорректный SOAP XML", domain.ErrExternalService)
	}
	if envelopeResponse.Body.Fault != nil {
		return fmt.Errorf("%w: SOAP fault %s", domain.ErrExternalService, envelopeResponse.Body.Fault.Code)
	}
	if err := unmarshalFirstElement(envelopeResponse.Body.Content, target); err != nil {
		return fmt.Errorf("%w: структура SOAP ответа", domain.ErrExternalService)
	}
	return nil
}

func element(name, value string) string {
	var escaped bytes.Buffer
	_ = xml.EscapeText(&escaped, []byte(value))
	return "<otk:" + name + ">" + escaped.String() + "</otk:" + name + ">"
}

func unmarshalFirstElement(payload []byte, target any) error {
	decoder := xml.NewDecoder(bytes.NewReader(payload))
	for {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		if start, ok := token.(xml.StartElement); ok {
			return decoder.DecodeElement(target, &start)
		}
	}
}
