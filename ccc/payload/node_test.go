package payload

import (
	"encoding/base64"
	"encoding/hex"
	"testing"
)

func TestNbIdMatchesAsciiCell(t *testing.T) {
	if !NbIdMatchesCell("32000000", "2") {
		t.Fatal("ascii 2 in four bytes")
	}
	if !NbIdMatchesCell("00110010000000000000000000000000", "2") {
		t.Fatal("e2mgr bit string for ascii 2")
	}
	if !NbIdMatchesCell("31300000", "10") {
		t.Fatal("ascii 10")
	}
	if NbIdMatchesCell("00000002", "2") {
		t.Fatal("integer 2 is not the setup gNB ID encoding")
	}
	if NbIdMatchesCell("3201", "2") {
		t.Fatal("trailing non-zero byte")
	}
	if !NbIdMatchesCell("2", "2") {
		t.Fatal("plain cell id")
	}
}

const bothStyles = `{
  "ranFunctionName": {
    "ranFunctionShortName": "E2SM-CCC",
    "ranFunctionServiceModelOID": "1.3.6.1.4.1.53148.1.2.2.4",
    "ranFunctionDescription": "Cell Configuration and Control",
    "ranFunctionInstance": 1
  },
  "ricServices": {
    "controlService": {
      "listOfSupportedControlStyles": [
        {"ricControlStyleType": 2, "ricControlStyleName": "ASM Mode"},
        {"ricControlStyleType": 3, "ricControlStyleName": "Cell On Off"}
      ]
    }
  }
}`

func TestParseAndSelect(t *testing.T) {
	body := []byte(`{
	  "ranName": "gnb_2",
	  "connectionStatus": "CONNECTED",
	  "nodeType": "GNB",
	  "globalNbId": {"plmnId": "111", "nbId": "32000000"},
	  "gnb": {"ranFunctions": [
	    {"ranFunctionId": 2, "ranFunctionOid": "1.3.6.1.4.1.53148.1.2.2.2", "ranFunctionDefinition": "kpm"},
	    {"ranFunctionId": 4, "ranFunctionOid": "1.3.6.1.4.1.53148.1.2.2.4", "ranFunctionDefinition": ` + quote(bothStyles) + `}
	  ]}
	}`)
	node, err := ParseE2mgrNode(body)
	if err != nil {
		t.Fatal(err)
	}
	if node.FuncID != 4 || !node.Styles[2] || !node.Styles[3] {
		t.Fatalf("%+v", node)
	}
	got, err := Select([]Node{node}, "2", "", StyleAsm)
	if err != nil || got.RanName != "gnb_2" {
		t.Fatal(err, got)
	}

	asmOnly := []byte(`{"ranFunctionName":{"ranFunctionServiceModelOID":"1.3.6.1.4.1.53148.1.2.2.4"},"ricServices":{"controlService":{"listOfSupportedControlStyles":[{"ricControlStyleType":2}]}}}`)
	only, err := ParseE2mgrNode([]byte(`{
	  "ranName": "gnb_3",
	  "connectionStatus": "CONNECTED",
	  "nodeType": "GNB",
	  "globalNbId": {"plmnId": "111", "nbId": "33000000"},
	  "gnb": {"ranFunctions": [{"ranFunctionId": 4, "ranFunctionOid": "1.3.6.1.4.1.53148.1.2.2.4", "ranFunctionDefinition": "` + base64.StdEncoding.EncodeToString(asmOnly) + `"}]}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Select([]Node{only}, "3", "", StyleOnOff); err == nil {
		t.Fatal("style 3 was not advertised")
	}
	if _, err := Select([]Node{only}, "3", "", StyleAsm); err != nil {
		t.Fatal(err)
	}

	// Pad so the hex length is a multiple of 4. encoding/base64 then accepts
	// the hex digits and would hide ricControlStyleType 2.
	hexJSON := bothStyles
	if len(hexJSON)%2 != 0 {
		hexJSON += " "
	}
	encoded := hex.EncodeToString([]byte(hexJSON))
	if _, err := base64.StdEncoding.DecodeString(encoded); err != nil {
		t.Fatal("fixture must be accepted by base64 so the hex-first path is tested")
	}
	fromHex, err := ParseE2mgrNode([]byte(`{
	  "ranName": "gnb_131_313_32000000",
	  "connectionStatus": "CONNECTED",
	  "nodeType": "GNB",
	  "globalNbId": {"plmnId": "313131", "nbId": "00110010000000000000000000000000"},
	  "gnb": {"ranFunctions": [
	    {"ranFunctionId": 2, "ranFunctionOid": "1.3.6.1.4.1.53148.1.2.2.2", "ranFunctionDefinition": "6b706d"},
	    {"ranFunctionId": 4, "ranFunctionOid": "1.3.6.1.4.1.53148.1.2.2.4", "ranFunctionDefinition": "` + encoded + `"}
	  ]}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if fromHex.FuncID != 4 || !fromHex.Styles[2] || !fromHex.Styles[3] {
		t.Fatalf("hex definition: %+v", fromHex)
	}
	if _, err := Select([]Node{fromHex}, "2", "", StyleAsm); err != nil {
		t.Fatal(err)
	}

	enb, err := ParseE2mgrNode([]byte(`{
	  "ranName": "enb_1",
	  "connectionStatus": "CONNECTED",
	  "nodeType": "ENB",
	  "globalNbId": {"plmnId": "111", "nbId": "31000000"},
	  "gnb": {"ranFunctions": [{"ranFunctionId": 4, "ranFunctionOid": "1.3.6.1.4.1.53148.1.2.2.4", "ranFunctionDefinition": ` + quote(bothStyles) + `}]}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if enb.FuncID != 0 {
		t.Fatal("LTE eNB must not be a CCC target")
	}
}

func quote(s string) string {
	b, _ := jsonMarshalString(s)
	return string(b)
}

func jsonMarshalString(s string) ([]byte, error) {
	return jsonRaw(s), nil
}

func jsonRaw(s string) []byte {
	b, err := marshalString(s)
	if err != nil {
		panic(err)
	}
	return b
}
