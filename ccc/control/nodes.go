package control

import (
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gerrit.o-ran-sc.org/r/ric-plt/xapp-frame/pkg/xapp"
	"nrtric/payload"
)

func (c *Control) discover(ranName string) ([]payload.Node, error) {
	names, err := c.nodeNames(ranName)
	if err != nil {
		return nil, err
	}
	base := strings.TrimRight(xapp.Config.GetString("controls.e2mgrUrl"), "/")
	client := &http.Client{Timeout: 5 * time.Second}
	var nodes []payload.Node
	for _, name := range names {
		node, err := getNode(client, base, name)
		if err != nil {
			xapp.Logger.Error("e2mgr node %s: %s", name, err)
			continue
		}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("e2mgr returned no node records")
	}
	return nodes, nil
}

func (c *Control) nodeNames(ranName string) ([]string, error) {
	if strings.TrimSpace(ranName) != "" {
		return []string{strings.TrimSpace(ranName)}, nil
	}
	gnbs, err := xapp.Rnib.GetListGnbIds()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, gnb := range gnbs {
		if gnb.InventoryName == "" {
			continue
		}
		names = append(names, gnb.InventoryName)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("RNIB has no gNB")
	}
	xapp.Logger.Info("RNIB gNBs: %s", strings.Join(names, ", "))
	return names, nil
}

func getNode(client *http.Client, base, name string) (payload.Node, error) {
	link := base + "/v1/nodeb/" + url.PathEscape(name)
	resp, err := client.Get(link)
	if err != nil {
		return payload.Node{}, err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return payload.Node{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return payload.Node{}, fmt.Errorf("%s status %s", link, resp.Status)
	}
	node, err := payload.ParseE2mgrNode(body)
	if err != nil {
		return payload.Node{}, err
	}
	if node.RanName == "" {
		node.RanName = name
	}
	return node, nil
}
