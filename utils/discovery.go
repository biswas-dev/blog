package utils

import (
	"net/url"
	"strings"
	"time"
)

const PublicOrigin = "https://anshumanbiswas.com"

func PublicImage(src string) string {
	if src == "" || src == "image.jpg" {
		return ""
	}
	u, err := url.Parse(src)
	if err != nil || u.User != nil {
		return ""
	}
	if u.IsAbs() {
		if (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
			return u.String()
		}
		return ""
	}
	if u.Host != "" || u.Path == "" {
		return ""
	}
	if !strings.HasPrefix(u.Path, "/") {
		u.Path = "/static/" + strings.TrimPrefix(u.Path, "static/")
	}
	return PublicOrigin + u.String()
}

func ISODate(s string) string {
	for _, layout := range []string{time.RFC3339, time.DateOnly, "January 2, 2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			if layout == time.RFC3339 {
				return t.Format(time.RFC3339)
			}
			return t.Format(time.DateOnly)
		}
	}
	return ""
}
