//go:build !webui

package main

import (
	"net/http"
	"strings"
)

// registerWebUI is an empty stub because `webui` tag has not been specified.
func registerWebUI(hdl http.Handler) (http.Handler, error) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.RequestURI, "/uploads/") {
			http.StripPrefix("/uploads/", http.FileServer(http.Dir("public/uploads"))).ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.RequestURI, "/public/") {
			http.StripPrefix("/public/", http.FileServer(http.Dir("public"))).ServeHTTP(w, r)
			return
		}
		hdl.ServeHTTP(w, r)
	}), nil
}
