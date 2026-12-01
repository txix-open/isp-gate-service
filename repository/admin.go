// nolint:dupl
package repository

import (
	"context"

	"isp-gate-service/entity"

	"github.com/txix-open/isp-kit/errors"
	"github.com/txix-open/isp-kit/metrics/http_metrics"
)

const (
	adminAuthenticate = "admin/secure/authenticate"
	adminAuthorize    = "admin/secure/authorize"
)

type Invoker interface {
	Invoke(ctx context.Context, method string, request any, response any) error
}

type Admin struct {
	cli Invoker
}

func NewAdmin(cli Invoker) Admin {
	return Admin{cli: cli}
}

func (r Admin) Authenticate(ctx context.Context, token string) (*entity.AdminAuthenticateResponse, error) {
	ctx = http_metrics.ClientEndpointToContext(ctx, adminAuthenticate)

	resp := entity.AdminAuthenticateResponse{}
	err := r.cli.Invoke(
		ctx,
		adminAuthenticate,
		&entity.AuthenticateRequest{Token: token},
		&resp,
	)
	if err != nil {
		return nil, errors.WithMessagef(err, "client invoke %s", adminAuthenticate)
	}
	return &resp, nil
}

func (r Admin) Authorize(ctx context.Context, adminId int, permission string) (bool, error) {
	ctx = http_metrics.ClientEndpointToContext(ctx, adminAuthorize)

	resp := entity.AdminAuthorizeResponse{}
	err := r.cli.Invoke(
		ctx,
		adminAuthorize,
		entity.AdminAuthorizeRequest{AdminId: adminId, Permission: permission},
		&resp,
	)
	if err != nil {
		return false, errors.WithMessagef(err, "client invoke %s", adminAuthorize)
	}
	return resp.Authorized, nil
}
