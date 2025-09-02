package otelgozero

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
	"io"
	"net/http"
	"time"
)

type reqFn func(spanCtx context.Context, span trace.Span, r *http.Request)
type respFn func(spanCtx context.Context, span trace.Span, rw *ResponseWriter, r *http.Request)

type ResponseWriter struct {
	w            http.ResponseWriter
	statusCode   int
	responseData []byte
}

func MiddlewareWrapper(tp *sdktrace.TracerProvider, beforeFn reqFn, afterFn respFn) rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var span trace.Span
			var spanCtx context.Context
			rw := &ResponseWriter{w: w}
			spanCtx, span = NewHttpTrace(tp, r, r.URL.Path)
			defer func() {
				defer span.End()
				if err := recover(); err != nil {
					type Body struct {
						Code int         `json:"code"`
						Msg  string      `json:"msg"`
						Data interface{} `json:"data"`
					}
					var body Body
					body.Code = 400
					body.Msg = fmt.Sprint(err)
					span.SetStatus(codes.Error, body.Msg)
					span.RecordError(errors.New(body.Msg), trace.WithTimestamp(time.Now()), trace.WithStackTrace(true))
					span.SetAttributes(semconv.HTTPStatusCodeKey.Int(http.StatusBadRequest))
					httpx.OkJson(w, body)
				} else {
					span.SetStatus(codes.Ok, "Success")
					span.SetAttributes(semconv.HTTPStatusCodeKey.Int(http.StatusOK))
				}
			}()
			setHttpRequestAttributes(r, span)
			if beforeFn != nil {
				beforeFn(spanCtx, span, r)
			}
			nCtx := context.WithValue(r.Context(), "spanCtx", spanCtx)
			nr := r.WithContext(nCtx)
			next(rw, nr)
			setHttpResponseAttributes(rw, span)
			if afterFn != nil {
				afterFn(spanCtx, span, rw, r)
			}
		}
	}
}

func (rw *ResponseWriter) Header() http.Header {
	return rw.w.Header()
}

func (rw *ResponseWriter) Write(b []byte) (int, error) {
	rw.responseData = b
	return rw.w.Write(b)
}

func (rw *ResponseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.w.WriteHeader(statusCode)
}

func setHttpRequestAttributes(r *http.Request, span trace.Span) {
	headerJson, err := FastHeaderToJSON(r.Header)
	if err == nil {
		span.SetAttributes(attribute.String("http.request.header", headerJson))
	}
	span.SetAttributes(
		semconv.HTTPMethod(r.Method),
		semconv.HTTPURL(r.URL.String()),
		semconv.HTTPRequestContentLength(int(r.ContentLength)),
		semconv.HTTPUserAgent(r.UserAgent()),
		semconv.HTTPScheme(r.URL.Scheme),
		semconv.HTTPTarget(r.URL.RequestURI()),

		// 自定义属性
		attribute.String("http.client_ip", GetClientIP(r)),
		attribute.String("http.request_id", r.Header.Get("X-Request-ID")),
	)
	params := r.URL.Query().Encode()
	if params != "" {
		span.SetAttributes(attribute.String("http.request.params", params))
	}
	if r.Body != nil {
		var body []byte
		body, err = io.ReadAll(r.Body)
		bufBody := bytes.NewBuffer(body)
		if !IsFileUpload(r) {
			span.SetAttributes(attribute.String("http.request.body", string(body)))
		}
		r.Body = io.NopCloser(bufBody)
	}
}

func setHttpResponseAttributes(rw *ResponseWriter, span trace.Span) {
	span.SetAttributes(
		attribute.Int("http.response.code", rw.statusCode),
		attribute.String("http.response.data", string(rw.responseData)),
	)
}
