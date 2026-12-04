package payload

import "encoding/json"

func marshalString(s string) ([]byte, error) {
	return json.Marshal(s)
}
