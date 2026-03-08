package model

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Specs represents product specifications as a map
type Specs map[string]string

// Scan implements sql.Scanner to decode JSON specs from database
func (s *Specs) Scan(src any) error {
	if s == nil {
		return fmt.Errorf("nil Specs receiver")
	}

	switch v := src.(type) {
	case nil:
		*s = Specs{}
		return nil
	case string:
		return s.decode([]byte(v))
	case []byte:
		return s.decode(v)
	default:
		return fmt.Errorf("unsupported specs source type: %T", src)
	}
}

func (s *Specs) decode(raw []byte) error {
	if strings.TrimSpace(string(raw)) == "" {
		*s = Specs{}
		return nil
	}

	decoded := make(map[string]string)
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}

	*s = Specs(decoded)
	return nil
}
