package zoho

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SeMmyT/zohcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Zoho rejects alias changes with HTTP 400 "zuid is null" unless the body names the user.
func TestAliasRequestsSendZUID(t *testing.T) {
	tests := []struct {
		name string
		mode string
		call func(*AdminClient) error
	}{
		{"add", "addEmailAlias", func(ac *AdminClient) error {
			return ac.AddAlias(context.Background(), "555", 12345678901, []string{"alias@example.com"})
		}},
		{"remove", "removeEmailAlias", func(ac *AdminClient) error {
			return ac.RemoveAlias(context.Background(), "555", 12345678901, []string{"alias@example.com"})
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var method, path string
			var body map[string]any
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				method, path = r.Method, r.URL.Path
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				w.WriteHeader(http.StatusOK)
			}))
			defer srv.Close()

			ac := &AdminClient{
				client: &Client{httpClient: srv.Client(), region: config.RegionConfig{MailBase: srv.URL}},
				zoid:   42,
			}

			require.NoError(t, tt.call(ac))
			assert.Equal(t, http.MethodPut, method)
			assert.Equal(t, "/api/organization/42/accounts/555", path)
			assert.Equal(t, float64(12345678901), body["zuid"])
			assert.Equal(t, tt.mode, body["mode"])
			assert.Equal(t, []any{"alias@example.com"}, body["emailAlias"])
		})
	}
}
