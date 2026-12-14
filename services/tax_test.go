package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dgyurics/marketplace/types"
	"github.com/stretchr/testify/require"
)

func TestCalculateTaxStripeErrors(t *testing.T) {
	for _, tc := range []struct {
		status       int
		invalidInput bool
	}{
		{http.StatusBadRequest, true},
		{http.StatusUnauthorized, false},
		{http.StatusTooManyRequests, false},
		{http.StatusInternalServerError, false},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			defer server.Close()

			config := types.PaymentConfig{}
			config.Stripe.BaseURL = server.URL
			s := NewTaxService(server.Client(), nil, config)
			_, err := s.CalculateTax(context.Background(), "ref", types.Address{}, []types.OrderItem{{}})
			require.Error(t, err)
			require.Equal(t, tc.invalidInput, errors.Is(err, types.ErrInvalidInput))
		})
	}
}
