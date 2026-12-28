package helper

import (
	"net/http"
	"strconv"
	"strings"

	appHttp "go-auth-service/internal/transport/http"
)

func ParseID(rawID string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
	if err != nil {
		return 0, appHttp.NewError(
			appHttp.ErrBadParam,
			"Invalid ID",
		)
	}

	if id <= 0 {
		return 0, appHttp.NewError(
			appHttp.ErrBadParam,
			"ID must be greater than zero",
		)
	}

	return id, nil
}

func ParsePagination(r *http.Request) (page int, size int, err error) {
	page, err = strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil {
		err = appHttp.NewError(
			appHttp.ErrBadParam,
			"Invalid page number",
		)
		return
	}

	size, err = strconv.Atoi(r.URL.Query().Get("size"))
	if err != nil {
		err = appHttp.NewError(
			appHttp.ErrBadParam,
			"Invalid size number",
		)
		return
	}

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	return
}
