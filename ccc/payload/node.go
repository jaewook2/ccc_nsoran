package payload

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// Node is one E2 gNB after the CCC function has been read from its setup record.
type Node struct {
	RanName   string
	PlmnID    string
	NbID      string
	FuncID    int
	Styles    map[int]bool
	Connected bool
}

// NbIdMatchesCell reports whether the E2 Setup gNB ID bytes are the cell id
// decimal string copied from the front, with any remaining bytes zero.
// The gNB ID is a node-selection hint. It is not the JSON nRCellIdentity.
func NbIdMatchesCell(nbID, cellID string) bool {
	cellID = strings.TrimSpace(cellID)
	nbID = strings.TrimSpace(nbID)
	if cellID == "" || nbID == "" {
		return false
	}
	want := []byte(cellID)
	var candidates [][]byte
	// e2mgr globalNbId.nbId is the setup bytes as an MSB-first bit string.
	if bits, ok := bitsToBytes(nbID); ok {
		candidates = append(candidates, bits)
	}
	if raw, err := hex.DecodeString(nbID); err == nil && len(raw) > 0 {
		candidates = append(candidates, raw)
	}
	candidates = append(candidates, []byte(nbID))
	for _, raw := range candidates {
		if bytes.HasPrefix(raw, want) && allZero(raw[len(want):]) {
			return true
		}
	}
	return false
}

func bitsToBytes(s string) ([]byte, bool) {
	if len(s) < 8 || len(s)%8 != 0 {
		return nil, false
	}
	out := make([]byte, len(s)/8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '0':
		case '1':
			out[i/8] |= 1 << uint(7-i%8)
		default:
			return nil, false
		}
	}
	return out, true
}

func allZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

type e2mgrNode struct {
	RanName          string `json:"ranName"`
	ConnectionStatus string `json:"connectionStatus"`
	NodeType         string `json:"nodeType"`
	GlobalNbID       struct {
		PlmnID string `json:"plmnId"`
		NbID   string `json:"nbId"`
	} `json:"globalNbId"`
	Gnb struct {
		RanFunctions []ranFunction `json:"ranFunctions"`
	} `json:"gnb"`
}

type ranFunction struct {
	RanFunctionID         int    `json:"ranFunctionId"`
	RanFunctionDefinition string `json:"ranFunctionDefinition"`
	RanFunctionOid        string `json:"ranFunctionOid"`
}

type cccDefinition struct {
	RanFunctionName struct {
		OID string `json:"ranFunctionServiceModelOID"`
	} `json:"ranFunctionName"`
	RicServices struct {
		ControlService struct {
			Styles []struct {
				Type int `json:"ricControlStyleType"`
			} `json:"listOfSupportedControlStyles"`
		} `json:"controlService"`
	} `json:"ricServices"`
}

// ParseE2mgrNode reads one e2mgr /v1/nodeb response.
// A node without the CCC OID is returned with FuncID 0.
func ParseE2mgrNode(body []byte) (Node, error) {
	var raw e2mgrNode
	if err := json.Unmarshal(body, &raw); err != nil {
		return Node{}, err
	}
	if raw.RanName == "" && len(raw.Gnb.RanFunctions) == 0 {
		alt, ok := parsePascalNode(body)
		if ok {
			raw = alt
		}
	}
	node := Node{
		RanName:   raw.RanName,
		PlmnID:    raw.GlobalNbID.PlmnID,
		NbID:      raw.GlobalNbID.NbID,
		Styles:    map[int]bool{},
		Connected: connected(raw.ConnectionStatus),
	}
	if strings.EqualFold(raw.NodeType, "ENB") || strings.EqualFold(raw.NodeType, "eNB") {
		return node, nil
	}
	for _, fn := range raw.Gnb.RanFunctions {
		styles, _, ok := cccStyles(fn)
		if !ok || fn.RanFunctionID <= 0 {
			continue
		}
		node.FuncID = fn.RanFunctionID
		node.Styles = styles
		break
	}
	return node, nil
}

