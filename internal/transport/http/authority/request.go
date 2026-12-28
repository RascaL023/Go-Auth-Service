package authority

import (
	transporthttp "go-auth-service/internal/transport/http"

	"go-auth-service/internal/domain/authority"
)

// Body for Create and FullUpdate.
type AuthorityAdminRequest struct {
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type AuthorityAdminPatchRequest struct {
	Name        transporthttp.OptionalString `json:"name"`
	Description transporthttp.OptionalString `json:"description"`
}

func (r AuthorityAdminRequest) toCreateInput() authority.CreateInput {
	return authority.CreateInput{
		Name:        r.Name,
		Description: r.Description,
	}
}

func (r AuthorityAdminRequest) toReplaceInput(id int64) authority.ReplaceInput {
	return authority.ReplaceInput{
		ID:          id,
		Name:        r.Name,
		Description: r.Description,
	}
}

func (r AuthorityAdminPatchRequest) toPatchInput(id int64) authority.PatchInput {
	return authority.PatchInput{
		ID:          id,
		Name:        authority.PatchField{Value: r.Name.Value, Set: r.Name.Set},
		Description: authority.PatchField{Value: r.Description.Value, Set: r.Description.Set},
	}
}
