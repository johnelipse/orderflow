package tenants

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	defaultCurrency = "UGX"
	defaultTimezone = "Africa/Kampala"
)

func normalizeCurrency(raw string) (string, error) {
	currency := strings.ToUpper(strings.TrimSpace(raw))
	if currency == "" {
		return "", errors.New("currency is required")
	}
	if len(currency) != 3 {
		return "", errors.New("currency must be a 3-letter ISO code")
	}
	for _, char := range currency {
		if char < 'A' || char > 'Z' {
			return "", errors.New("currency must be a 3-letter ISO code")
		}
	}
	return currency, nil
}

func normalizeTimezone(raw string) (string, error) {
	timezone := strings.TrimSpace(raw)
	if timezone == "" {
		return "", errors.New("timezone is required")
	}
	if len(timezone) > 64 {
		return "", errors.New("timezone is too long")
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return "", fmt.Errorf("invalid timezone: %w", err)
	}
	return timezone, nil
}
