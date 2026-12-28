package authority

type CreateInput struct {
	Name        string
	Description *string
}

type ReplaceInput struct {
	ID          int64
	Name        string
	Description *string
}

type PatchInput struct {
	ID          int64
	Name        PatchField
	Description PatchField
}

// Tri-state for an optional string.
// It carries no JSON tags so the domain stays serialization-free.
type PatchField struct {
	Value *string
	Set   bool
}

type Output struct {
	ID          int64
	Name        string
	Description *string

	CreatedAt int64
	UpdatedAt *int64
}

func toOutput(authority Authority) Output {
	output := Output{
		ID:        authority.ID,
		Name:      authority.Name,
		CreatedAt: authority.CreatedAt,
	}

	if authority.Description != nil {
		description := *authority.Description
		output.Description = &description
	}

	if authority.UpdatedAt != nil {
		updatedAt := *authority.UpdatedAt
		output.UpdatedAt = &updatedAt
	}

	return output
}
