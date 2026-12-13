package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dgyurics/marketplace/services"
	"github.com/dgyurics/marketplace/types"
	"github.com/stretchr/testify/require"
)

type addressServiceStub struct {
	services.AddressService
	err error
}

func (s addressServiceStub) RemoveAddress(context.Context, string) error {
	return s.err
}

func TestRemoveAddressNotFound(t *testing.T) {
	h := &AddressRoutes{addressService: addressServiceStub{err: types.ErrNotFound}}
	req := httptest.NewRequest(http.MethodDelete, "/addresses/missing", nil)
	req.SetPathValue("id", "missing")
	w := httptest.NewRecorder()

	h.RemoveAddress(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)
}
