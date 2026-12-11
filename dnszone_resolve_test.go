package bunny

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupResolveTest(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL)
	require.NoError(t, err)

	return NewClient("secret", WithBaseURL(baseURL), WithHTTPClient(server.Client()))
}

func TestDNSZoneService_Resolve(t *testing.T) {
	clt := setupResolveTest(t, func(rw http.ResponseWriter, req *http.Request) {
		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, "/dnszone/resolve", req.URL.Path)
		assert.Equal(t, "example.com", req.URL.Query().Get("domain"))
		assert.Equal(t, "secret", req.Header.Get("AccessKey"))

		rw.Header().Set("Content-Type", "application/json")
		_, _ = rw.Write([]byte(`{"Id":1234,"Domain":"example.com"}`))
	})

	zone, err := clt.DNSZone.Resolve(context.Background(), "example.com")
	require.NoError(t, err)

	require.NotNil(t, zone.ID)
	assert.Equal(t, int64(1234), *zone.ID)
	require.NotNil(t, zone.Domain)
	assert.Equal(t, "example.com", *zone.Domain)
}

func TestDNSZoneService_Resolve_errors(t *testing.T) {
	testCases := []struct {
		desc       string
		statusCode int
		body       string
	}{
		{
			desc:       "forbidden",
			statusCode: http.StatusForbidden,
			body:       `{"ErrorKey":"scopedApiKey.forbidden","Field":"ScopedApiKey","Message":"The scoped API key does not have permission to perform this action."}`,
		},
		{
			desc:       "not found",
			statusCode: http.StatusNotFound,
		},
	}

	for _, test := range testCases {
		t.Run(test.desc, func(t *testing.T) {
			clt := setupResolveTest(t, func(rw http.ResponseWriter, _ *http.Request) {
				if test.body != "" {
					rw.Header().Set("Content-Type", "application/json")
				}

				rw.WriteHeader(test.statusCode)
				_, _ = rw.Write([]byte(test.body))
			})

			_, err := clt.DNSZone.Resolve(context.Background(), "example.com")
			require.Error(t, err)

			var apiErr *APIError

			var httpErr *HTTPError

			switch {
			case errors.As(err, &apiErr):
				assert.Equal(t, test.statusCode, apiErr.StatusCode)
			case errors.As(err, &httpErr):
				assert.Equal(t, test.statusCode, httpErr.StatusCode)
			default:
				t.Fatalf("unexpected error type %T: %v", err, err)
			}
		})
	}
}

func TestDNSZoneService_Resolve_emptyDomain(t *testing.T) {
	clt := NewClient("secret")

	_, err := clt.DNSZone.Resolve(context.Background(), "")
	require.EqualError(t, err, "domain must not be empty")
}