func parsePascalNode(body []byte) (e2mgrNode, bool) {
	var raw struct {
		RanName          string
		ConnectionStatus string
		NodeType         string
		GlobalNbId       struct {
			PlmnId string
			NbId   string
		}
		Gnb struct {
			RanFunctions []struct {
				RanFunctionId         int
				RanFunctionDefinition string
				RanFunctionOid        string
			}
		}
	}
	if err := json.Unmarshal(body, &raw); err != nil || raw.RanName == "" {
		return e2mgrNode{}, false
	}
	out := e2mgrNode{
		RanName:          raw.RanName,
		ConnectionStatus: raw.ConnectionStatus,
		NodeType:         raw.NodeType,
	}
	out.GlobalNbID.PlmnID = raw.GlobalNbId.PlmnId
	out.GlobalNbID.NbID = raw.GlobalNbId.NbId
	for _, fn := range raw.Gnb.RanFunctions {
		out.Gnb.RanFunctions = append(out.Gnb.RanFunctions, ranFunction{
			RanFunctionID:         fn.RanFunctionId,
			RanFunctionDefinition: fn.RanFunctionDefinition,
			RanFunctionOid:        fn.RanFunctionOid,
		})
	}
	return out, true
}

func connected(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "", "CONNECTED", "1":
		return true
	default:
		return false
	}
}

func cccStyles(fn ranFunction) (map[int]bool, string, bool) {
	if fn.RanFunctionOid != "" && fn.RanFunctionOid != CccOID {
		return nil, "", false
	}
	defBytes := definitionBytes(fn.RanFunctionDefinition)
	if len(defBytes) == 0 || defBytes[0] != '{' {
		if fn.RanFunctionOid != CccOID {
			return nil, "", false
		}
		return map[int]bool{}, "", true
	}
	var def cccDefinition
	if err := json.Unmarshal(defBytes, &def); err != nil {
		if fn.RanFunctionOid == CccOID {
			return map[int]bool{}, "", true
		}
		return nil, "", false
	}
	oid := def.RanFunctionName.OID
	if oid == "" {
		oid = fn.RanFunctionOid
	}
	if oid != CccOID {
		return nil, "", false
	}
	styles := map[int]bool{}
	for _, style := range def.RicServices.ControlService.Styles {
		styles[style.Type] = true
	}
	return styles, oid, true
}

func definitionBytes(s string) []byte {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "{") {
		return []byte(s)
	}
	// e2mgr stores the setup octet string as hex. Those characters are also
	// valid base64, so a hex string whose length is a multiple of 4 must be
	// decoded as hex before base64 is tried.
	if isHex(s) {
		if raw, err := hex.DecodeString(s); err == nil && len(raw) > 0 {
			return raw
		}
	}
	if raw, err := base64.StdEncoding.DecodeString(s); err == nil && len(raw) > 0 {
		return raw
	}
	return []byte(s)
}

func isHex(s string) bool {
	if len(s) < 2 || len(s)%2 != 0 {
		return false
	}
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
		case c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
		default:
			return false
		}
	}
	return true
}

// Select picks the single connected gNB whose setup advertises the style
// and whose gNB ID matches the cell id. ranName limits the search when set.
func Select(nodes []Node, cellID, ranName string, style int) (Node, error) {
	ranName = strings.TrimSpace(ranName)
	var matched []Node
	var reasons []string
	for _, node := range nodes {
		if ranName != "" && node.RanName != ranName {
			continue
		}
		if !node.Connected {
			reasons = append(reasons, node.RanName+" not connected")
			continue
		}
		if node.FuncID == 0 {
			reasons = append(reasons, node.RanName+" has no CCC function")
			continue
		}
		if !node.Styles[style] {
			reasons = append(reasons, fmt.Sprintf("%s does not advertise style %d", node.RanName, style))
			continue
		}
		if !NbIdMatchesCell(node.NbID, cellID) {
			reasons = append(reasons, fmt.Sprintf("%s gNB ID %s does not match cell %s", node.RanName, node.NbID, cellID))
			continue
		}
		matched = append(matched, node)
	}
	if len(matched) == 1 {
		return matched[0], nil
	}
	if len(matched) == 0 {
		if len(reasons) == 0 {
			return Node{}, fmt.Errorf("no E2 node for cell %s", cellID)
		}
		return Node{}, fmt.Errorf("no CCC node for cell %s: %s", cellID, strings.Join(reasons, "; "))
	}
	names := make([]string, len(matched))
	for i, node := range matched {
		names[i] = node.RanName
	}
	return Node{}, fmt.Errorf("cell %s matched more than one CCC node: %s", cellID, strings.Join(names, ", "))
}
