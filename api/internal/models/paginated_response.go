package models

import "github.com/go-playground/validator/v10"

type PaginatedResponse[T any] struct {
	Total    uint `json:"total"`    /* total of objects matched */
	Current  uint `json:"current"`  /* current page */
	Previous bool `json:"previous"` /* whether there is a previous page */
	Next     bool `json:"next"`     /* whether there is a next page */
	Data     []T  `json:"data"`     /* the objects */
}

type PaginatedParams struct {
	PageSize int `form:"page_size" binding:"min=1"` /* page size */
	Page     int `form:"page" binding:"min=1"`      /* page # */
}

func (p PaginatedParams) Validate(v *validator.Validate) error {
	return v.Struct(p)
}
