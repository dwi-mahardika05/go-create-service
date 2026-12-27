package config

import "testing"

func TestNamesWithHyphen(t *testing.T) {
	for name, want := range map[string]bool{
		"file-service": true, "a_b-c2": true, "svc": true,
		"-svc": false, "svc-": false, "2svc": false, "Svc": false, "a b": false,
	} {
		if ValidName(name) != want {
			t.Errorf("ValidName(%q) = %v", name, !want)
		}
	}
	if err := ValidRepo("github.com/dwi-mahardika05/file-service"); err != nil {
		t.Error(err)
	}
}
