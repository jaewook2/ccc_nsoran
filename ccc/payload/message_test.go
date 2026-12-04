package payload

import (
	"encoding/json"
	"testing"
)

func TestHeader(t *testing.T) {
	raw, err := Header(StyleAsm)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"format1":{"ric_style_type":2}}` {
		t.Fatalf("asm header %s", raw)
	}
	raw, err = Header(StyleOnOff)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"format1":{"ric_style_type":3}}` {
		t.Fatalf("on/off header %s", raw)
	}
}

func TestAsmMessage(t *testing.T) {
	style, raw, err := Command("3", 4, "")
	if err != nil {
		t.Fatal(err)
	}
	if style != StyleAsm {
		t.Fatalf("style %d", style)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["format"] != float64(2) {
		t.Fatalf("format %v", got["format"])
	}
	cells := got["listOfCellsControlled"].([]interface{})
	cell := cells[0].(map[string]interface{})
	cgi := cell["cellGlobalId"].(map[string]interface{})["nR-CGI"].(map[string]interface{})
	if cgi["pLMNIdentity"] != "111" || cgi["nRCellIdentity"] != "3" {
		t.Fatalf("cgi %v", cgi)
	}
	st := cell["listOfConfigurationStructures"].([]interface{})[0].(map[string]interface{})
	if st["ranConfigurationStructureName"] != "AsmMode" {
		t.Fatal(st)
	}
	if st["newValuesOfAttributes"].(map[string]interface{})["asmMode"] != float64(4) {
		t.Fatal(st)
	}
}

func TestOnOffMessage(t *testing.T) {
	style, raw, err := Command("2", 0, "off")
	if err != nil {
		t.Fatal(err)
	}
	if style != StyleOnOff {
		t.Fatalf("style %d", style)
	}
	if !json.Valid(raw) {
		t.Fatal(string(raw))
	}
	var got map[string]interface{}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	st := got["listOfCellsControlled"].([]interface{})[0].(map[string]interface{})["listOfConfigurationStructures"].([]interface{})[0].(map[string]interface{})
	if st["ranConfigurationStructureName"] != "CellOnOff" {
		t.Fatal(st)
	}
	if st["newValuesOfAttributes"].(map[string]interface{})["administrativeState"] != "off" {
		t.Fatal(st)
	}
}

func TestRejects(t *testing.T) {
	cases := []struct {
		cell  string
		mode  int32
		state string
	}{
		{"", 1, ""},
		{"02", 1, ""},
		{"3", 0, ""},
		{"3", 7, ""},
		{"3", 1, "off"},
		{"3", 0, "sleep"},
	}
	for _, tc := range cases {
		if _, _, err := Command(tc.cell, tc.mode, tc.state); err == nil {
			t.Fatalf("accepted %+v", tc)
		}
	}
	for _, state := range []string{"OFF", "Locked", "shuttingdown", "0", "false", "on", "Unlocked", "1", "true"} {
		if _, _, err := Command("2", 0, state); err != nil {
			t.Fatalf("%s: %v", state, err)
		}
	}
}
