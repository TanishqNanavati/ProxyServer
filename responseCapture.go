package main

import (
	"bytes"
	"net/http"
)

// ResponseCapturer captures response data for caching

type ResponseCapturer struct {
	http.ResponseWriter
	Buffer     *bytes.Buffer
	StatusCode int
}

// WriteHeader captures status code before writing it

func (r *ResponseCapturer) WriteHeader(StatusCode int) {
	r.StatusCode = StatusCode
	r.ResponseWriter.WriteHeader(StatusCode)
}

// Write captures response data before writing it

func (r *ResponseCapturer) Write(b []byte) (int, error) {
	// Write to both the original writer and our buffer
	r.Buffer.Write(b)
	return r.ResponseWriter.Write(b)
}
