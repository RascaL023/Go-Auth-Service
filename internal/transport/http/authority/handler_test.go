package authority

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainAuthority "go-auth-service/internal/domain/authority"
	"go-auth-service/internal/infra/database/memory"
)

type api struct {
	mux *http.ServeMux
}

func newAPI(t *testing.T) *api {
	t.Helper()

	repo, err := memory.NewAuthorityRepository(map[int64]*domainAuthority.Authority{})
	if err != nil {
		t.Fatalf("failed to create memory repository: %v", err)
	}

	service := domainAuthority.NewService(repo)
	handler := NewHandler(service)

	mux := http.NewServeMux()
	router := NewAuthorityRouter(mux, handler)
	router.RegisterRoutes()

	return &api{mux: mux}
}

type errorField struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	IsSuccess bool         `json:"isSuccess"`
	Message   string       `json:"message"`
	Errors    []errorField `json:"errors"`
	ErrorCode string       `json:"errorCode"`
}

type successEnvelope struct {
	IsSuccess bool            `json:"isSuccess"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
}

type adminResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   *string `json:"updatedAt"`
}

type publicResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func stringPtr(value string) *string {
	return &value
}

func (a *api) do(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	a.mux.ServeHTTP(recorder, req)

	return recorder
}

func (a *api) create(t *testing.T, name string, description *string) int64 {
	t.Helper()

	recorder := a.do(t, http.MethodPost, "/api/v1/authorities", createBody(name, description))
	assertStatus(t, recorder, http.StatusCreated)

	var created adminResponse
	decodeData(t, recorder, &created)

	return created.ID
}

func decodeJSON[T any](t *testing.T, recorder *httptest.ResponseRecorder, target *T) {
	t.Helper()

	if err := json.Unmarshal(recorder.Body.Bytes(), target); err != nil {
		t.Fatalf("failed to decode response %q: %v", recorder.Body.String(), err)
	}
}

// decodeData decodes the envelope and then the object inside its data field.
func decodeData[T any](t *testing.T, recorder *httptest.ResponseRecorder, target *T) {
	t.Helper()

	var envelope successEnvelope
	decodeJSON(t, recorder, &envelope)

	if err := json.Unmarshal(envelope.Data, target); err != nil {
		t.Fatalf("failed to decode response data %q: %v", recorder.Body.String(), err)
	}
}

func assertStatus(t *testing.T, recorder *httptest.ResponseRecorder, want int) {
	t.Helper()

	if recorder.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", recorder.Code, want, recorder.Body.String())
	}
}

func parseErrorEnvelope(t *testing.T, recorder *httptest.ResponseRecorder) errorEnvelope {
	t.Helper()

	var envelope errorEnvelope
	decodeJSON(t, recorder, &envelope)

	return envelope
}

func assertError(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()

	assertStatus(t, recorder, wantStatus)

	envelope := parseErrorEnvelope(t, recorder)
	if envelope.IsSuccess {
		t.Errorf("isSuccess = true, want false")
	}
	if envelope.ErrorCode != wantCode {
		t.Errorf("errorCode = %q, want %q; body: %s", envelope.ErrorCode, wantCode, recorder.Body.String())
	}
	if envelope.Message == "" {
		t.Errorf("expected a non-empty message")
	}
}

func assertValidationError(t *testing.T, recorder *httptest.ResponseRecorder, wantFields ...string) {
	t.Helper()

	assertError(t, recorder, http.StatusBadRequest, "VALIDATION_ERROR")

	envelope := parseErrorEnvelope(t, recorder)
	if len(envelope.Errors) == 0 {
		t.Fatalf("expected per-field errors, got none; body: %s", recorder.Body.String())
	}

	for _, field := range envelope.Errors {
		if field.Field == "" {
			t.Errorf("field error with empty field name: %+v", field)
		}
		if field.Message == "" {
			t.Errorf("field error for %q has an empty message", field.Field)
		}
	}

	for _, want := range wantFields {
		found := false
		for _, field := range envelope.Errors {
			if field.Field == want {
				found = true
				break
			}
		}
		if !found {
			got := make([]string, 0, len(envelope.Errors))
			for _, field := range envelope.Errors {
				got = append(got, field.Field)
			}
			t.Errorf("expected error for field %q, got fields %v", want, got)
		}
	}
}

func createBody(name string, description *string) string {
	body := `{"name":` + quote(name)
	if description != nil {
		body += `,"description":` + quote(*description)
	}

	return body + `}`
}

func quote(value string) string {
	encoded, _ := json.Marshal(value)

	return string(encoded)
}

func TestCreateAuthority_Valid(t *testing.T) {
	t.Run("trims name and returns the created entity", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPost, "/api/v1/authorities", createBody("  Guru Bandung  ", stringPtr("Engineer")))
		assertStatus(t, recorder, http.StatusCreated)

		var envelope successEnvelope
		decodeJSON(t, recorder, &envelope)
		if !envelope.IsSuccess {
			t.Errorf("isSuccess = false, want true")
		}

		var created adminResponse
		decodeData(t, recorder, &created)

		if created.ID != 1 {
			t.Errorf("ID = %d, want 1", created.ID)
		}
		if created.Name != "Guru Bandung" {
			t.Errorf("Name = %q, want %q (trimmed)", created.Name, "Guru Bandung")
		}
		if created.Description == nil || *created.Description != "Engineer" {
			t.Errorf("Description = %v, want %q", created.Description, "Engineer")
		}
		if created.CreatedAt == "" {
			t.Errorf("CreatedAt = %q, want a timestamp", created.CreatedAt)
		}
		if created.UpdatedAt != nil {
			t.Errorf("UpdatedAt = %q, want null on create", *created.UpdatedAt)
		}

		// The trimmed name must be what is stored and returned on read.
		recorder = a.do(t, http.MethodGet, "/api/v1/authorities/1", "")
		assertStatus(t, recorder, http.StatusOK)

		var fetched publicResponse
		decodeData(t, recorder, &fetched)
		if fetched.ID != 1 || fetched.Name != "Guru Bandung" {
			t.Errorf("GET returned id=%d name=%q, want id=1 name=%q", fetched.ID, fetched.Name, "Guru Bandung")
		}
	})

	t.Run("accepts 100 rune name and 500 rune description", func(t *testing.T) {
		a := newAPI(t)

		name := strings.Repeat("a", 100)
		description := strings.Repeat("b", 500)

		recorder := a.do(t, http.MethodPost, "/api/v1/authorities", createBody(name, stringPtr(description)))
		assertStatus(t, recorder, http.StatusCreated)

		var created adminResponse
		decodeData(t, recorder, &created)

		if created.Name != name {
			t.Errorf("Name length = %d, want 100", len(created.Name))
		}
		if created.Description == nil || *created.Description != description {
			t.Errorf("Description length = %d, want 500", len(*created.Description))
		}
	})
}

func TestCreateAuthority_InvalidName(t *testing.T) {
	tooLongName := strings.Repeat("a", 101)

	tests := []struct {
		description string
		body        string
		wantField   string
	}{
		{
			description: "missing name",
			body:        `{}`,
			wantField:   "name",
		},
		{
			description: "empty name",
			body:        `{"name":""}`,
			wantField:   "name",
		},
		{
			description: "whitespace-only name",
			body:        `{"name":"   "}`,
			wantField:   "name",
		},
		{
			description: "name with newline",
			body:        `{"name":"Guru\nBandung"}`,
			wantField:   "name",
		},
		{
			description: "name with tab",
			body:        `{"name":"Guru\tBandung"}`,
			wantField:   "name",
		},
		{
			description: "name with NUL character",
			body:        `{"name":"Guru\u0000Bandung"}`,
			wantField:   "name",
		},
		{
			description: "name longer than 100 runes",
			body:        `{"name":"` + tooLongName + `"}`,
			wantField:   "name",
		},
		{
			description: "description longer than 500 runes",
			body:        `{"name":"Guru","description":"` + strings.Repeat("b", 501) + `"}`,
			wantField:   "description",
		},
		{
			description: "description with newline",
			body:        `{"name":"Guru","description":"Guru\nBandung"}`,
			wantField:   "description",
		},
		{
			description: "description with tab",
			body:        `{"name":"Guru","description":"Guru\tBandung"}`,
			wantField:   "description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			a := newAPI(t)

			recorder := a.do(t, http.MethodPost, "/api/v1/authorities", tt.body)
			assertValidationError(t, recorder, tt.wantField)

			// Invalid input must not create a resource.
			recorder = a.do(t, http.MethodGet, "/api/v1/authorities/1", "")
			assertError(t, recorder, http.StatusNotFound, "NOT_FOUND")
		})
	}
}

func TestCreateAuthority_Duplicate(t *testing.T) {
	a := newAPI(t)
	a.create(t, "Guru Bandung", nil)

	t.Run("exact duplicate", func(t *testing.T) {
		recorder := a.do(t, http.MethodPost, "/api/v1/authorities", createBody("Guru Bandung", nil))
		assertError(t, recorder, http.StatusConflict, "DUPLICATE_ENTRY")
	})

	t.Run("duplicate after trimming", func(t *testing.T) {
		recorder := a.do(t, http.MethodPost, "/api/v1/authorities", createBody("  Guru Bandung  ", nil))
		assertError(t, recorder, http.StatusConflict, "DUPLICATE_ENTRY")
	})

	t.Run("duplicate resource was not created", func(t *testing.T) {
		recorder := a.do(t, http.MethodGet, "/api/v1/authorities/2", "")
		assertError(t, recorder, http.StatusNotFound, "NOT_FOUND")
	})
}

func TestUpdateAuthority_Valid(t *testing.T) {
	a := newAPI(t)
	createdID := a.create(t, "Original", stringPtr("old description"))
	path := fmt.Sprintf("/api/v1/authorities/%d", createdID)

	t.Run("renames, trims and updates description", func(t *testing.T) {
		recorder := a.do(t, http.MethodPut, path, `{"name":"  Renamed  ","description":"new description"}`)
		assertStatus(t, recorder, http.StatusOK)

		var updated adminResponse
		decodeData(t, recorder, &updated)

		if updated.ID != createdID {
			t.Errorf("ID = %d, want %d", updated.ID, createdID)
		}
		if updated.Name != "Renamed" {
			t.Errorf("Name = %q, want %q (trimmed)", updated.Name, "Renamed")
		}
		if updated.Description == nil || *updated.Description != "new description" {
			t.Errorf("Description = %v, want %q", updated.Description, "new description")
		}
		if updated.UpdatedAt == nil || *updated.UpdatedAt == "" {
			t.Errorf("UpdatedAt = %v, want a timestamp", updated.UpdatedAt)
		}

		recorder = a.do(t, http.MethodGet, path, "")
		assertStatus(t, recorder, http.StatusOK)

		var fetched publicResponse
		decodeData(t, recorder, &fetched)
		if fetched.Name != "Renamed" {
			t.Errorf("GET name = %q, want %q", fetched.Name, "Renamed")
		}
	})

	t.Run("omitted description clears it on full replacement", func(t *testing.T) {
		recorder := a.do(t, http.MethodPut, path, `{"name":"Renamed"}`)
		assertStatus(t, recorder, http.StatusOK)

		var updated adminResponse
		decodeData(t, recorder, &updated)

		if updated.Name != "Renamed" {
			t.Errorf("Name = %q, want %q", updated.Name, "Renamed")
		}
		if updated.Description != nil {
			t.Errorf("Description = %q, want nil after clear", *updated.Description)
		}
	})

	t.Run("explicit null description clears it", func(t *testing.T) {
		recorder := a.do(t, http.MethodPut, path, `{"name":"Renamed2","description":null}`)
		assertStatus(t, recorder, http.StatusOK)

		var updated adminResponse
		decodeData(t, recorder, &updated)

		if updated.Name != "Renamed2" {
			t.Errorf("Name = %q, want %q", updated.Name, "Renamed2")
		}
		if updated.Description != nil {
			t.Errorf("Description = %q, want nil after clear", *updated.Description)
		}
	})
}

func TestUpdateAuthority_Invalid(t *testing.T) {
	tooLongName := strings.Repeat("a", 101)
	tooLongDescription := strings.Repeat("b", 501)

	tests := []struct {
		description string
		body        string
		wantField   string
	}{
		{
			description: "empty name",
			body:        `{"name":"","description":"new description"}`,
			wantField:   "name",
		},
		{
			description: "whitespace-only name",
			body:        `{"name":"   ","description":"new description"}`,
			wantField:   "name",
		},
		{
			description: "name longer than 100 runes",
			body:        `{"name":"` + tooLongName + `","description":"new description"}`,
			wantField:   "name",
		},
		{
			description: "name with newline",
			body:        `{"name":"Orig\ninal","description":"new description"}`,
			wantField:   "name",
		},
		{
			description: "description longer than 500 runes",
			body:        `{"name":"Renamed","description":"` + tooLongDescription + `"}`,
			wantField:   "description",
		},
		{
			description: "description with control character",
			body:        `{"name":"Renamed","description":"bad\tvalue"}`,
			wantField:   "description",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			a := newAPI(t)
			createdID := a.create(t, "Original", stringPtr("old description"))
			path := fmt.Sprintf("/api/v1/authorities/%d", createdID)

			recorder := a.do(t, http.MethodPut, path, tt.body)
			assertValidationError(t, recorder, tt.wantField)

			// The rejected update must not change the stored name.
			recorder = a.do(t, http.MethodGet, path, "")
			assertStatus(t, recorder, http.StatusOK)

			var fetched publicResponse
			decodeData(t, recorder, &fetched)
			if fetched.Name != "Original" {
				t.Errorf("GET name = %q, want %q (unchanged)", fetched.Name, "Original")
			}
		})
	}
}

func TestUpdateAuthority_Duplicate(t *testing.T) {
	a := newAPI(t)
	a.create(t, "Taken", nil)
	otherID := a.create(t, "Other", stringPtr("other description"))

	recorder := a.do(t, http.MethodPut, fmt.Sprintf("/api/v1/authorities/%d", otherID), `{"name":"Taken","description":"new description"}`)
	assertError(t, recorder, http.StatusConflict, "DUPLICATE_ENTRY")

	recorder = a.do(t, http.MethodGet, fmt.Sprintf("/api/v1/authorities/%d", otherID), "")
	assertStatus(t, recorder, http.StatusOK)

	var fetched publicResponse
	decodeData(t, recorder, &fetched)
	if fetched.Name != "Other" {
		t.Errorf("GET name = %q, want %q (unchanged)", fetched.Name, "Other")
	}
}

func TestUpdateAuthority_NotFoundAndBadID(t *testing.T) {
	t.Run("unknown id", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPut, "/api/v1/authorities/999", `{"name":"New name"}`)
		assertError(t, recorder, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("non numeric id", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPut, "/api/v1/authorities/abc", `{"name":"New name"}`)
		assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
	})

	t.Run("zero id", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPut, "/api/v1/authorities/0", `{"name":"New name"}`)
		assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
	})

	t.Run("negative id", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPut, "/api/v1/authorities/-1", `{"name":"New name"}`)
		assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
	})

	t.Run("fractional id", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPut, "/api/v1/authorities/1.5", `{"name":"New name"}`)
		assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
	})
}

func TestPatchAuthority_Valid(t *testing.T) {
	a := newAPI(t)
	createdID := a.create(t, "Original", stringPtr("old description"))
	path := fmt.Sprintf("/api/v1/authorities/%d", createdID)

	t.Run("name only keeps the description", func(t *testing.T) {
		recorder := a.do(t, http.MethodPatch, path, `{"name":"  Renamed  "}`)
		assertStatus(t, recorder, http.StatusOK)

		var patched adminResponse
		decodeData(t, recorder, &patched)

		if patched.Name != "Renamed" {
			t.Errorf("Name = %q, want %q (trimmed)", patched.Name, "Renamed")
		}
		if patched.Description == nil || *patched.Description != "old description" {
			t.Errorf("Description = %v, want %q", patched.Description, "old description")
		}
	})

	t.Run("description only keeps the name", func(t *testing.T) {
		recorder := a.do(t, http.MethodPatch, path, `{"description":"new description"}`)
		assertStatus(t, recorder, http.StatusOK)

		var patched adminResponse
		decodeData(t, recorder, &patched)

		if patched.Name != "Renamed" {
			t.Errorf("Name = %q, want %q (unchanged)", patched.Name, "Renamed")
		}
		if patched.Description == nil || *patched.Description != "new description" {
			t.Errorf("Description = %v, want %q", patched.Description, "new description")
		}
	})

	t.Run("explicit null description clears it", func(t *testing.T) {
		recorder := a.do(t, http.MethodPatch, path, `{"name":"Renamed2","description":null}`)
		assertStatus(t, recorder, http.StatusOK)

		var patched adminResponse
		decodeData(t, recorder, &patched)

		if patched.Name != "Renamed2" {
			t.Errorf("Name = %q, want %q", patched.Name, "Renamed2")
		}
		if patched.Description != nil {
			t.Errorf("Description = %q, want nil after null", *patched.Description)
		}
	})
}

func TestPatchAuthority_NullVsAbsent(t *testing.T) {
	t.Run("absent description keeps the current value", func(t *testing.T) {
		a := newAPI(t)
		id := a.create(t, "Original", stringPtr("old description"))
		path := fmt.Sprintf("/api/v1/authorities/%d", id)

		recorder := a.do(t, http.MethodPatch, path, `{"name":"Renamed"}`)
		assertStatus(t, recorder, http.StatusOK)

		var patched adminResponse
		decodeData(t, recorder, &patched)

		if patched.Description == nil || *patched.Description != "old description" {
			t.Errorf("Description = %v, want %q (kept)", patched.Description, "old description")
		}
	})

	t.Run("explicit null description clears it and persists", func(t *testing.T) {
		a := newAPI(t)
		id := a.create(t, "Original", stringPtr("old description"))
		path := fmt.Sprintf("/api/v1/authorities/%d", id)

		recorder := a.do(t, http.MethodPatch, path, `{"description":null}`)
		assertStatus(t, recorder, http.StatusOK)

		var patched adminResponse
		decodeData(t, recorder, &patched)
		if patched.Description != nil {
			t.Errorf("Description = %q, want nil after null", *patched.Description)
		}

		// A follow-up patch proves the clear was persisted, not only returned.
		recorder = a.do(t, http.MethodPatch, path, `{"name":"Renamed"}`)
		assertStatus(t, recorder, http.StatusOK)

		decodeData(t, recorder, &patched)
		if patched.Description != nil {
			t.Errorf("Description = %q, want nil after follow-up patch", *patched.Description)
		}
		if patched.Name != "Renamed" {
			t.Errorf("Name = %q, want %q", patched.Name, "Renamed")
		}
	})

	t.Run("explicit empty string is a value, not null", func(t *testing.T) {
		a := newAPI(t)
		id := a.create(t, "Original", stringPtr("old description"))
		path := fmt.Sprintf("/api/v1/authorities/%d", id)

		recorder := a.do(t, http.MethodPatch, path, `{"description":""}`)
		assertStatus(t, recorder, http.StatusOK)

		var patched adminResponse
		decodeData(t, recorder, &patched)
		if patched.Description == nil || *patched.Description != "" {
			t.Errorf("Description = %v, want empty string", patched.Description)
		}
	})

	t.Run("null name is rejected", func(t *testing.T) {
		a := newAPI(t)
		id := a.create(t, "Original", nil)
		path := fmt.Sprintf("/api/v1/authorities/%d", id)

		recorder := a.do(t, http.MethodPatch, path, `{"name":null}`)
		assertValidationError(t, recorder, "name")
	})
}

func TestPatchAuthority_Invalid(t *testing.T) {
	tooLongName := strings.Repeat("a", 101)
	tooLongDescription := strings.Repeat("b", 501)

	tests := []struct {
		description string
		body        string
		wantField   string
	}{
		{
			description: "whitespace-only name",
			body:        `{"name":"  "}`,
			wantField:   "name",
		},
		{
			description: "name longer than 100 runes",
			body:        `{"name":"` + tooLongName + `"}`,
			wantField:   "name",
		},
		{
			description: "description longer than 500 runes",
			body:        `{"description":"` + tooLongDescription + `"}`,
			wantField:   "description",
		},
		{
			description: "description with newline",
			body:        `{"description":"Guru\nBandung"}`,
			wantField:   "description",
		},
		{
			description: "empty patch object",
			body:        `{}`,
			wantField:   domainAuthority.EMPTY_PATCH_FIELD_TEXT,
		},
		{
			description: "null name is rejected",
			body:        `{"name":null}`,
			wantField:   "name",
		},
		{
			description: "null name and null description are rejected",
			body:        `{"name":null,"description":null}`,
			wantField:   "name",
		},
		{
			description: "invalid name wins over valid description",
			body:        `{"name":"  ","description":"valid description"}`,
			wantField:   "name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			a := newAPI(t)
			createdID := a.create(t, "Original", stringPtr("old description"))
			path := fmt.Sprintf("/api/v1/authorities/%d", createdID)

			recorder := a.do(t, http.MethodPatch, path, tt.body)
			assertValidationError(t, recorder, tt.wantField)

			recorder = a.do(t, http.MethodGet, path, "")
			assertStatus(t, recorder, http.StatusOK)

			var fetched publicResponse
			decodeData(t, recorder, &fetched)
			if fetched.Name != "Original" {
				t.Errorf("GET name = %q, want %q (unchanged)", fetched.Name, "Original")
			}
		})
	}
}

func TestPatchAuthority_DuplicateAndNotFound(t *testing.T) {
	t.Run("duplicate name", func(t *testing.T) {
		a := newAPI(t)
		a.create(t, "Taken", nil)
		otherID := a.create(t, "Other", nil)

		recorder := a.do(t, http.MethodPatch, fmt.Sprintf("/api/v1/authorities/%d", otherID), `{"name":"Taken"}`)
		assertError(t, recorder, http.StatusConflict, "DUPLICATE_ENTRY")

		recorder = a.do(t, http.MethodGet, fmt.Sprintf("/api/v1/authorities/%d", otherID), "")
		assertStatus(t, recorder, http.StatusOK)

		var fetched publicResponse
		decodeData(t, recorder, &fetched)
		if fetched.Name != "Other" {
			t.Errorf("GET name = %q, want %q (unchanged)", fetched.Name, "Other")
		}
	})

	t.Run("unknown id", func(t *testing.T) {
		a := newAPI(t)

		recorder := a.do(t, http.MethodPatch, "/api/v1/authorities/999", `{"name":"New name"}`)
		assertError(t, recorder, http.StatusNotFound, "NOT_FOUND")
	})
}

func TestGetAuthority(t *testing.T) {
	a := newAPI(t)
	created := a.create(t, "Guru Bandung", nil)

	t.Run("returns the authority", func(t *testing.T) {
		recorder := a.do(t, http.MethodGet, fmt.Sprintf("/api/v1/authorities/%d", created), "")
		assertStatus(t, recorder, http.StatusOK)

		var fetched publicResponse
		decodeData(t, recorder, &fetched)

		if fetched.ID != created {
			t.Errorf("ID = %d, want %d", fetched.ID, created)
		}
		if fetched.Name != "Guru Bandung" {
			t.Errorf("Name = %q, want %q", fetched.Name, "Guru Bandung")
		}
	})

	t.Run("unknown id", func(t *testing.T) {
		recorder := a.do(t, http.MethodGet, "/api/v1/authorities/999", "")
		assertError(t, recorder, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("zero id", func(t *testing.T) {
		recorder := a.do(t, http.MethodGet, "/api/v1/authorities/0", "")
		assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
	})

	t.Run("non numeric id", func(t *testing.T) {
		recorder := a.do(t, http.MethodGet, "/api/v1/authorities/abc", "")
		assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
	})
}

func TestMalformedRequests(t *testing.T) {
	tests := []struct {
		description string
		method      string
		path        string
		body        string
	}{
		{
			description: "unknown field on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `{"name":"x","descrption":"y"}`,
		},
		{
			description: "trailing JSON on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `{"name":"x"}{"name":"y"}`,
		},
		{
			description: "invalid JSON on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `{"name":`,
		},
		{
			description: "array body on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `[]`,
		},
		{
			description: "wrong type for name on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `{"name":123}`,
		},
		{
			description: "wrong type for description on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `{"name":"x","description":123}`,
		},
		{
			description: "empty body on create",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        "",
		},
		{
			description: "client-supplied createdAt is rejected",
			method:      http.MethodPost,
			path:        "/api/v1/authorities",
			body:        `{"name":"x","createdAt":123}`,
		},
		{
			description: "wrong type for name on update",
			method:      http.MethodPut,
			path:        "/api/v1/authorities/1",
			body:        `{"name":123}`,
		},
		{
			description: "unknown field on patch",
			method:      http.MethodPatch,
			path:        "/api/v1/authorities/1",
			body:        `{"name":"x","descrption":"y"}`,
		},
		{
			description: "wrong type for description on patch",
			method:      http.MethodPatch,
			path:        "/api/v1/authorities/1",
			body:        `{"description":123}`,
		},
		{
			description: "unknown field on update",
			method:      http.MethodPut,
			path:        "/api/v1/authorities/1",
			body:        `{"name":"x","descrption":"y"}`,
		},
		{
			description: "trailing JSON on patch",
			method:      http.MethodPatch,
			path:        "/api/v1/authorities/1",
			body:        `{"name":"x"}{"name":"y"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			a := newAPI(t)
			if tt.path != "/api/v1/authorities" {
				a.create(t, "Existing", nil)
			}

			recorder := a.do(t, tt.method, tt.path, tt.body)
			assertError(t, recorder, http.StatusBadRequest, "BAD_REQUEST")
		})
	}
}

func TestPayloadTooLarge(t *testing.T) {
	a := newAPI(t)

	// One byte over the 1 MiB limit handled by the handler.
	body := `{"name":"` + strings.Repeat("a", MAX_REQUEST_BODY_SIZE+1024) + `"}`

	recorder := a.do(t, http.MethodPost, "/api/v1/authorities", body)
	assertError(t, recorder, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE")
}
