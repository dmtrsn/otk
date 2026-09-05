package domain

import "errors"

var (
	ErrNotFound          = errors.New("объект не найден")
	ErrConflict          = errors.New("объект уже существует")
	ErrUnauthorized      = errors.New("неверный логин или пароль")
	ErrForbidden         = errors.New("недостаточно прав")
	ErrValidation        = errors.New("проверьте заполнение полей")
	ErrExternalService   = errors.New("внешний сервис временно недоступен")
	ErrPaymentState      = errors.New("операция недоступна для текущего статуса платежа")
	ErrInvalidCardNumber = errors.New("проверьте номер транспортной карты")
)

type FieldError struct {
	Field   string
	Message string
}

type ValidationErrors []FieldError

func (e ValidationErrors) Error() string {
	return ErrValidation.Error()
}

func (e ValidationErrors) Is(target error) bool {
	return target == ErrValidation
}

func (e ValidationErrors) ByField() map[string]string {
	result := make(map[string]string, len(e))
	for _, item := range e {
		result[item.Field] = item.Message
	}
	return result
}
