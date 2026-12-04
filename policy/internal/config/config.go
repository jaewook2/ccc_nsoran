package config

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"strings"
	"time"
)

type File struct {
	Controls Controls `json:"controls"`
}

type Controls struct {
	Service         string   `json:"service"`
	Sink            string   `json:"sink"`
	IntervalSeconds int      `json:"intervalSeconds"`
	Measurements    []string `json:"measurements"`
	Range           string   `json:"range"`
	InfluxURL       string   `json:"influxUrl"`
	InfluxOrg       string   `json:"influxOrg"`
	InfluxBucket    string   `json:"influxBucket"`
	InfluxToken     string   `json:"influxToken"`
	CccAddress      string   `json:"cccAddress"`
	HTTPPort        string   `json:"httpPort"`
}

func Load() (Controls, error) {
	path := os.Getenv("CFG_FILE")
	if path == "" {
		path = "/opt/ric/config/config-file.json"
	}
	body, err := ioutil.ReadFile(path)
	if err != nil {
		return Controls{}, err
	}
	var file File
	if err := json.Unmarshal(body, &file); err != nil {
		return Controls{}, err
	}
	c := file.Controls
	if c.Service == "" {
		c.Service = "observe"
	}
	if c.Sink == "" {
		c.Sink = "log"
	}
	if c.IntervalSeconds <= 0 {
		c.IntervalSeconds = 10
	}
	if c.InfluxURL == "" {
		c.InfluxURL = "http://ricplt-influxdb.ricplt:8086"
	}
	if c.InfluxOrg == "" {
		c.InfluxOrg = "my-org"
	}
	if c.InfluxBucket == "" {
		c.InfluxBucket = "kpimon"
	}
	if c.InfluxToken == "" {
		c.InfluxToken = "client"
	}
	if c.Range == "" {
		c.Range = "-1m"
	}
	if len(c.Measurements) == 0 {
		c.Measurements = []string{"cellMetrics_gNB", "UeMetrics_gNB"}
	}
	if c.HTTPPort == "" {
		c.HTTPPort = "8080"
	}
	if !strings.HasPrefix(c.HTTPPort, ":") {
		c.HTTPPort = ":" + c.HTTPPort
	}
	return c, nil
}

func (c Controls) Every() time.Duration {
	return time.Duration(c.IntervalSeconds) * time.Second
}
