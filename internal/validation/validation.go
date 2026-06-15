package validation

import "regexp"

var (
	licensePattern = regexp.MustCompile(`^[0-9]{2}\s[АВЕКМНОРСТУХ]{2}\s[0-9]{6}$`)
	carPattern     = regexp.MustCompile(`^[АВЕКМНОРСТУХ][0-9]{3}[АВЕКМНОРСТУХ]{2}-[0-9]{2}$`)
)

func ValidLicense(value string) bool {
	return licensePattern.MatchString(value)
}

func ValidCarNumber(value string) bool {
	return carPattern.MatchString(value)
}
