package validation

import (
	"net/url"
	"regexp"

	"github.com/go-playground/validator/v10"
)

func RegisterCustomValidators(v *validator.Validate) {
	v.RegisterValidation("isbn", validateISBN)
	v.RegisterValidation("url", validateURL)
}

func validateISBN(fl validator.FieldLevel) bool {
	isbn := fl.Field().String()
	if isbn == "" {
		return true
	}

	isbn = regexp.MustCompile(`[-\s]`).ReplaceAllString(isbn, "")

	if len(isbn) != 10 && len(isbn) != 13 {
		return false
	}

	if len(isbn) == 10 {

		return regexp.MustCompile(`^[0-9]{9}[0-9X]$`).MatchString(isbn)
	} else {

		return regexp.MustCompile(`^[0-9]{13}$`).MatchString(isbn)
	}
}

func validateURL(fl validator.FieldLevel) bool {
	urlStr := fl.Field().String()
	if urlStr == "" {
		return true
	}

	_, err := url.ParseRequestURI(urlStr)
	return err == nil
}
