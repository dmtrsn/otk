package payment

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Mock struct{}

func (Mock) CreatePayment(_ context.Context, request ports.PaymentRequest) (ports.PaymentResult, error) {
	separator := "?"
	if strings.Contains(request.ReturnURL, "?") {
		separator = "&"
	}
	return ports.PaymentResult{
		ProviderID: "mock-" + request.OrderID,
		PaymentURL: request.ReturnURL + separator + "mock=success",
	}, nil
}

func (Mock) PaymentStatus(_ context.Context, providerID string) (domain.PaymentStatus, error) {
	if !strings.HasPrefix(providerID, "mock-") {
		return domain.PaymentFailed, domain.ErrExternalService
	}
	return domain.PaymentPaid, nil
}

type Sber struct {
	baseURL  string
	username string
	password string
	client   *http.Client
}

func NewSber(baseURL, username, password string) *Sber {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	return &Sber{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		client: &http.Client{
			Timeout:   12 * time.Second,
			Transport: transport,
		},
	}
}

func (s *Sber) CreatePayment(ctx context.Context, request ports.PaymentRequest) (ports.PaymentResult, error) {
	jsonParams, _ := json.Marshal(map[string]string{"email": request.ClientEmail})
	values := url.Values{
		"userName":    {s.username},
		"password":    {s.password},
		"orderNumber": {request.OrderID},
		"amount":      {strconv.FormatInt(request.AmountKopeks, 10)},
		"returnUrl":   {request.ReturnURL},
		"failUrl":     {request.FailURL},
		"description": {request.Description},
		"jsonParams":  {string(jsonParams)},
	}
	var response struct {
		OrderID      string `json:"orderId"`
		FormURL      string `json:"formUrl"`
		ErrorCode    string `json:"errorCode"`
		ErrorMessage string `json:"errorMessage"`
	}
	if err := s.postForm(ctx, "/register.do", values, &response); err != nil {
		return ports.PaymentResult{}, err
	}
	if response.ErrorCode != "" && response.ErrorCode != "0" {
		return ports.PaymentResult{}, fmt.Errorf("%w: код платёжного шлюза %s", domain.ErrExternalService, response.ErrorCode)
	}
	if response.OrderID == "" || response.FormURL == "" {
		return ports.PaymentResult{}, fmt.Errorf("%w: неполный ответ платёжного шлюза", domain.ErrExternalService)
	}
	return ports.PaymentResult{ProviderID: response.OrderID, PaymentURL: response.FormURL}, nil
}

func (s *Sber) PaymentStatus(ctx context.Context, providerID string) (domain.PaymentStatus, error) {
	values := url.Values{
		"userName": {s.username},
		"password": {s.password},
		"orderId":  {providerID},
	}
	var response struct {
		OrderStatus  int    `json:"orderStatus"`
		ErrorCode    string `json:"errorCode"`
		ErrorMessage string `json:"errorMessage"`
	}
	if err := s.postForm(ctx, "/getOrderStatusExtended.do", values, &response); err != nil {
		return domain.PaymentPending, err
	}
	if response.ErrorCode != "" && response.ErrorCode != "0" {
		return domain.PaymentPending, fmt.Errorf("%w: код платёжного шлюза %s", domain.ErrExternalService, response.ErrorCode)
	}
	switch response.OrderStatus {
	case 2:
		return domain.PaymentPaid, nil
	case 3, 4, 6:
		return domain.PaymentCancelled, nil
	case 0, 1:
		return domain.PaymentPending, nil
	default:
		return domain.PaymentFailed, nil
	}
}

func (s *Sber) postForm(ctx context.Context, path string, values url.Values, target any) error {
	request, err := http.NewRequestWithContext(
		ctx, http.MethodPost, s.baseURL+path, strings.NewReader(values.Encode()),
	)
	if err != nil {
		return fmt.Errorf("запрос платёжного шлюза: %w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")

	response, err := s.client.Do(request)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: соединение с платёжным шлюзом", domain.ErrExternalService)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("%w: HTTP %d", domain.ErrExternalService, response.StatusCode)
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("%w: некорректный ответ платёжного шлюза", domain.ErrExternalService)
	}
	return nil
}
