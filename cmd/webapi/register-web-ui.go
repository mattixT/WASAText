//go:build webui

package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/mattixT/WASAText/webui"
)

func registerWebUI(hdl http.Handler) (http.Handler, error) {
	distDirectory, err := fs.Sub(webui.Dist, "dist")
	if err != nil {
		return nil, fmt.Errorf("error embedding WebUI dist/ directory: %w", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// serve uploaded assets at root /uploads/*
		if strings.HasPrefix(r.RequestURI, "/uploads/") {
			http.StripPrefix("/uploads/", http.FileServer(http.Dir("public/uploads"))).ServeHTTP(w, r)
			return
		}
		// backward compatibility for /public/*
		if strings.HasPrefix(r.RequestURI, "/public/") {
			http.StripPrefix("/public/", http.FileServer(http.Dir("public"))).ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.RequestURI, "/dashboard/") {
			http.StripPrefix("/dashboard/", http.FileServer(http.FS(distDirectory))).ServeHTTP(w, r)
			return
		}
		hdl.ServeHTTP(w, r)
	}), nil
}
