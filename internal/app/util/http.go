package util

import (
	"net/http"
	"strings"
)

func IsFilteredHttpRoute(r *http.Request) bool {
	filtered := []string{"health", "debug", "metric"}
	for _, path := range filtered {
		if strings.Contains(r.RequestURI, path) {
			return true
		}
	}
	return false
}
