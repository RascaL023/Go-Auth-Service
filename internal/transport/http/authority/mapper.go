package authority

import (
	"strconv"
	"time"

	"go-auth-service/internal/domain/authority"
)

type Timestamp int64

func ToAuthorityPublicResponse(a authority.Output) AuthorityPublicResponse {
	return AuthorityPublicResponse{
		ID:   a.ID,
		Name: a.Name,
	}
}

func ToAuthorityAdminResponse(a authority.Output) AuthorityAdminResponse {
	return AuthorityAdminResponse{
		ID:   a.ID,
		Name: a.Name,

		Description: a.Description,
		CreatedAt:   Timestamp(a.CreatedAt),
		UpdatedAt:   (*Timestamp)(a.UpdatedAt),
	}
}

func (t Timestamp) MarshalJSON() ([]byte, error) {
	formatted := time.Unix(int64(t), 0).Format("2006-01-02 15:04:05")
	return []byte(strconv.Quote(formatted)), nil
}
