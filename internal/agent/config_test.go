package agent

import "testing"

func TestConfigValidation(t *testing.T) {
	valid := Config{Gateway: "https://network.example", ClientToken: "secret", Services: map[string]string{"default": "http://127.0.0.1:3000"}}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	invalid := valid
	invalid.Services = map[string]string{"bad": "file:///etc/passwd"}
	if invalid.Validate() == nil {
		t.Fatal("file origin accepted")
	}
}
