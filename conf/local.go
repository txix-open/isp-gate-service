package conf

const (
	HttpProtocol = "http"
	GrpcProtocol = "grpc"
	WsProtocol   = "ws"
)

type Local struct {
	Locations            []Location
	AdminServiceName     string
	AdminServiceProtocol string `validate:"omitempty,oneof=http grpc"`
}

type Location struct {
	WithPrefix   bool
	SkipAuth     bool
	PathPrefix   string `validate:"required"`
	Protocol     string `validate:"required,oneof=http grpc ws"`
	TargetModule string `validate:"required"`
}
