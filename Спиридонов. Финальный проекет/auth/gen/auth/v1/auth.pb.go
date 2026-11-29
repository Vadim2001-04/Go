// Code in this file is generated from proto/auth/v1/auth.proto.
package authv1

import (
	"bytes"
	"compress/gzip"
	oldproto "github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/protoc-gen-go/descriptor"
)

type RegisterRequest struct {
	Email    string `protobuf:"bytes,1,opt,name=email,proto3" json:"email,omitempty"`
	Password string `protobuf:"bytes,2,opt,name=password,proto3" json:"password,omitempty"`
}
type LoginRequest struct {
	Email    string `protobuf:"bytes,1,opt,name=email,proto3" json:"email,omitempty"`
	Password string `protobuf:"bytes,2,opt,name=password,proto3" json:"password,omitempty"`
}
type AuthResponse struct {
	AccessToken string `protobuf:"bytes,1,opt,name=access_token,json=accessToken,proto3" json:"access_token,omitempty"`
	TokenType   string `protobuf:"bytes,2,opt,name=token_type,json=tokenType,proto3" json:"token_type,omitempty"`
	ExpiresIn   int64  `protobuf:"varint,3,opt,name=expires_in,json=expiresIn,proto3" json:"expires_in,omitempty"`
}

func (m *RegisterRequest) Reset()                      { *m = RegisterRequest{} }
func (m *LoginRequest) Reset()                         { *m = LoginRequest{} }
func (m *AuthResponse) Reset()                         { *m = AuthResponse{} }
func (m *RegisterRequest) String() string              { return oldproto.CompactTextString(m) }
func (m *LoginRequest) String() string                 { return oldproto.CompactTextString(m) }
func (m *AuthResponse) String() string                 { return oldproto.CompactTextString(m) }
func (*RegisterRequest) ProtoMessage()                 {}
func (*LoginRequest) ProtoMessage()                    {}
func (*AuthResponse) ProtoMessage()                    {}
func (m *RegisterRequest) Descriptor() ([]byte, []int) { return fileDescriptor, []int{0} }
func (m *LoginRequest) Descriptor() ([]byte, []int)    { return fileDescriptor, []int{1} }
func (m *AuthResponse) Descriptor() ([]byte, []int)    { return fileDescriptor, []int{2} }
func (m *RegisterRequest) GetEmail() string {
	if m != nil {
		return m.Email
	}
	return ""
}
func (m *RegisterRequest) GetPassword() string {
	if m != nil {
		return m.Password
	}
	return ""
}
func (m *LoginRequest) GetEmail() string {
	if m != nil {
		return m.Email
	}
	return ""
}
func (m *LoginRequest) GetPassword() string {
	if m != nil {
		return m.Password
	}
	return ""
}
func (m *AuthResponse) GetAccessToken() string {
	if m != nil {
		return m.AccessToken
	}
	return ""
}
func (m *AuthResponse) GetTokenType() string {
	if m != nil {
		return m.TokenType
	}
	return ""
}
func (m *AuthResponse) GetExpiresIn() int64 {
	if m != nil {
		return m.ExpiresIn
	}
	return 0
}
func field(name string, n int32, typ descriptor.FieldDescriptorProto_Type) *descriptor.FieldDescriptorProto {
	return &descriptor.FieldDescriptorProto{Name: oldproto.String(name), Number: oldproto.Int32(n), Type: typ.Enum(), Label: descriptor.FieldDescriptorProto_LABEL_OPTIONAL.Enum()}
}
func buildDescriptor() []byte {
	pkg := "auth.v1"
	syntax := "proto3"
	fd := &descriptor.FileDescriptorProto{
		Name: oldproto.String("proto/auth/v1/auth.proto"), Package: &pkg, Syntax: &syntax,
		MessageType: []*descriptor.DescriptorProto{
			{Name: oldproto.String("RegisterRequest"), Field: []*descriptor.FieldDescriptorProto{
				field("email", 1, descriptor.FieldDescriptorProto_TYPE_STRING), field("password", 2, descriptor.FieldDescriptorProto_TYPE_STRING)}},
			{Name: oldproto.String("LoginRequest"), Field: []*descriptor.FieldDescriptorProto{
				field("email", 1, descriptor.FieldDescriptorProto_TYPE_STRING), field("password", 2, descriptor.FieldDescriptorProto_TYPE_STRING)}},
			{Name: oldproto.String("AuthResponse"), Field: []*descriptor.FieldDescriptorProto{
				field("access_token", 1, descriptor.FieldDescriptorProto_TYPE_STRING), field("token_type", 2, descriptor.FieldDescriptorProto_TYPE_STRING), field("expires_in", 3, descriptor.FieldDescriptorProto_TYPE_INT64)}},
		},
	}
	raw, err := oldproto.Marshal(fd)
	if err != nil {
		panic(err)
	}
	var compressed bytes.Buffer
	zipper := gzip.NewWriter(&compressed)
	if _, err := zipper.Write(raw); err != nil {
		panic(err)
	}
	if err := zipper.Close(); err != nil {
		panic(err)
	}
	raw = compressed.Bytes()
	oldproto.RegisterFile("proto/auth/v1/auth.proto", raw)
	oldproto.RegisterType((*RegisterRequest)(nil), "auth.v1.RegisterRequest")
	oldproto.RegisterType((*LoginRequest)(nil), "auth.v1.LoginRequest")
	oldproto.RegisterType((*AuthResponse)(nil), "auth.v1.AuthResponse")
	return raw
}

var fileDescriptor = buildDescriptor()
