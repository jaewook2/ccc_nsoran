package sink

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/grpc"

	"nrtric/policy/internal/cccapi"
	"nrtric/policy/internal/model"
)

// cccSink maps a generic policy onto the CCC xApp gRPC request.
// asmMode and administrativeState are mutually exclusive, matching that xApp.
type cccSink struct {
	client cccapi.MsgCommClient
}

func (s cccSink) Apply(ctx context.Context, policy model.Policy) error {
	req, err := cccRequest(policy)
	if err != nil {
		return err
	}
	rsp, err := s.client.SendCccControl(ctx, req)
	if err != nil {
		return err
	}
	if rsp.GetRspCode() != 0 {
		return fmt.Errorf("ccc rsp %d: %s", rsp.GetRspCode(), rsp.GetDescription())
	}
	return nil
}

func cccRequest(policy model.Policy) (*cccapi.CccControlReq, error) {
	req := &cccapi.CccControlReq{
		CellId:              policy.CellID,
		AdministrativeState: strings.TrimSpace(policy.Params["administrativeState"]),
		RanName:             strings.TrimSpace(policy.Params["ranName"]),
	}
	if raw := strings.TrimSpace(policy.Params["asmMode"]); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return nil, fmt.Errorf("asmMode %q: %s", raw, err)
		}
		req.AsmMode = int32(n)
	}
	if raw := strings.TrimSpace(policy.Params["ricRequestorId"]); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("ricRequestorId %q: %s", raw, err)
		}
		req.RicRequestorId = n
	}
	if req.CellId == "" {
		return nil, fmt.Errorf("policy cell id is empty")
	}
	if req.AsmMode != 0 && req.AdministrativeState != "" {
		return nil, fmt.Errorf("policy sets both asmMode and administrativeState")
	}
	if req.AsmMode == 0 && req.AdministrativeState == "" {
		return nil, fmt.Errorf("policy has no ccc command field")
	}
	return req, nil
}

func init() {
	Register("ccc", func(target string) (Sink, error) {
		if strings.TrimSpace(target) == "" {
			return nil, fmt.Errorf("ccc sink requires controls.cccAddress")
		}
		conn, err := grpc.Dial(target, grpc.WithInsecure())
		if err != nil {
			return nil, err
		}
		return cccSink{client: cccapi.NewMsgCommClient(conn)}, nil
	})
}
