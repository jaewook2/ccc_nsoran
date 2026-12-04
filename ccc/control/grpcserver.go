package control

import (
	"context"
	"net"

	"gerrit.o-ran-sc.org/r/ric-plt/xapp-frame/pkg/xapp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	ccc "nrtric/protocol/grpc/ricmsgcommrpc/ccc"
)

type server struct{}

func (s *server) SendCccControl(ctx context.Context, req *ccc.CccControlReq) (*ccc.CccControlRsp, error) {
	code, text := gControl.handleCommand(req)
	xapp.Logger.Info("gRPC CCC rsp %d: %s", code, text)
	return &ccc.CccControlRsp{RspCode: code, Description: text}, nil
}

func StartGrpcServer() {
	port := xapp.Config.GetString("controls.grpcPort")
	if port == "" {
		port = "7778"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		xapp.Logger.Error("gRPC listen %s failed: %s", port, err)
		return
	}
	gs := grpc.NewServer()
	ccc.RegisterMsgCommServer(gs, &server{})
	reflection.Register(gs)
	healthpb.RegisterHealthServer(gs, health.NewServer())
	xapp.Logger.Info("CCC gRPC listening on %s", port)
	if err := gs.Serve(lis); err != nil {
		xapp.Logger.Error("gRPC serve failed: %s", err)
	}
}
