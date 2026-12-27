package authority

type AuthorityPublicResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AuthorityAdminResponse struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`

	CreatedAt Timestamp  `json:"createdAt"`
	UpdatedAt *Timestamp `json:"updatedAt"`
}
