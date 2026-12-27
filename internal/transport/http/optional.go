package http

import "encoding/json"

// OptionalString models a request field that was either absent, explicitly
// null, or set to a string. The zero value means "absent", which lets PATCH
// keep the stored value when a field is not sent while still allowing
// {"field": null} to clear it.
//
// This is an HTTP/JSON concern: it exists to decode the three PATCH states from
// a request body, and it must not leak into the domain.
type OptionalString struct {
	// Value holds the decoded string, or nil when the field was explicitly null.
	Value *string
	// Set reports whether the field was present in the request at all.
	Set bool
}

// NewOptionalString returns a present optional string holding value. A nil value
// represents an explicit null, so it clears the field when the patch applies.
func NewOptionalString(value *string) OptionalString {
	return OptionalString{Value: value, Set: true}
}

// UnmarshalJSON decodes null as a present but nil value and any other JSON
// string as the value. It is not called when the key is absent, so the zero
// value keeps meaning "not provided".
func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Set = true

	if string(data) == "null" {
		o.Value = nil
		return nil
	}

	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Value = &value
	return nil
}
