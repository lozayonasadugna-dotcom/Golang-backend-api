package order

import "testing"

func TestPhoneLogValueRedactsAllButLastTwoDigits(t *testing.T) {
	if got, want := Phone("0911223344").LogValue().String(), "******44"; got != want {
		t.Errorf("LogValue() = %q, want %q", got, want)
	}
	if got, want := Phone("123").LogValue().String(), "******"; got != want {
		t.Errorf("LogValue() for short number = %q, want %q", got, want)
	}
}
