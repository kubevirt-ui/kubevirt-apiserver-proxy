package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRouterProxiesMTVAdvisorMigrationTargets(t *testing.T) {
	var upstreamPath, upstreamAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamPath = r.URL.RequestURI()
		upstreamAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[]}`))
	}))
	defer upstream.Close()

	t.Setenv("MTV_ADVISOR_URL", upstream.URL)
	t.Setenv("APP_ENV", "dev")

	router := NewRouter()
	proxyServer := httptest.NewServer(router)
	defer proxyServer.Close()

	request, err := http.NewRequest(
		http.MethodGet,
		proxyServer.URL+"/api/v1/migration-targets?cluster=source&vmName=vm&vmNamespace=ns",
		nil,
	)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer test-token")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.StatusCode, body)
	}
	expectedPath := "/api/v1/migration-targets?cluster=source&vmName=vm&vmNamespace=ns"
	if upstreamPath != expectedPath {
		t.Fatalf("expected upstream path %q, got %q", expectedPath, upstreamPath)
	}
	if upstreamAuth != "Bearer test-token" {
		t.Fatalf("expected Authorization header to be preserved, got %q", upstreamAuth)
	}
	if string(body) != `{"candidates":[]}` {
		t.Fatalf("expected response body to be preserved, got %q", body)
	}
}

func TestRouterProxiesMTVAdvisorCAExchange(t *testing.T) {
	var upstreamMethod, upstreamPath, upstreamAuth, upstreamBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamMethod = r.Method
		upstreamPath = r.URL.RequestURI()
		upstreamAuth = r.Header.Get("Authorization")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read upstream body: %v", err)
		}
		upstreamBody = string(body)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	defer upstream.Close()

	t.Setenv("MTV_ADVISOR_URL", upstream.URL)
	t.Setenv("APP_ENV", "dev")

	router := NewRouter()
	proxyServer := httptest.NewServer(router)
	defer proxyServer.Close()

	request, err := http.NewRequest(
		http.MethodPost,
		proxyServer.URL+"/api/v1/proxy-cclm/ca-exchange",
		strings.NewReader(`{"clusterA":"source","clusterB":"target"}`),
	)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer test-token")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.StatusCode, body)
	}
	if upstreamMethod != http.MethodPost {
		t.Fatalf("expected upstream method %s, got %s", http.MethodPost, upstreamMethod)
	}
	if upstreamPath != "/api/v1/proxy-cclm/ca-exchange" {
		t.Fatalf("expected upstream path %q, got %q", "/api/v1/proxy-cclm/ca-exchange", upstreamPath)
	}
	if upstreamAuth != "Bearer test-token" {
		t.Fatalf("expected Authorization header to be preserved, got %q", upstreamAuth)
	}
	expectedBody := `{"clusterA":"source","clusterB":"target"}`
	if upstreamBody != expectedBody {
		t.Fatalf("expected request body %q, got %q", expectedBody, upstreamBody)
	}
	if string(body) != `{"status":"success"}` {
		t.Fatalf("expected response body to be preserved, got %q", body)
	}
}
