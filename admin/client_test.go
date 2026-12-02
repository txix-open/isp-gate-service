// Package admin_test contains unit tests for the admin protocol multiplexer client.
package admin_test

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"isp-gate-service/admin"
	"isp-gate-service/conf"
	"isp-gate-service/entity"

	"github.com/stretchr/testify/suite"
	"github.com/txix-open/isp-kit/errors"
	ispgrpc "github.com/txix-open/isp-kit/grpc"
	"github.com/txix-open/isp-kit/grpc/isp"
	"github.com/txix-open/isp-kit/json"
	"github.com/txix-open/isp-kit/requestid"
	"github.com/txix-open/isp-kit/test"
	httpt "github.com/txix-open/isp-kit/test/httpt"
	"google.golang.org/grpc/metadata"
)

type AdminClientTestSuite struct {
	suite.Suite
}

func (s *AdminClientTestSuite) TestNewClient() {
	test, require := test.New(s.T())

	for _, protocol := range []string{conf.HttpProtocol, conf.GrpcProtocol} {
		cli := s.newAdminClient(test, protocol)
		require.NotNil(cli)
	}
}

func (s *AdminClientTestSuite) TestHttpInvoke() {
	test, require := test.New(s.T())

	var (
		mu            sync.Mutex
		receivedToken string
		receivedReqId string
	)
	mock := httpt.NewMock(test)
	mock.POST("/admin/secure/authenticate", func(r *http.Request, req entity.AuthenticateRequest) entity.AdminAuthenticateResponse {
		mu.Lock()
		receivedToken = req.Token
		receivedReqId = r.Header.Get(requestid.Header)
		mu.Unlock()

		return entity.AdminAuthenticateResponse{Authenticated: true, AdminId: 42}
	})

	cli := s.newAdminClient(test, conf.HttpProtocol)
	cli.Upgrade([]string{s.mustHost(test, mock.BaseURL())})

	resp := entity.AdminAuthenticateResponse{}
	err := cli.Invoke(test.T().Context(), "admin/secure/authenticate", &entity.AuthenticateRequest{Token: "secret-token"}, &resp)
	require.NoError(err)

	require.True(resp.Authenticated)
	require.Equal(42, resp.AdminId)

	mu.Lock()
	defer mu.Unlock()
	require.Equal("secret-token", receivedToken)
	require.NotEmpty(receivedReqId)
}

func (s *AdminClientTestSuite) TestHttpInvokeStatusError() {
	test, require := test.New(s.T())

	mock := httpt.NewMock(test)
	mock.POST("/admin/secure/authenticate", func() (entity.AdminAuthenticateResponse, error) {
		return entity.AdminAuthenticateResponse{}, errors.New("admin service failure")
	})

	cli := s.newAdminClient(test, conf.HttpProtocol)
	cli.Upgrade([]string{s.mustHost(test, mock.BaseURL())})

	resp := entity.AdminAuthenticateResponse{}
	err := cli.Invoke(test.T().Context(), "admin/secure/authenticate", &entity.AuthenticateRequest{Token: "secret-token"}, &resp)
	require.Error(err)
	require.False(resp.Authenticated)
}

func (s *AdminClientTestSuite) TestHttpUpgradeRouting() {
	test, require := test.New(s.T())

	var (
		hits1 atomic.Int32
		hits2 atomic.Int32
	)
	mock1 := httpt.NewMock(test)
	mock1.POST("/admin/secure/authorize", func() entity.AdminAuthorizeResponse {
		hits1.Add(1)

		return entity.AdminAuthorizeResponse{Authorized: true}
	})
	mock2 := httpt.NewMock(test)
	mock2.POST("/admin/secure/authorize", func() entity.AdminAuthorizeResponse {
		hits2.Add(1)

		return entity.AdminAuthorizeResponse{Authorized: true}
	})

	cli := s.newAdminClient(test, conf.HttpProtocol)

	invoker := func() {
		resp := entity.AdminAuthorizeResponse{}
		err := cli.Invoke(test.T().Context(), "admin/secure/authorize", entity.AdminAuthorizeRequest{AdminId: 1, Permission: "read"}, &resp)
		require.NoError(err)
		require.True(resp.Authorized)
	}

	cli.Upgrade([]string{s.mustHost(test, mock1.BaseURL())})
	invoker()
	require.EqualValues(1, hits1.Load())
	require.EqualValues(0, hits2.Load())

	cli.Upgrade([]string{s.mustHost(test, mock2.BaseURL())})
	invoker()
	require.EqualValues(1, hits1.Load())
	require.EqualValues(1, hits2.Load())
}

