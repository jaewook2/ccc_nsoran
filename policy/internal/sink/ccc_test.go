package sink

import (
	"testing"

	"nrtric/policy/internal/model"
)

func TestCccRequestRejectsEmptyCommand(t *testing.T) {
	_, err := cccRequest(model.Policy{CellID: "2", Params: map[string]string{}})
	if err == nil {
		t.Fatal("empty command")
	}
}

func TestCccRequestOneField(t *testing.T) {
	req, err := cccRequest(model.Policy{
		CellID: "2",
		Params: map[string]string{"asmMode": "4"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.CellId != "2" || req.AsmMode != 4 || req.AdministrativeState != "" {
		t.Fatalf("%+v", req)
	}
	if _, err := cccRequest(model.Policy{
		CellID: "2",
		Params: map[string]string{"asmMode": "4", "administrativeState": "off"},
	}); err == nil {
		t.Fatal("both fields")
	}
}
