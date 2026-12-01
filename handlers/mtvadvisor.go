package handlers

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
)

const defaultMTVAdvisorURL = "http://mtv-advisor-service.open-cluster-management.svc.cluster.local:8082"

// MTVAdvisorURL returns the upstream MTV migration advisor URL. It can be
// overridden with MTV_ADVISOR_URL for local development or alternative installs.
func MTVAdvisorURL() string {
	if value := os.Getenv("MTV_ADVISOR_URL"); value != "" {
		return value
	}
	return defaultMTVAdvisorURL
}

// MTVAdvisorProxy returns a Gin handler that forwards the request to the MTV
// migration advisor service. The caller's Authorization header and request body
// are preserved.
func MTVAdvisorProxy(target *url.URL) gin.HandlerFunc {
	proxy := &httputil.ReverseProxy{
		Director: func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("MTV advisor proxy failed for %s %s: %v", r.Method, r.URL.Path, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":"Failed to connect to MTV advisor"}`))
		},
	}

	return func(c *gin.Context) {
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}
