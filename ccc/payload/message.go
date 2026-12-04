package payload

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	StyleAsm    = 2
	StyleOnOff  = 3
	PlmnID      = "111"
	CccOID      = "1.3.6.1.4.1.53148.1.2.2.4"
	StructAsm   = "AsmMode"
	StructOnOff = "CellOnOff"
)

// Header is the UTF-8 JSON placed in RICcontrolHeader.
func Header(style int) ([]byte, error) {
	if style != StyleAsm && style != StyleOnOff {
		return nil, fmt.Errorf("style %d is not ASM or on/off", style)
	}
	body := struct {
		Format1 struct {
			Style int `json:"ric_style_type"`
		} `json:"format1"`
	}{}
	body.Format1.Style = style
	return json.Marshal(body)
}

type command struct {
	style int
	name  string
	attrs interface{}
}

// Command builds one format-2 control message for a single cell.
// asmMode and administrativeState are mutually exclusive.
func Command(cellID string, asmMode int32, administrativeState string) (style int, message []byte, err error) {
	cellID = strings.TrimSpace(cellID)
	if !decimalCellID(cellID) {
		return 0, nil, fmt.Errorf("cellId must be the decimal cell id string")
	}
	admin := strings.TrimSpace(administrativeState)
	hasAdmin := admin != ""
	hasAsm := asmMode != 0
	if hasAdmin == hasAsm {
		return 0, nil, fmt.Errorf("set either asmMode 1..6 or administrativeState")
	}

	var cmd command
	if hasAsm {
		if asmMode < 1 || asmMode > 6 {
			return 0, nil, fmt.Errorf("asmMode %d is outside 1..6", asmMode)
		}
		cmd = command{style: StyleAsm, name: StructAsm, attrs: struct {
			AsmMode int32 `json:"asmMode"`
		}{asmMode}}
	} else {
		if !adminAllowed(admin) {
			return 0, nil, fmt.Errorf("administrativeState %q is not an on/off value", admin)
		}
		cmd = command{style: StyleOnOff, name: StructOnOff, attrs: struct {
			State string `json:"administrativeState"`
		}{admin}}
	}

	msg := struct {
		Format int `json:"format"`
		Cells  []struct {
			CellGlobalID struct {
				NRCGI struct {
					PLMN string `json:"pLMNIdentity"`
					NR   string `json:"nRCellIdentity"`
				} `json:"nR-CGI"`
			} `json:"cellGlobalId"`
			Structs []struct {
				Name  string      `json:"ranConfigurationStructureName"`
				Attrs interface{} `json:"newValuesOfAttributes"`
			} `json:"listOfConfigurationStructures"`
		} `json:"listOfCellsControlled"`
	}{Format: 2}
	var cell struct {
		CellGlobalID struct {
			NRCGI struct {
				PLMN string `json:"pLMNIdentity"`
				NR   string `json:"nRCellIdentity"`
			} `json:"nR-CGI"`
		} `json:"cellGlobalId"`
		Structs []struct {
			Name  string      `json:"ranConfigurationStructureName"`
			Attrs interface{} `json:"newValuesOfAttributes"`
		} `json:"listOfConfigurationStructures"`
	}
	cell.CellGlobalID.NRCGI.PLMN = PlmnID
	cell.CellGlobalID.NRCGI.NR = cellID
	cell.Structs = append(cell.Structs, struct {
		Name  string      `json:"ranConfigurationStructureName"`
		Attrs interface{} `json:"newValuesOfAttributes"`
	}{Name: cmd.name, Attrs: cmd.attrs})
	msg.Cells = append(msg.Cells, cell)

	raw, err := json.Marshal(msg)
	if err != nil {
		return 0, nil, err
	}
	return cmd.style, raw, nil
}

func decimalCellID(id string) bool {
	if id == "" {
		return false
	}
	for _, c := range id {
		if c < '0' || c > '9' {
			return false
		}
	}
	return id == "0" || id[0] != '0'
}

func adminAllowed(state string) bool {
	switch strings.ToLower(state) {
	case "off", "locked", "shuttingdown", "0", "false", "on", "unlocked", "1", "true":
		return true
	default:
		return false
	}
}
