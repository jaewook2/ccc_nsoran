package source

import (
	"strings"
	"testing"
)

func TestParseFluxCSVGroupsFields(t *testing.T) {
	body := `#datatype,string,long,dateTime:RFC3339,string,string,string
#group,false,false,false,false,true,true
#default,_result,,,,,
,result,table,_time,_value,_field,_measurement
,,0,2026-10-27T05:00:30Z,12,numActiveUes,cellMetrics_gNB
,,0,2026-10-27T05:00:30Z,2,cellID,cellMetrics_gNB
`
	got, err := ParseFluxCSV(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("samples %d", len(got))
	}
	if got[0].Measurement != "cellMetrics_gNB" || got[0].CellID != "2" {
		t.Fatalf("%+v", got[0])
	}
	if got[0].Fields["numActiveUes"] != "12" || got[0].Fields["cellID"] != "2" {
		t.Fatalf("%v", got[0].Fields)
	}
}

func TestParseFluxCSVEmpty(t *testing.T) {
	body := `#datatype,string,long
#group,false,false
#default,_result
,result,table
`
	got, err := ParseFluxCSV(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("%+v", got)
	}
}
