package main

import "testing"

func TestLoggingValidateRetentionMaxDiskUsagePercent(t *testing.T) {
	valid := LoggingConfig{
		storageSizeGi:                20,
		retentionDays:                365,
		retentionMaxDiskUsagePercent: 90,
		storageClass:                 "standard",
	}
	if err := valid.validate(); err != nil {
		t.Fatalf("validate() returned error for valid config: %v", err)
	}

	for _, percent := range []int{0, 101} {
		config := valid
		config.retentionMaxDiskUsagePercent = percent
		if err := config.validate(); err == nil {
			t.Errorf("validate() accepted max disk usage percent %d", percent)
		}
	}
}

func TestPrometheusValidateEmail(t *testing.T) {
	valid := PrometheusConfig{
		alertmanagerStorageSizeGi: 1,
		grafanaStorageSizeGi:      1,
		prometheusStorageSizeGi:   1,
		storageClass:              "standard",
		grafanaRootUrl:            "https://example.com/grafana",
		emailEnabled:              true,
		emailSmarthost:            "smtp.example.com:587",
		emailFrom:                 "alerts@example.com",
		emailTo:                   "ops@example.com, oncall@example.com",
	}

	if err := valid.validate(); err != nil {
		t.Fatalf("validate() returned error for valid email config without auth: %v", err)
	}

	withAuth := valid
	withAuth.emailUsername = "  alert-user  "
	withAuth.emailPassword = "  secret  "
	if err := withAuth.validate(); err != nil {
		t.Fatalf("validate() returned error for valid email config with auth: %v", err)
	}
	if withAuth.emailUsername != "alert-user" || withAuth.emailPassword != "secret" {
		t.Errorf("email auth fields = (%q, %q), want trimmed values", withAuth.emailUsername, withAuth.emailPassword)
	}

	tests := []struct {
		name    string
		mutate  func(*PrometheusConfig)
		wantErr bool
	}{
		{name: "missing smarthost", mutate: func(c *PrometheusConfig) { c.emailSmarthost = "" }, wantErr: true},
		{name: "smarthost without port", mutate: func(c *PrometheusConfig) { c.emailSmarthost = "smtp.example.com" }, wantErr: true},
		{name: "smarthost empty host", mutate: func(c *PrometheusConfig) { c.emailSmarthost = ":587" }, wantErr: true},
		{name: "invalid smtp port", mutate: func(c *PrometheusConfig) { c.emailSmarthost = "smtp.example.com:99999" }, wantErr: true},
		{name: "missing from", mutate: func(c *PrometheusConfig) { c.emailFrom = "" }, wantErr: true},
		{name: "invalid from", mutate: func(c *PrometheusConfig) { c.emailFrom = "not-an-email" }, wantErr: true},
		{name: "missing to", mutate: func(c *PrometheusConfig) { c.emailTo = "" }, wantErr: true},
		{name: "invalid to", mutate: func(c *PrometheusConfig) { c.emailTo = "not-an-email" }, wantErr: true},
		{name: "username without password", mutate: func(c *PrometheusConfig) { c.emailUsername = "user" }, wantErr: true},
		{name: "password without username", mutate: func(c *PrometheusConfig) { c.emailPassword = "secret" }, wantErr: true},
		{name: "disabled ignores incomplete config", mutate: func(c *PrometheusConfig) {
			c.emailEnabled = false
			c.emailSmarthost = ""
			c.emailFrom = ""
			c.emailTo = ""
			c.emailUsername = "user"
		}, wantErr: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := valid
			tt.mutate(&config)
			err := config.validate()
			if tt.wantErr && err == nil {
				t.Fatal("validate() returned nil error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validate() returned error: %v", err)
			}
		})
	}
}

func TestLoggingValidateNodeAffinity(t *testing.T) {
	valid := LoggingConfig{
		storageSizeGi:                20,
		retentionDays:                365,
		retentionMaxDiskUsagePercent: 90,
		storageClass:                 "standard",
	}

	disabled := valid
	disabled.nodeAffinity = false
	if err := disabled.validate(); err != nil {
		t.Fatalf("validate() returned error when node affinity is disabled: %v", err)
	}

	missingNode := valid
	missingNode.nodeAffinity = true
	if err := missingNode.validate(); err == nil {
		t.Fatal("validate() accepted enabled node affinity without a selected node")
	}

	withNode := missingNode
	withNode.node = "node-1"
	if err := withNode.validate(); err != nil {
		t.Errorf("validate() rejected enabled node affinity with a selected node: %v", err)
	}
}

func TestPrometheusValidateNodeAffinity(t *testing.T) {
	valid := PrometheusConfig{
		alertmanagerStorageSizeGi: 1,
		grafanaStorageSizeGi:      1,
		prometheusStorageSizeGi:   1,
		storageClass:              "standard",
		grafanaRootUrl:            "https://example.com/grafana",
	}

	disabled := valid
	disabled.nodeAffinity = false
	if err := disabled.validate(); err != nil {
		t.Fatalf("validate() returned error when node affinity is disabled: %v", err)
	}

	missingNode := valid
	missingNode.nodeAffinity = true
	if err := missingNode.validate(); err == nil {
		t.Fatal("validate() accepted enabled node affinity without a selected node")
	}

	withNode := missingNode
	withNode.node = "node-1"
	if err := withNode.validate(); err != nil {
		t.Errorf("validate() rejected enabled node affinity with a selected node: %v", err)
	}
}

func TestPrometheusValidateAlertSignature(t *testing.T) {
	tests := []struct {
		name      string
		signature string
		expected  string
	}{
		{name: "custom signature is preserved", signature: "prod-cluster", expected: "prod-cluster"},
		{name: "surrounding whitespace is trimmed", signature: "  prod-cluster  ", expected: "prod-cluster"},
		{name: "empty falls back to default", signature: "", expected: "monitoring"},
		{name: "whitespace falls back to default", signature: "   ", expected: "monitoring"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := PrometheusConfig{
				alertmanagerStorageSizeGi: 1,
				grafanaStorageSizeGi:      1,
				prometheusStorageSizeGi:   1,
				storageClass:              "standard",
				grafanaRootUrl:            "https://example.com/grafana",
				adapterSignature:          tt.signature,
			}

			if err := config.validate(); err != nil {
				t.Fatalf("validate() returned error: %v", err)
			}
			if config.adapterSignature != tt.expected {
				t.Fatalf("adapterSignature = %q, want %q", config.adapterSignature, tt.expected)
			}
		})
	}
}