func (s *AdminClientTestSuite) TestHttpUpgradeBalancing() {
	test, require := test.New(s.T())

	var (
		hits1 atomic.Int32
		hits2 atomic.Int32
	)
	mock1 := httpt.NewMock(test)
	mock1.POST("/admin/secure/authorize", func() entity.AdminAuthorizeResponse {
		hits1.Add(1)

		return entity.AdminAuthorizeResponse{Authorized: true}
	})
	mock2 := httpt.NewMock(test)
	mock2.POST("/admin/secure/authorize", func() entity.AdminAuthorizeResponse {
		hits2.Add(1)

		return entity.AdminAuthorizeResponse{Authorized: true}
	})

	cli := s.newAdminClient(test, conf.HttpProtocol)
	cli.Upgrade([]string{s.mustHost(test, mock1.BaseURL()), s.mustHost(test, mock2.BaseURL())})

	invoker := func() {
		resp := entity.AdminAuthorizeResponse{}
		err := cli.Invoke(test.T().Context(), "admin/secure/authorize", entity.AdminAuthorizeRequest{AdminId: 1, Permission: "read"}, &resp)
		require.NoError(err)
		require.True(resp.Authorized)
	}

	invoker()
	invoker()
	require.EqualValues(1, hits1.Load())
	require.EqualValues(1, hits2.Load())
}

// TestGrpcInvoke uses a custom backend because grpct.NewMock does not expose
// the mock address, which is required to upgrade the client.
func (s *AdminClientTestSuite) TestGrpcInvoke() {
	test, require := test.New(s.T())

	stub := &backendStub{}
	cli := s.newAdminClient(test, conf.GrpcProtocol)
	cli.Upgrade([]string{s.startGrpcBackend(test, stub)})

	resp := entity.AdminAuthenticateResponse{}
	err := cli.Invoke(test.T().Context(), "admin/secure/authenticate", &entity.AuthenticateRequest{Token: "secret-token"}, &resp)
	require.NoError(err)

	require.True(resp.Authenticated)
	require.Equal(7, resp.AdminId)

	methods, tokens := stub.calls()
	require.Equal([]string{"admin/secure/authenticate"}, methods)
	require.Equal([]string{"secret-token"}, tokens)
}

func (s *AdminClientTestSuite) TestGrpcUpgradeRouting() {
	test, require := test.New(s.T())

	first := &backendStub{}
	second := &backendStub{}
	cli := s.newAdminClient(test, conf.GrpcProtocol)
	cli.Upgrade([]string{s.startGrpcBackend(test, first)})

	resp := entity.AdminAuthenticateResponse{}
	err := cli.Invoke(test.T().Context(), "admin/secure/authenticate", &entity.AuthenticateRequest{Token: "first"}, &resp)
	require.NoError(err)
	require.True(resp.Authenticated)

	cli.Upgrade([]string{s.startGrpcBackend(test, second)})

	resp = entity.AdminAuthenticateResponse{}
	err = cli.Invoke(test.T().Context(), "admin/secure/authenticate", &entity.AuthenticateRequest{Token: "second"}, &resp)
	require.NoError(err)
	require.True(resp.Authenticated)

	_, tokens := first.calls()
	require.Equal([]string{"first"}, tokens)
	_, tokens = second.calls()
	require.Equal([]string{"second"}, tokens)
}

// Тестовый "внешний" GRPC сервер без отдельного client.Client (кейс grpct)
type backendStub struct {
	isp.UnimplementedBackendServiceServer

	locker  sync.Mutex
	methods []string
	tokens  []string
}

func (s *backendStub) Request(ctx context.Context, in *isp.Message) (*isp.Message, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	method, _ := ispgrpc.StringFromMd(ispgrpc.ProxyMethodNameHeader, md)

	var req entity.AuthenticateRequest
	_ = json.Unmarshal(in.GetBytesBody(), &req)

	s.locker.Lock()
	s.methods = append(s.methods, method)
	s.tokens = append(s.tokens, req.Token)
	s.locker.Unlock()

	data, err := json.Marshal(entity.AdminAuthenticateResponse{Authenticated: true, AdminId: 7})
	if err != nil {
		return nil, errors.WithMessage(err, "marshal admin authenticate response")
	}
	return &isp.Message{Body: &isp.Message_BytesBody{BytesBody: data}}, nil
}

func (s *backendStub) calls() ([]string, []string) {
	s.locker.Lock()
	defer s.locker.Unlock()

	return slices.Clone(s.methods), slices.Clone(s.tokens)
}

// nolint:ireturn
func (s *AdminClientTestSuite) newAdminClient(test *test.Test, protocol string) *admin.Client {
	test.T().Helper()
	require := test.Assert()

	cli, err := admin.NewClient(protocol)
	require.NoError(err)
	require.NotNil(cli)
	s.T().Cleanup(func() { require.NoError(cli.Close()) })

	return cli
}

func (s *AdminClientTestSuite) startGrpcBackend(test *test.Test, stub *backendStub) string {
	test.T().Helper()
	require := test.Assert()

	var lc net.ListenConfig
	listener, err := lc.Listen(test.T().Context(), "tcp", "127.0.0.1:")
	require.NoError(err)

	srv := ispgrpc.NewServer()
	srv.Upgrade(stub)
	s.T().Cleanup(srv.Shutdown)
	go func() {
		_ = srv.Serve(listener)
	}()

	return listener.Addr().String()
}

func (s *AdminClientTestSuite) mustHost(test *test.Test, rawUrl string) string {
	test.T().Helper()

	u, err := url.Parse(rawUrl)
	test.Assert().NoError(err)

	return u.Host
}

func TestAdminClientTestSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(AdminClientTestSuite))
}
