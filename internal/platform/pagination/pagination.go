package pagination

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Params uses an opaque cursor to continue a newest-first, ID-ordered query.
type Params struct {
	Limit    int
	BeforeID int
	Search   string
}

func ParseSearch(value string) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > 100 {
		return "", fmt.Errorf("q must be 100 characters or fewer")
	}
	return value, nil
}

type Info struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

type Page[T any] struct {
	Items      []T  `json:"items"`
	Pagination Info `json:"pagination"`
}

func Parse(limitValue, cursorValue string) (Params, error) {
	params := Params{Limit: DefaultLimit}
	if limitValue != "" {
		limit, err := strconv.Atoi(limitValue)
		if err != nil || limit < 1 || limit > MaxLimit {
			return Params{}, fmt.Errorf("limit must be an integer between 1 and %d", MaxLimit)
		}
		params.Limit = limit
	}
	if cursorValue != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(cursorValue)
		if err != nil {
			return Params{}, fmt.Errorf("cursor is invalid")
		}
		id, err := strconv.Atoi(string(decoded))
		if err != nil || id <= 0 {
			return Params{}, fmt.Errorf("cursor is invalid")
		}
		params.BeforeID = id
	}
	return params, nil
}

func Build[T any](items []T, limit int, id func(T) int) Page[T] {
	if items == nil {
		items = make([]T, 0)
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	info := Info{Limit: limit, HasMore: hasMore}
	if hasMore && len(items) > 0 {
		cursor := strconv.Itoa(id(items[len(items)-1]))
		info.NextCursor = base64.RawURLEncoding.EncodeToString([]byte(cursor))
	}
	return Page[T]{Items: items, Pagination: info}
}
