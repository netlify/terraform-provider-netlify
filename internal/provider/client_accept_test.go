package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/netlify/terraform-provider-netlify/internal/netlifyapi"
)

// The provider reads plain JSON errors, so the generated client must never ask for problem details
// ("application/problem+json" or "application/vnd.netlify.problem+json").
func TestClientDoesNotAcceptProblemDetails(t *testing.T) {
	const errorBody = `{"code":404,"message":"Not Found"}`
	var accepts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accepts = append(accepts, strings.Join(r.Header.Values("Accept"), ","))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(errorBody))
	}))
	defer server.Close()

	config := netlifyapi.NewConfiguration()
	config.Servers[0].URL = server.URL
	client := netlifyapi.NewAPIClient(config)

	_, _, getErr := client.AccountsAPI.GetAccount(context.Background(), "a").Execute()
	_, deleteErr := client.DNSZonesAPI.DeleteDnsZone(context.Background(), "z").Execute()
	for _, err := range []error{getErr, deleteErr} {
		if want := "404 Not Found: " + errorBody; err == nil || err.Error() != want {
			t.Errorf("got error %v, want %q", err, want)
		}
	}
	if len(accepts) != 2 {
		t.Fatalf("got %d requests, want 2", len(accepts))
	}
	for _, accept := range accepts {
		if strings.Contains(strings.ToLower(accept), "problem+json") {
			t.Errorf("client sent Accept: %s", accept)
		}
	}
}

func TestGeneratedAcceptListsHaveNoProblemDetails(t *testing.T) {
	files, err := filepath.Glob("../netlifyapi/api_*.go")
	if err != nil {
		t.Fatal(err)
	}
	lists := 0
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(source), "\n") {
			if !strings.Contains(line, "localVarHTTPHeaderAccepts :=") {
				continue
			}
			lists++
			if strings.Contains(strings.ToLower(line), "problem+json") {
				t.Errorf("%s: %s", file, strings.TrimSpace(line))
			}
		}
	}
	if lists == 0 {
		t.Fatal("found no Accept lists in the generated client")
	}
}
