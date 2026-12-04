package source

import (
	"context"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"nrtric/policy/internal/model"
)

// Influx reads KPIMON measurements from InfluxDB 2 over the Flux HTTP API.
type Influx struct {
	URL          string
	Org          string
	Bucket       string
	Token        string
	Measurements []string
	Range        string
	Client       *http.Client
}

func (in Influx) Read(ctx context.Context) ([]model.Sample, error) {
	if in.URL == "" || in.Org == "" || in.Bucket == "" {
		return nil, fmt.Errorf("influx url, org, and bucket are required")
	}
	span := in.Range
	if span == "" {
		span = "-1m"
	}
	var filters []string
	for _, name := range in.Measurements {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		filters = append(filters, fmt.Sprintf(`r._measurement == %q`, name))
	}
	query := fmt.Sprintf(`from(bucket:%q) |> range(start: %s)`, in.Bucket, span)
	if len(filters) > 0 {
		query += " |> filter(fn: (r) => " + strings.Join(filters, " or ") + ")"
	}

	endpoint := strings.TrimRight(in.URL, "/") + "/api/v2/query?org=" + url.QueryEscape(in.Org)
	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(query))
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)
	req.Header.Set("Authorization", "Token "+in.Token)
	req.Header.Set("Content-Type", "application/vnd.flux")
	req.Header.Set("Accept", "application/csv")

	client := in.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("influx query %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return ParseFluxCSV(strings.NewReader(string(body)))
}
