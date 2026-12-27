package http

import (
	"encoding/json"
	"testing"
)

func stringPtr(value string) *string {
	return &value
}

func renderOptionalString(value *string) string {
	if value == nil {
		return "<nil>"
	}

	return *value
}

func TestNewOptionalString(t *testing.T) {
	t.Run("nil value is an explicit null", func(t *testing.T) {
		optional := NewOptionalString(nil)

		if !optional.Set {
			t.Error("Set = false, want true")
		}
		if optional.Value != nil {
			t.Errorf("Value = %q, want nil", *optional.Value)
		}
	})

	t.Run("string value is present", func(t *testing.T) {
		optional := NewOptionalString(stringPtr("new description"))

		if !optional.Set {
			t.Error("Set = false, want true")
		}
		if got := renderOptionalString(optional.Value); got != "new description" {
			t.Errorf("Value = %q, want %q", got, "new description")
		}
	})
}

func TestOptionalString_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		description string
		body        string
		wantSet     bool
		wantValue   string
		wantErr     bool
	}{
		{
			description: "absent key leaves the zero value",
			body:        `{}`,
			wantSet:     false,
			wantValue:   "<nil>",
		},
		{
			description: "null is present and nil",
			body:        `{"description":null}`,
			wantSet:     true,
			wantValue:   "<nil>",
		},
		{
			description: "string is present and set",
			body:        `{"description":"new description"}`,
			wantSet:     true,
			wantValue:   "new description",
		},
		{
			description: "empty string is present and set",
			body:        `{"description":""}`,
			wantSet:     true,
			wantValue:   "",
		},
		{
			description: "wrong type is rejected",
			body:        `{"description":123}`,
			wantSet:     true,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var request struct {
				Description OptionalString `json:"description"`
			}

			err := json.Unmarshal([]byte(tt.body), &request)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("UnmarshalJSON() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("UnmarshalJSON() returned unexpected error: %v", err)
			}

			if request.Description.Set != tt.wantSet {
				t.Errorf("Set = %v, want %v", request.Description.Set, tt.wantSet)
			}
			if got := renderOptionalString(request.Description.Value); got != tt.wantValue {
				t.Errorf("Value = %q, want %q", got, tt.wantValue)
			}
		})
	}
}
