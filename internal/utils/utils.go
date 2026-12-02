package utils

import (
	"fmt"
	"hello/internal/domain"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	DefaultPage    = 1
	DefaultLimit   = 10
	MaxLimit       = 100
	MaxNameLength  = 150
	MaxDescLength  = 2000
	DefaultSort    = "created_at"
	DefaultOrder   = "desc"
	DatabaseErrMsg = "internal server error"
)

var AllowedSorts = map[string]string{
	"name":       "name",
	"price":      "price",
	"stock":      "stock",
	"created_at": "created_at",
	"createdat":  "created_at",
	"id":         "id",
}

var AllowedOrders = map[string]string{
	"asc":  "ASC",
	"desc": "DESC",
}

func Sanitize(in domain.Input) domain.Input {
	in.Name = strings.TrimSpace(in.Name)
	in.Picture = strings.TrimSpace(in.Picture)
	in.Description = strings.TrimSpace(in.Description)
	return in
}

func Validate(in domain.Input) map[string]string {
	fields := make(map[string]string)

	if in.Name == "" {
		fields["name"] = "name is required"
	} else if utf8.RuneCountInString(in.Name) > MaxNameLength {
		fields["name"] = fmt.Sprintf("name must be at most %d characters", MaxNameLength)
	} else if strings.Contains(in.Name, "'") {
		fields["name"] = "nyoba '"
	}

	if in.Price <= 0 {
		fields["price"] = "price must be greater than 0"
	}

	if in.Stock < 0 {
		fields["stock"] = "stock must not be negative"
	}

	if utf8.RuneCountInString(in.Description) > MaxDescLength {
		fields["description"] = fmt.Sprintf("description must be at most %d characters", MaxDescLength)
	}

	if in.Picture != "" {
		if u, err := url.Parse(in.Picture); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			fields["picture"] = "picture must be a valid http(s) URL"
		}
	}

	return fields
}
