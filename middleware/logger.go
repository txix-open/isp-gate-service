package middleware

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"strings"

	"isp-gate-service/helpers"
	"isp-gate-service/request"

	"github.com/txix-open/isp-kit/errors"
	"github.com/txix-open/isp-kit/http/endpoint/buffer"
	"github.com/txix-open/isp-kit/log"
)

var (
	unicodeEscapePrefix = []byte("\\u") // nolint:gochecknoglobals
)

type scSource interface {
	StatusCode() int
}

type writerWrapper struct {
	http.ResponseWriter

	statusCode int
}

func (w *writerWrapper) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	upstream, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("writerWrapper: upstream writer doesn't implement Hijack")
	}
	conn, readWriter, err := upstream.Hijack()
	if err != nil {
		return conn, readWriter, errors.WithMessage(err, "writerWrapper: hijack upstream writer")
	}
	return conn, readWriter, nil
}

func (w *writerWrapper) StatusCode() int {
	if w.statusCode == 0 {
		return http.StatusOK
	}
	return w.statusCode
}

func (w *writerWrapper) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func Logger( // nolint:gocognit,funlen
	logger log.Logger,
	enableRequestLogging bool,
	enableBodyLogging bool,
	skipLogging SkipLoggingPaths,
	skipBodyLoggingEndpointPrefixes []string,
	enableForceUnescapingUnicode bool,
) Middleware {
	return func(next Handler) Handler {
		return HandlerFunc(func(ctx *request.Context) error {
			if !enableRequestLogging {
				return next.Handle(ctx)
			}

			r := ctx.Request()

			if skipLogging.ShouldSkip(r.URL.Path) {
				return next.Handle(ctx)
			}

			endpoint := ctx.EndpointMeta().NormalizedEndpoint
			logBodyFromCurrenRequest := enableBodyLogging
			if logBodyFromCurrenRequest {
				for _, prefix := range skipBodyLoggingEndpointPrefixes {
					if strings.HasPrefix(endpoint, prefix) {
						logBodyFromCurrenRequest = false
						break
					}
				}
			}

			var scSrc scSource
			var buf *buffer.Buffer
			if logBodyFromCurrenRequest {
				buf = buffer.Acquire(ctx.ResponseWriter())
				defer buffer.Release(buf)

				err := buf.ReadRequestBody(r.Body)
				if err != nil {
					return errors.WithMessage(err, "logger: read request body for logging")
				}
				err = r.Body.Close()
				if err != nil {
					return errors.WithMessage(err, "logger: close request reader")
				}
				r.Body = io.NopCloser(bytes.NewBuffer(buf.RequestBody()))

				scSrc = buf
				ctx.SetResponseWriter(buf)
			} else {
				writer := &writerWrapper{ResponseWriter: ctx.ResponseWriter()}
				scSrc = writer
				ctx.SetResponseWriter(writer)
			}

			originalPath := r.URL.Path //
			// can be changed in http proxy
			err := next.Handle(ctx)

			authData, _ := ctx.GetAuthData()
			fields := []log.Field{
				log.String("httpMethod", r.Method),
				log.String("remoteAddr", r.RemoteAddr),
				log.String("xForwardedFor", r.Header.Get("X-Forwarded-For")),
				log.Int("statusCode", scSrc.StatusCode()),
				log.String("path", originalPath),
				log.String("endpoint", endpoint),
				log.Int("applicationId", authData.ApplicationId),
				log.String("applicationName", authData.AppName),
				log.Int("adminId", ctx.AdminId()),
			}

			if logBodyFromCurrenRequest {
				if enableForceUnescapingUnicode && bytes.Contains(buf.RequestBody(), unicodeEscapePrefix) {
					fields = append(fields, log.ByteString("request", helpers.UnescapeUnicode(buf.RequestBody())))
				} else {
					fields = append(fields, log.ByteString("request", buf.RequestBody()))
				}

				fields = append(fields, log.ByteString("response", buf.ResponseBody()))
			}

			switch {
			case scSrc.StatusCode() >= http.StatusInternalServerError:
				logger.Error(ctx.Context(), "log request", fields...)
			case scSrc.StatusCode() >= http.StatusBadRequest:
				logger.Warn(ctx.Context(), "log request", fields...)
			default:
				logger.Debug(ctx.Context(), "log request", fields...)
			}

			if err != nil {
				return errors.WithMessage(err, "logger: handle request")
			}
			return nil
		})
	}
}
