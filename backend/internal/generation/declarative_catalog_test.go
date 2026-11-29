package generation

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"

	"luckytv/backend/internal/kernel"
	"luckytv/backend/internal/outbound"
	"luckytv/backend/internal/protocol"
)

type catalogTimeoutError struct{}

func (catalogTimeoutError) Error() string   { return "catalog timeout" }
func (catalogTimeoutError) Timeout() bool   { return true }
func (catalogTimeoutError) Temporary() bool { return true }

var _ net.Error = catalogTimeoutError{}

func TestMapDeclarativeCatalogError(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		reason kernel.ErrorReason
		status int
	}{
		{name: "unauthorized", err: HTTPError{StatusCode: http.StatusUnauthorized}, reason: "catalog_auth_failed", status: http.StatusBadGateway},
		{name: "forbidden", err: HTTPError{StatusCode: http.StatusForbidden}, reason: "catalog_auth_failed", status: http.StatusBadGateway},
		{name: "not found", err: HTTPError{StatusCode: http.StatusNotFound}, reason: "catalog_unsupported", status: http.StatusBadGateway},
		{name: "method not allowed", err: HTTPError{StatusCode: http.StatusMethodNotAllowed}, reason: "catalog_unsupported", status: http.StatusBadGateway},
		{name: "not implemented", err: HTTPError{StatusCode: http.StatusNotImplemented}, reason: "catalog_unsupported", status: http.StatusBadGateway},
		{name: "rate limited", err: HTTPError{StatusCode: http.StatusTooManyRequests}, reason: "catalog_rate_limited", status: http.StatusBadGateway},
		{name: "deadline", err: context.DeadlineExceeded, reason: "catalog_timeout", status: http.StatusGatewayTimeout},
		{name: "network timeout", err: catalogTimeoutError{}, reason: "catalog_timeout", status: http.StatusGatewayTimeout},
		{name: "preparation", err: RequestPreparationError{Cause: errors.New("invalid address")}, reason: "catalog_address_invalid", status: http.StatusBadRequest},
		{name: "blocked address", err: outbound.BadAuthRequest("外部服务地址无效"), reason: "catalog_address_invalid", status: http.StatusBadRequest},
		{name: "network", err: errors.New("connection refused"), reason: "catalog_network_failed", status: http.StatusBadGateway},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := MapDeclarativeCatalogError(test.err)
			var appErr *kernel.AppError
			if !errors.As(got, &appErr) || appErr.Reason != test.reason || appErr.Status != test.status {
				t.Fatalf("error = %#v, want reason=%q status=%d", got, test.reason, test.status)
			}
		})
	}
}

func TestMapDeclarativeCatalogErrorKeepsAppError(t *testing.T) {
	want := kernel.BadAuthRequest("请先登录")
	got := MapDeclarativeCatalogError(want)
	if got != want {
		t.Fatalf("error = %#v, want the original AppError", got)
	}
}

type brokenCatalogAdapter struct{ buildErr error }

func (brokenCatalogAdapter) Metadata() protocol.Metadata {
	return protocol.Metadata{ID: "broken", Categories: []protocol.Capability{protocol.CapabilityText}}
}
func (brokenCatalogAdapter) ModelCatalogAvailable() bool { return true }
func (a brokenCatalogAdapter) BuildModelCatalog(context.Context) (protocol.RequestSpec, error) {
	return protocol.RequestSpec{}, a.buildErr
}
func (brokenCatalogAdapter) ParseModelCatalog(context.Context, []byte) ([]protocol.CatalogModel, error) {
	return nil, nil
}

func TestListDeclarativeProviderModelsClassifiesManifestAndAddressErrors(t *testing.T) {
	t.Run("manifest build failure", func(t *testing.T) {
		_, err := ListDeclarativeProviderModels(context.Background(), ChannelModelsRequest{BaseURL: "http://127.0.0.1:11434"}, brokenCatalogAdapter{buildErr: errors.New("bad template")})
		var appErr *kernel.AppError
		if !errors.As(err, &appErr) || appErr.Reason != "catalog_config_invalid" || appErr.Status != http.StatusBadGateway {
			t.Fatalf("error = %#v, want catalog_config_invalid 502", err)
		}
	})
	t.Run("invalid address", func(t *testing.T) {
		_, err := ListDeclarativeProviderModels(context.Background(), ChannelModelsRequest{BaseURL: "ftp://example.com"}, brokenCatalogAdapter{buildErr: errors.New("must not build")})
		var appErr *kernel.AppError
		if !errors.As(err, &appErr) || appErr.Reason != "catalog_address_invalid" || appErr.Status != http.StatusBadRequest {
			t.Fatalf("error = %#v, want catalog_address_invalid 400", err)
		}
	})
}
