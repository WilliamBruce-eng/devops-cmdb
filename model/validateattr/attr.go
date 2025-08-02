package validateattr

import "encoding/json"

type Column struct {
	Span int               `json:"span"`
	List []json.RawMessage `json:"list"`
}
type List struct {
	Type    string          `json:"type"`
	Label   string          `json:"label"`
	Icon    string          `json:"icon"`
	Columns []Column        `json:"columns"`
	Option  json.RawMessage `json:"option"`
	Key     string          `json:"key"`
}
type Attr struct {
	Listinfo []List          `json:"list"`
	Desc     json.RawMessage `json:"desc"`
	Config   json.RawMessage `json:"config"`
}
