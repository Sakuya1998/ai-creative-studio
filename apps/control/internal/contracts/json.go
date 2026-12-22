package contracts

import "encoding/json"

func jsonUnmarshalEnvelope(raw []byte, target *Envelope) error {
	return json.Unmarshal(raw, target)
}
