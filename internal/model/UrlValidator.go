package model

type UrlValidator struct {
	URL string `validate:"required,url"`
}
