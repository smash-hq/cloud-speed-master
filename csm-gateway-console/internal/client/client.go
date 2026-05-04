package client

import (
	"csm-protocol/pb"

	"google.golang.org/grpc"
)

// Clients 所有 gRPC 客户端的集合
// Handler 可以通过这个结构体访问任意服务的 gRPC client
type Clients struct {
	UserService              pb.UserServiceClient
	RoleService              pb.RoleServiceClient
	UserRoleService          pb.UserRoleServiceClient
	PolicyService            pb.PolicyServiceClient
	RolePolicyService        pb.RolePolicyServiceClient
	UserGroupService         pb.UserGroupServiceClient
	UserGroupRelationService pb.UserGroupRelationServiceClient
	UserSysSettingService    pb.SysSettingServiceClient

	NotifyService   pb.NotifyServiceClient
	BillingService  pb.BillingServiceClient
	ResourceService pb.ResourceServiceClient
}

// NewClients 创建所有 gRPC 客户端集合
func NewClients(
	userConn, notifyConn, billingConn, resourceConn *grpc.ClientConn,
) *Clients {
	return &Clients{
		UserService:              pb.NewUserServiceClient(userConn),
		RoleService:              pb.NewRoleServiceClient(userConn),
		UserRoleService:          pb.NewUserRoleServiceClient(userConn),
		PolicyService:            pb.NewPolicyServiceClient(userConn),
		RolePolicyService:        pb.NewRolePolicyServiceClient(userConn),
		UserGroupService:         pb.NewUserGroupServiceClient(userConn),
		UserGroupRelationService: pb.NewUserGroupRelationServiceClient(userConn),
		UserSysSettingService:    pb.NewSysSettingServiceClient(userConn),

		NotifyService:   pb.NewNotifyServiceClient(notifyConn),
		BillingService:  pb.NewBillingServiceClient(billingConn),
		ResourceService: pb.NewResourceServiceClient(resourceConn),
	}
}

// ClientOption 客户端配置选项
type ClientOption func(*Clients)

// WithUserService 设置 UserService
func WithUserService(conn *grpc.ClientConn) ClientOption {
	return func(c *Clients) {
		c.UserService = pb.NewUserServiceClient(conn)
	}
}

// WithNotifyService 设置 NotifyService
func WithNotifyService(conn *grpc.ClientConn) ClientOption {
	return func(c *Clients) {
		c.NotifyService = pb.NewNotifyServiceClient(conn)
	}
}

// WithBillingService 设置 BillingService
func WithBillingService(conn *grpc.ClientConn) ClientOption {
	return func(c *Clients) {
		c.BillingService = pb.NewBillingServiceClient(conn)
	}
}

// WithResourceService 设置 ResourceService
func WithResourceService(conn *grpc.ClientConn) ClientOption {
	return func(c *Clients) {
		c.ResourceService = pb.NewResourceServiceClient(conn)
	}
}

// NewClientsWithOptions 通过选项创建客户端集合
func NewClientsWithOptions(opts ...ClientOption) *Clients {
	c := &Clients{}
	for _, opt := range opts {
		opt(c)
	}
	return c
}
