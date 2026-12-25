package pagination

import (
	"encoding/base64"
	"encoding/json"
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
	AfterID  int
	Backward bool
	HasExtra bool
	Search   string
}

type cursor struct {
	ID        int    `json:"id"`
	Direction string `json:"direction,omitempty"`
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

type CursorMeta struct {
	PerPage    int    `json:"per_page"`
	NextCursor string `json:"next_cursor,omitempty"`
	PrevCursor string `json:"prev_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

type CursorPage[T any] struct {
	Items []T        `json:"items"`
	Meta  CursorMeta `json:"meta"`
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
		var token cursor
		if err := json.Unmarshal(decoded, &token); err == nil && token.ID > 0 {
			if token.Direction == "prev" {
				params.AfterID, params.Backward = token.ID, true
			} else {
				params.BeforeID = token.ID
			}
		} else {
			id, parseErr := strconv.Atoi(string(decoded))
			if parseErr != nil || id <= 0 {
				return Params{}, fmt.Errorf("cursor is invalid")
			}
			params.BeforeID = id
		}
	}
	return params, nil
}

func BuildCursor[T any](items []T, params Params, id func(T) int) CursorPage[T] {
	if items == nil {
		items = make([]T, 0)
	}
	hasExtra := params.HasExtra || len(items) > params.Limit
	if hasExtra {
		items = items[:params.Limit]
	}
	if params.Backward {
		for left, right := 0, len(items)-1; left < right; left, right = left+1, right-1 {
			items[left], items[right] = items[right], items[left]
		}
	}
	meta := CursorMeta{PerPage: params.Limit, HasMore: hasExtra || params.Backward}
	if len(items) > 0 {
		firstID, lastID := id(items[0]), id(items[len(items)-1])
		if hasExtra || params.Backward {
			meta.NextCursor = encodeCursor(lastID, "next")
		}
		if params.BeforeID > 0 || (params.Backward && hasExtra) {
			meta.PrevCursor = encodeCursor(firstID, "prev")
		}
	}
	return CursorPage[T]{Items: items, Meta: meta}
}

func encodeCursor(id int, direction string) string {
	value, _ := json.Marshal(cursor{ID: id, Direction: direction})
	return base64.RawURLEncoding.EncodeToString(value)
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
