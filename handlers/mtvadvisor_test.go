package handlers_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kubevirt-ui/kubevirt-apiserver-proxy/handlers"
)

func TestMTVAdvisorProxyForwardsRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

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
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"status":"accepted"}`))
	}))
	defer upstream.Close()

	target, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatalf("parse upstream URL: %v", err)
	}

	router := gin.New()
	router.POST("/api/v1/proxy-cclm/ca-exchange", handlers.MTVAdvisorProxy(target))
	proxyServer := httptest.NewServer(router)
	defer proxyServer.Close()

	request, err := http.NewRequest(
		http.MethodPost,
		proxyServer.URL+"/api/v1/proxy-cclm/ca-exchange",
		strings.NewReader(`{"clusterA":"a"}`),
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

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	if response.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.StatusCode, responseBody)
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
	if upstreamBody != `{"clusterA":"a"}` {
		t.Fatalf("expected request body to be preserved, got %q", upstreamBody)
	}
	if string(responseBody) != `{"status":"accepted"}` {
		t.Fatalf("expected response body to be preserved, got %q", responseBody)
	}
}
