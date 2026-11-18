package proxy

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"isp-gate-service/httperrors"
	"isp-gate-service/request"

	"github.com/gorilla/websocket"
	"github.com/tomakado/websocketproxy"
	"github.com/txix-open/isp-kit/errors"
)

const (
	wsHandshakeTimeout = 5 * time.Second
	wsReadBufferSize   = 1024
	wsWriteBufferSize  = 1024
)

type Ws struct {
	hostManager HttpHostManager
	skipAuth    bool
}

func NewWs(hostManager HttpHostManager, skipAuth bool) Ws {
	return Ws{
		hostManager: hostManager,
		skipAuth:    skipAuth,
	}
}

func (ws Ws) Handle(ctx *request.Context) error {
	host, err := ws.hostManager.Next()
	if err != nil {
		return errors.WithMessage(err, "ws: next host")
	}

	rawUrl := fmt.Sprintf("ws://%s", host)
	target, err := url.Parse(rawUrl)
	if err != nil {
		return errors.WithMessage(err, "ws: parse url")
	}

	request := ctx.Request()
	request.URL.Path = ctx.EndpointMeta().Endpoint

	var resultError error
	proxy := websocketproxy.NewProxy(target)
	proxy.Director = func(incoming *http.Request, out http.Header) {
		setHttpHeaders(ctx, out, ws.skipAuth)
	}
	proxy.Upgrader = &websocket.Upgrader{
		HandshakeTimeout: wsHandshakeTimeout,
		ReadBufferSize:   wsReadBufferSize,
		WriteBufferSize:  wsWriteBufferSize,
		WriteBufferPool:  nil,
		Subprotocols:     nil,
		Error: func(w http.ResponseWriter, r *http.Request, status int, reason error) {
			resultError = httperrors.New(
				http.StatusServiceUnavailable,
				"upstream is not available",
				errors.WithMessagef(reason, "ws proxy to %s", host),
			)
		},
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
		EnableCompression: false,
	}

	proxy.ServeHTTP(ctx.ResponseWriter(), ctx.Request())

	return resultError
}
