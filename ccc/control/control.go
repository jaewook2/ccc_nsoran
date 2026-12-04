package control

import (
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"gerrit.o-ran-sc.org/r/ric-plt/xapp-frame/pkg/xapp"
	"nrtric/payload"
	ccc "nrtric/protocol/grpc/ricmsgcommrpc/ccc"
)

const (
	ricControlReq     = 12040
	ricControlAck     = 12041
	ricControlFailure = 12042
	grpcSuccess       = 0
	grpcError         = -1
)

type Control struct {
	rcChan chan *xapp.RMRParams
	mu     sync.Mutex
	next   int
	wait   map[int]bool
}

var gControl *Control

func NewControl() *Control {
	logFile, err := os.OpenFile("/opt/ccc.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		log.SetOutput(os.Stderr)
	} else {
		log.SetOutput(logFile)
	}
	log.SetPrefix("[ccc] ")
	log.SetFlags(log.LstdFlags | log.LUTC)

	c := &Control{
		rcChan: make(chan *xapp.RMRParams, 200),
		next:   0,
		wait:   map[int]bool{},
	}
	gControl = c
	go StartGrpcServer()
	return c
}

func ReadyCB(i interface{}) {
	gControl = i.(*Control)
	xapp.Logger.SetLevel(xapp.Config.GetInt("controls.logLevel"))
	go gControl.loop()
}

func (c *Control) Run() {
	xapp.SetReadyCB(ReadyCB, c)
	xapp.Run(c)
}

func (c *Control) Consume(rp *xapp.RMRParams) (err error) {
	c.rcChan <- rp
	return nil
}

func (c *Control) loop() {
	for msg := range c.rcChan {
		switch msg.Mtype {
		case ricControlAck:
			c.handleAck(msg)
		case ricControlFailure:
			c.handleFailure(msg)
		default:
			xapp.Logger.Debug("ignore RMR type %d", msg.Mtype)
		}
	}
}

func (c *Control) handleCommand(req *ccc.CccControlReq) (int32, string) {
	if req == nil {
		return grpcError, "empty command"
	}
	style, message, err := payload.Command(req.CellId, req.AsmMode, req.AdministrativeState)
	if err != nil {
		return grpcError, err.Error()
	}
	header, err := payload.Header(style)
	if err != nil {
		return grpcError, err.Error()
	}
	nodes, err := c.discover(req.RanName)
	if err != nil {
		return grpcError, err.Error()
	}
	node, err := payload.Select(nodes, req.CellId, req.RanName, style)
	if err != nil {
		return grpcError, err.Error()
	}
	if node.FuncID <= 0 || node.FuncID > 65535 {
		return grpcError, fmt.Sprintf("RAN function id %d from setup is not usable", node.FuncID)
	}

	requestor := int(req.RicRequestorId)
	if requestor == 0 {
		requestor = xapp.Config.GetInt("controls.ricRequestorId")
	}
	if requestor <= 0 || requestor > 65535 {
		return grpcError, "ricRequestorId must be 1..65535"
	}
	instance := c.allocInstance()

	var e2ap E2ap
	buf := make([]byte, 4096)
	payloadBytes, err := e2ap.SetRicControlRequestPayload(buf, uint16(requestor), uint16(instance), uint16(node.FuncID), header, message)
	if err != nil {
		return grpcError, err.Error()
	}

	params := &xapp.RMRParams{}
	params.Mtype = ricControlReq
	params.SubId = -1
	params.Payload = payloadBytes
	params.PayloadLen = len(payloadBytes)
	params.Meid = &xapp.RMRMeid{PlmnID: node.PlmnID, EnbID: node.NbID, RanName: node.RanName}

	xapp.Logger.Info("CCC control cell %s style %d func %d node %s header %s message %s", req.CellId, style, node.FuncID, node.RanName, header, message)
	if !xapp.Rmr.Send(params, false) {
		return grpcError, "RMR send of RIC_CONTROL_REQ failed"
	}
	c.arm(instance)
	return grpcSuccess, fmt.Sprintf("sent RIC Control to %s func %d style %d cell %s requestor %d instance %d. ACK outcome is not the apply result", node.RanName, node.FuncID, style, req.CellId, requestor, instance)
}

func (c *Control) allocInstance() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	if c.next > 65535 {
		c.next = 1
	}
	return c.next
}

func (c *Control) arm(instance int) {
	c.mu.Lock()
	c.wait[instance] = true
	c.mu.Unlock()
	seconds := xapp.Config.GetInt("controls.controlAckTimer")
	if seconds <= 0 {
		seconds = 2
	}
	time.AfterFunc(time.Duration(seconds)*time.Second, func() {
		c.mu.Lock()
		pending := c.wait[instance]
		delete(c.wait, instance)
		c.mu.Unlock()
		if pending {
			xapp.Logger.Info("CCC instance %d: no RIC Control Acknowledge before timeout. This does not say whether the gNB applied the command", instance)
			log.Printf("instance %d timed out waiting for ACK", instance)
		}
	})
}

func (c *Control) take(instance int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.wait[instance] {
		return false
	}
	delete(c.wait, instance)
	return true
}

func (c *Control) handleAck(params *xapp.RMRParams) {
	var e2ap E2ap
	ack, err := e2ap.GetControlAckMsg(params.Payload)
	if err != nil {
		xapp.Logger.Error("RIC Control Acknowledge decode failed: %s", err)
		return
	}
	if !c.take(int(ack.InstanceID)) {
		xapp.Logger.Debug("RIC Control Acknowledge instance %d is not a CCC request", ack.InstanceID)
		return
	}
	xapp.Logger.Info("CCC ACK requestor %d instance %d func %d outcome %s. Outcome is not the apply result", ack.RequestID, ack.InstanceID, ack.FuncID, hex.EncodeToString(ack.ControlOutcome))
	log.Printf("ACK requestor %d instance %d func %d outcome %s", ack.RequestID, ack.InstanceID, ack.FuncID, hex.EncodeToString(ack.ControlOutcome))
}

func (c *Control) handleFailure(params *xapp.RMRParams) {
	var e2ap E2ap
	fail, err := e2ap.GetControlFailureMsg(params.Payload)
	if err != nil {
		xapp.Logger.Error("RIC Control Failure decode failed: %s", err)
		return
	}
	if !c.take(int(fail.InstanceID)) {
		return
	}
	xapp.Logger.Error("CCC Failure requestor %d instance %d func %d causeType %d cause %d", fail.RequestID, fail.InstanceID, fail.FuncID, fail.CauseType, fail.CauseValue)
	log.Printf("FAILURE requestor %d instance %d func %d causeType %d cause %d", fail.RequestID, fail.InstanceID, fail.FuncID, fail.CauseType, fail.CauseValue)
}
