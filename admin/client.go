package admin

import (
	"context"
	"isp-gate-service/conf"

	"github.com/txix-open/isp-kit/errors"
	"github.com/txix-open/isp-kit/grpc/client"
	"github.com/txix-open/isp-kit/http/httpclix"
)

type Client struct {
	protocol string

	httpClient *httpclix.ClientBalancer
	grpcClient *client.Client
}

func NewClient(protocol string) (*Client, error) {
	switch protocol {
	case conf.GrpcProtocol:
		cli, err := client.Default()
		if err != nil {
			return nil, errors.WithMessage(err, "init grpc client")
		}
		return &Client{protocol: protocol, grpcClient: cli}, nil
	case conf.HttpProtocol:
		return &Client{protocol: protocol, httpClient: httpclix.DefaultWithBalancer(nil)}, nil
	default:
		return nil, errors.Errorf("unsupported protocol: '%s'", protocol)
	}
}

func (ac *Client) Upgrade(hosts []string) {
	switch ac.protocol {
	case conf.HttpProtocol:
		ac.httpClient.Upgrade(hosts)
	case conf.GrpcProtocol:
		ac.grpcClient.Upgrade(hosts)
	}
}

func (ac *Client) Invoke(ctx context.Context, method string, request any, response any) error {
	switch ac.protocol {
	case conf.HttpProtocol:
		err := ac.httpClient.
			Post(method).
			JsonRequestBody(request).
			JsonResponseBody(response).
			StatusCodeToError().
			DoWithoutResponse(ctx)
		if err != nil {
			return errors.WithMessage(err, "invoke http client")
		}
	case conf.GrpcProtocol:
		err := ac.grpcClient.
			Invoke(method).
			JsonRequestBody(request).
			JsonResponseBody(response).
			Do(ctx)
		if err != nil {
			return errors.WithMessage(err, "invoke grpc client")
		}
	}

	return nil
}

func (ac *Client) Close() error {
	if ac.protocol != conf.GrpcProtocol {
		return nil
	}

	err := ac.grpcClient.Close()
	if err != nil {
		return errors.WithMessage(err, "close grpc client")
	}

	return nil
}
