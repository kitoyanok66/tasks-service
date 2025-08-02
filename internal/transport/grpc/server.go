package grpc

import (
	"fmt"
	"net"

	taskpb "github.com/kitoyanok66/pantelapet-prot/proto/task"
	userpb "github.com/kitoyanok66/pantelapet-prot/proto/user"
	"github.com/kitoyanok66/tasks-service/internal/task"
	"google.golang.org/grpc"
)

func RunGRPC(svc task.TaskService, uc userpb.UserServiceClient) error {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	grpcServer := grpc.NewServer()
	taskpb.RegisterTaskServiceServer(grpcServer, NewHandler(svc, uc))

	fmt.Println("gRPC server is running on port 50052")
	return grpcServer.Serve(lis)
}
