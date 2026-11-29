// Code in this file is generated from proto/auth/v1/auth.proto.
package authv1

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

const _ = grpc.SupportPackageIsVersion7

type AuthServiceClient interface {
	Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*AuthResponse, error)
	Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*AuthResponse, error)
}
type authServiceClient struct{ cc grpc.ClientConnInterface }

func NewAuthServiceClient(cc grpc.ClientConnInterface) AuthServiceClient {
	return &authServiceClient{cc}
}
func (c *authServiceClient) Register(ctx context.Context, in *RegisterRequest, opts ...grpc.CallOption) (*AuthResponse, error) {
	out := new(AuthResponse)
	if err := c.cc.Invoke(ctx, "/auth.v1.AuthService/Register", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}
func (c *authServiceClient) Login(ctx context.Context, in *LoginRequest, opts ...grpc.CallOption) (*AuthResponse, error) {
	out := new(AuthResponse)
	if err := c.cc.Invoke(ctx, "/auth.v1.AuthService/Login", in, out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

type AuthServiceServer interface {
	Register(context.Context, *RegisterRequest) (*AuthResponse, error)
	Login(context.Context, *LoginRequest) (*AuthResponse, error)
}
type UnimplementedAuthServiceServer struct{}

func (UnimplementedAuthServiceServer) Register(context.Context, *RegisterRequest) (*AuthResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Register not implemented")
}
func (UnimplementedAuthServiceServer) Login(context.Context, *LoginRequest) (*AuthResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Login not implemented")
}
func RegisterAuthServiceServer(s grpc.ServiceRegistrar, srv AuthServiceServer) {
	s.RegisterService(&AuthService_ServiceDesc, srv)
}
func RegisterHandler(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor, method string, invoke func(context.Context, *RegisterRequest) (any, error)) (any, error) {
	in := new(RegisterRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if i == nil {
		return invoke(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: method}
	handler := func(ctx context.Context, r any) (any, error) { return invoke(ctx, r.(*RegisterRequest)) }
	return i(ctx, in, info, handler)
}
func LoginHandler(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor, method string, invoke func(context.Context, *LoginRequest) (any, error)) (any, error) {
	in := new(LoginRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if i == nil {
		return invoke(ctx, in)
	}
	info := &grpc.UnaryServerInfo{Server: srv, FullMethod: method}
	handler := func(ctx context.Context, r any) (any, error) { return invoke(ctx, r.(*LoginRequest)) }
	return i(ctx, in, info, handler)
}

var AuthService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "auth.v1.AuthService", HandlerType: (*AuthServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Register", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return RegisterHandler(srv, ctx, dec, i, "/auth.v1.AuthService/Register", func(c context.Context, r *RegisterRequest) (any, error) {
				return srv.(AuthServiceServer).Register(c, r)
			})
		}},
		{MethodName: "Login", Handler: func(srv any, ctx context.Context, dec func(any) error, i grpc.UnaryServerInterceptor) (any, error) {
			return LoginHandler(srv, ctx, dec, i, "/auth.v1.AuthService/Login", func(c context.Context, r *LoginRequest) (any, error) { return srv.(AuthServiceServer).Login(c, r) })
		}},
	}, Streams: []grpc.StreamDesc{}, Metadata: "proto/auth/v1/auth.proto",
}
