package main

import "testing"

func TestLoadConfigMQTTAuth(t *testing.T) {
	tests := []struct {
		name, username, password string
		wantAuth                 bool
	}{
		{"unset", "", "", false},
		{"username and password", "saic", "s3cret", true},
		{"password without username", "", "s3cret", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("MQTT_TOPIC_PREFIX", "saic/test/vehicles/VIN")
			t.Setenv("DB_URI", "postgres://localhost/test")
			t.Setenv("MQTT_USERNAME", tt.username)
			t.Setenv("MQTT_PASSWORD", tt.password)

			cfg, err := LoadConfig()
			if err != nil {
				t.Fatalf("LoadConfig: %v", err)
			}
			if cfg.MQTTUsername != tt.username || cfg.MQTTPassword != tt.password {
				t.Errorf("got username %q password %q, want %q %q",
					cfg.MQTTUsername, cfg.MQTTPassword, tt.username, tt.password)
			}
			if got := cfg.MQTTAuth(); got != tt.wantAuth {
				t.Errorf("MQTTAuth() = %v, want %v", got, tt.wantAuth)
			}
		})
	}
}
