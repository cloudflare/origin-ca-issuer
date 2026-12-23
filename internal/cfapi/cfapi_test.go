package cfapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
)

func TestSign(t *testing.T) {
	tests := []struct {
		name      string
		handler   http.Handler
		response  *SignResponse
		error     string
		errorType error
	}{
		{
			name: "API success",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Add("cf-ray", "0123456789abcdef-ABC")
				w.Header().Add("content-type", "application/json")
				fmt.Fprintln(w, `{
	"success": true,
	"errors": [],
	"message": [],
	"result": {
		"id":"9001",
		"certificate":"-----BEGIN CERTIFICATE-----\n-----END CERTIFICATE-----\n",
		"expires_on":"2020-12-25T06:27:00Z",
		"request_type":"origin-ecc",
		"hostnames":["example.com"],
		"csr":"-----BEGIN CERTIFICATE REQUEST-----\n-----END CERTIFICATE REQUEST-----",
		"requested_validity":7
	}
}`)
			}),
			response: &SignResponse{
				Certificate: "-----BEGIN CERTIFICATE-----\n-----END CERTIFICATE-----\n",
			},
			error: "",
		},
		{
			name: "API error",
			handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Add("cf-ray", "0123456789abcdef-ABC")
				w.Header().Add("content-type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintln(w, `{
			"success": false,
			"errors": [{"code": 9001, "message": "Over Nine Thousand!"}],
			"message": [],
			"result": {}
		}`)
			}),
			response:  nil,
			error:     "Over Nine Thousand!",
			errorType: &APIError{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewTestServer(t, tt.handler)
			defer ts.Close()

			client := New(
				WithToken([]byte("cfut_foobar")),
				WithClient(ts.Client()),
			)
			resp, err := client.Sign(t.Context(), &SignRequest{
				Hostnames: []string{"example.com"},
				Validity:  3600,
				Type:      "MD4",
				CSR:       "Lorem ipsum dolor sit amet, consectetur adipiscing elit.",
			})

			if tt.error != "" {
				assert.ErrorContains(t, err, tt.error)
				assert.ErrorType(t, err, tt.errorType)
			} else {
				assert.NilError(t, err)
			}

			assert.DeepEqual(t, resp, tt.response)
		})
	}

}
