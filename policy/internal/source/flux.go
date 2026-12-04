package source

import (
	"encoding/csv"
	"io"
	"strings"
	"time"

	"nrtric/policy/internal/model"
)

// ParseFluxCSV reads an annotated Flux CSV body into one sample per
// measurement, table, and timestamp. _field/_value pairs become Fields.
func ParseFluxCSV(r io.Reader) ([]model.Sample, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true

	var header []string
	groups := map[string]*model.Sample{}
	var order []string

	for {
		rec, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) == 0 {
			continue
		}
		if strings.HasPrefix(rec[0], "#") {
			continue
		}
		if header == nil {
			header = rec
			continue
		}
		row := map[string]string{}
		for i, name := range header {
			if i >= len(rec) || name == "" || name == "result" {
				continue
			}
			row[name] = rec[i]
		}
		if row["_field"] == "" {
			continue
		}
		key := row["table"] + "|" + row["_measurement"] + "|" + row["_time"]
		sample := groups[key]
		if sample == nil {
			when, _ := time.Parse(time.RFC3339Nano, row["_time"])
			sample = &model.Sample{
				Measurement: row["_measurement"],
				Time:        when,
				Fields:      map[string]string{},
			}
			groups[key] = sample
			order = append(order, key)
		}
		sample.Fields[row["_field"]] = row["_value"]
		if sample.CellID == "" {
			sample.CellID = cellOf(sample.Fields)
		}
	}

	out := make([]model.Sample, 0, len(order))
	for _, key := range order {
		out = append(out, *groups[key])
	}
	return out, nil
}

func cellOf(fields map[string]string) string {
	for _, name := range []string{"cellID", "cellId", "CellID"} {
		if fields[name] != "" {
			return fields[name]
		}
	}
	return ""
}
