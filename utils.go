package otelgozero

import (
	"net/http"
	"strings"
)

func IsFileUpload(r *http.Request) bool {
	contentType := r.Header.Get("Content-Type")

	// 常见的文件上传 Content-Type
	fileContentTypes := []string{
		"multipart/form-data",
		"application/octet-stream",
		"application/pdf",
		"image/",
		"video/",
		"audio/",
		"application/zip",
		"application/gzip",
	}

	for _, ct := range fileContentTypes {
		if strings.Contains(contentType, ct) {
			return true
		}
	}

	return false
}

func GetClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	return r.RemoteAddr
}
