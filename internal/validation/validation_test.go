package validation

import "testing"

func TestValidationPatterns(t *testing.T) {
	if !ValidLicense("78 АВ 123456") {
		t.Fatal("expected valid license number")
	}
	if !ValidCarNumber("А123ВС-78") {
		t.Fatal("expected valid car number")
	}
	if ValidCarNumber("А123ВС-178") {
		t.Fatal("expected three-digit region car number to be rejected by assignment format")
	}
}
