package validate

import "testing"

func TestCheckResolutionAcceptsExactMinimumWidth(t *testing.T) {
	if !CheckResolution(2000, 1600, 2000, 1500) {
		t.Fatal("resolution at exact minimum width should pass")
	}
}
