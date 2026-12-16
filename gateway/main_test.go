// License: OpenFaaS Community Edition (CE) EULA
// Copyright (c) 2026 OpenFaaS Author(s)

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/openfaas/faas/gateway/types"
)

func TestSystemCrossOriginProtection(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, site, origin string
		want                             int
	}{
		{"cross-site", "POST", "/system/functions", "cross-site", "", 403},
		{"same-site", "PUT", "/system/secrets", "same-site", "", 403},
		{"foreign origin", "DELETE", "/system/namespace/test", "", "https://other.example", 403},
		{"scale", "POST", "/system/scale-function/test", "cross-site", "", 403},
		{"same origin", "POST", "/system/functions", "same-origin", "", 204},
		{"proxy preserves host", "POST", "/system/functions", "", "https://gateway.example", 204},
		{"cli", "POST", "/system/functions", "", "", 204},
		{"read", "GET", "/system/functions", "cross-site", "", 204},
		{"alertmanager", "POST", "/system/alert", "", "", 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			h := func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusNoContent)
			}
			router := mux.NewRouter()
			registerSystemRoutes(router, types.HandlerSet{
				DeployFunction: h, SecretHandler: h, NamespaceMutatorHandler: h,
				ScaleFunction: h, ListFunctions: h, Alert: h,
			})
			req := httptest.NewRequest(tc.method, "http://gateway.example"+tc.path, nil)
			if tc.site != "" {
				req.Header.Set("Sec-Fetch-Site", tc.site)
			}
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.want || called != (tc.want == http.StatusNoContent) {
				t.Fatalf("status %d, handler called %v, want status %d", w.Code, called, tc.want)
			}
		})
	}
}
