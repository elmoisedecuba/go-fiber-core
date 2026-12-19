package validators

import (
	"github.com/asaskevich/govalidator"
)

func Email(text string) bool {
	e := govalidator.IsEmail(text)
	return e
}

func Password(text string) bool {
	min := govalidator.MinStringLength(text, "8")
	max := govalidator.MaxStringLength(text, "15")
	if min && max {
		return true
	}
	return false
}

func Names(text string) bool {
	min := govalidator.MinStringLength(text, "3")
	max := govalidator.MaxStringLength(text, "15")
	if min && max {
		return true
	}
	return false
}

func Username(text string) bool {
	lc := govalidator.IsLowerCase(text)
	al := govalidator.IsAlphanumeric(text)
	min := govalidator.MinStringLength(text, "6")
	max := govalidator.MaxStringLength(text, "15")
	n := govalidator.IsNull(text)
	if lc && al && min && max && n {
		return true
	}
	return false
}

func Token(text string) bool {
	t := govalidator.IsSHA256(text)
	return t
}
