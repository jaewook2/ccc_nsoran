package control

/*
#include <stdlib.h>
#include <e2ap/wrapper.h>
#cgo LDFLAGS: -le2apwrapper
#cgo CFLAGS: -I/usr/local/include/e2ap
*/
import "C"

import (
	"errors"
	"unsafe"
)

// E2ap encodes a normal E2AP RIC Control Request.
// The header and message arguments are copied into the E2AP octet strings as-is.
type E2ap struct{}

type ControlAckMsg struct {
	RequestID            int32
	InstanceID           int32
	FuncID               int32
	ControlOutcome       []byte
	ControlOutcomeLength int32
}

type ControlFailureMsg struct {
	RequestID            int32
	InstanceID           int32
	FuncID               int32
	CauseType            int32
	CauseValue           int64
	ControlOutcome       []byte
	ControlOutcomeLength int32
}

func (c *E2ap) SetRicControlRequestPayload(payload []byte, ricRequestorID uint16, ricInstanceID uint16, ranFunctionID uint16, ricControlHdr []byte, ricControlMsg []byte) ([]byte, error) {
	cptr := unsafe.Pointer(&payload[0])
	cptrHdr := unsafe.Pointer(&ricControlHdr[0])
	cptrMsg := unsafe.Pointer(&ricControlMsg[0])

	size := C.e2ap_encode_ric_control_request_message(cptr, C.size_t(len(payload)), C.long(ricRequestorID), C.long(ricInstanceID),
		C.long(ranFunctionID), cptrHdr, C.size_t(len(ricControlHdr)), cptrMsg, C.size_t(len(ricControlMsg)))
	if size < 0 {
		return nil, errors.New("e2ap wrapper could not encode RIC Control Request")
	}
	return C.GoBytes(cptr, (C.int(size)+7)/8), nil
}

func (c *E2ap) GetControlAckMsg(payload []byte) (*ControlAckMsg, error) {
	if len(payload) == 0 {
		return nil, errors.New("empty RIC Control Acknowledge")
	}
	cptr := unsafe.Pointer(&payload[0])
	decoded := C.e2ap_decode_ric_control_acknowledge_message(cptr, C.size_t(len(payload)))
	if decoded == nil {
		return nil, errors.New("e2ap wrapper could not decode RIC Control Acknowledge")
	}
	defer C.e2ap_free_decoded_ric_control_ack(decoded)

	msg := &ControlAckMsg{
		RequestID:            int32(decoded.requestorID),
		InstanceID:           int32(decoded.instanceID),
		FuncID:               int32(decoded.ranfunctionID),
		ControlOutcomeLength: int32(decoded.ricControlOutComeSize),
	}
	if decoded.ricControlOutComeSize > 0 && decoded.ricControlOutCome != nil {
		msg.ControlOutcome = C.GoBytes(unsafe.Pointer(decoded.ricControlOutCome), C.int(decoded.ricControlOutComeSize))
	}
	return msg, nil
}

func (c *E2ap) GetControlFailureMsg(payload []byte) (*ControlFailureMsg, error) {
	if len(payload) == 0 {
		return nil, errors.New("empty RIC Control Failure")
	}
	cptr := unsafe.Pointer(&payload[0])
	decoded := C.e2ap_decode_ric_control_failure_message(cptr, C.size_t(len(payload)))
	if decoded == nil {
		return nil, errors.New("e2ap wrapper could not decode RIC Control Failure")
	}
	defer C.e2ap_free_decoded_ric_control_failure(decoded)

	msg := &ControlFailureMsg{
		RequestID:            int32(decoded.requestorID),
		InstanceID:           int32(decoded.instanceID),
		FuncID:               int32(decoded.ranfunctionID),
		CauseType:            int32(decoded.causeType),
		CauseValue:           int64(decoded.causeValue),
		ControlOutcomeLength: int32(decoded.ricControlOutComeSize),
	}
	if decoded.ricControlOutComeSize > 0 && decoded.ricControlOutCome != nil {
		msg.ControlOutcome = C.GoBytes(unsafe.Pointer(decoded.ricControlOutCome), C.int(decoded.ricControlOutComeSize))
	}
	return msg, nil
}
