package http

import (
	"bytes"
	"encoding/json"
)

// OptionalString supports "undefined vs null vs value" in PATCH payloads:
// - field omitted    => Set=false
// - field set to null => Set=true, Valid=false
// - field set to "x" => Set=true, Valid=true, Value="x"
type OptionalString struct {
	Set   bool
	Valid bool
	Value string
}

func (o *OptionalString) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(b, []byte("null")) {
		o.Valid = false
		o.Value = ""
		return nil
	}
	var v string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Valid = true
	o.Value = v
	return nil
}

type OptionalFloat64 struct {
	Set   bool
	Valid bool
	Value float64
}

func (o *OptionalFloat64) UnmarshalJSON(b []byte) error {
	o.Set = true
	if bytes.Equal(b, []byte("null")) {
		o.Valid = false
		o.Value = 0
		return nil
	}
	var v float64
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Valid = true
	o.Value = v
	return nil
}

