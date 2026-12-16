package main

import (
	"strings"
	"testing"
)

func envLookup(envs []string) map[string]string {
	result := map[string]string{}
	for _, entry := range envs {
		key, value, ok := strings.Cut(entry, "=")
		if ok {
			result[key] = value
		}
	}
	return result
}

func TestBuildTasksPrometheusNodeAffinityEnv(t *testing.T) {
	const prometheusTolerations = `[{key: monitoring, operator: Equal, value: "yes", effect: NoSchedule}]`
	tests := []struct {
		name         string
		nodeAffinity bool
		node         string
		taintNode    bool
		wantSelector string
		wantNode     string
		wantTaint    string
	}{
		{
			name:         "disabled",
			nodeAffinity: false,
			node:         "devops-2",
			taintNode:    true,
			wantSelector: `{kubernetes.io/os: linux}`,
			wantNode:     "",
			wantTaint:    "false",
		},
		{
			name:         "enabled without taint",
			nodeAffinity: true,
			node:         "devops-2",
			taintNode:    false,
			wantSelector: `{kubernetes.io/os: linux, monitoring: "yes"}`,
			wantNode:     "devops-2",
			wantTaint:    "false",
		},
		{
			name:         "enabled with taint",
			nodeAffinity: true,
			node:         "devops-2",
			taintNode:    true,
			wantSelector: `{kubernetes.io/os: linux, monitoring: "yes"}`,
			wantNode:     "devops-2",
			wantTaint:    "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetStateGlobals()
			t.Cleanup(resetStateGlobals)

			installPrometheus = true
			installLogging = false
			prometheusConfig.nodeAffinity = tt.nodeAffinity
			prometheusConfig.node = tt.node
			prometheusConfig.taintNode = tt.taintNode

			_, envs := buildTasks()
			got := envLookup(envs)

			if got["IDO_PROMETHEUS_NODE_SELECTOR"] != tt.wantSelector {
				t.Errorf("IDO_PROMETHEUS_NODE_SELECTOR = %q, want %q", got["IDO_PROMETHEUS_NODE_SELECTOR"], tt.wantSelector)
			}
			if got["IDO_PROMETHEUS_NODE"] != tt.wantNode {
				t.Errorf("IDO_PROMETHEUS_NODE = %q, want %q", got["IDO_PROMETHEUS_NODE"], tt.wantNode)
			}
			if got["IDO_PROMETHEUS_TAINT_NODE"] != tt.wantTaint {
				t.Errorf("IDO_PROMETHEUS_TAINT_NODE = %q, want %q", got["IDO_PROMETHEUS_TAINT_NODE"], tt.wantTaint)
			}
			if got["IDO_PROMETHEUS_TOLERATIONS"] != prometheusTolerations {
				t.Errorf("IDO_PROMETHEUS_TOLERATIONS = %q, want %q", got["IDO_PROMETHEUS_TOLERATIONS"], prometheusTolerations)
			}
		})
	}
}

func TestBuildTasksLoggingNodeAffinityEnv(t *testing.T) {
	const loggingTolerations = `[{key: logging, operator: Equal, value: "yes", effect: NoSchedule}]`
	tests := []struct {
		name         string
		nodeAffinity bool
		node         string
		taintNode    bool
		wantSelector string
		wantNode     string
		wantTaint    string
	}{
		{
			name:         "disabled",
			nodeAffinity: false,
			node:         "devops-2",
			taintNode:    true,
			wantSelector: "{}",
			wantNode:     "",
			wantTaint:    "false",
		},
		{
			name:         "enabled without taint",
			nodeAffinity: true,
			node:         "devops-2",
			taintNode:    false,
			wantSelector: `{logging: "yes"}`,
			wantNode:     "devops-2",
			wantTaint:    "false",
		},
		{
			name:         "enabled with taint",
			nodeAffinity: true,
			node:         "devops-2",
			taintNode:    true,
			wantSelector: `{logging: "yes"}`,
			wantNode:     "devops-2",
			wantTaint:    "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetStateGlobals()
			t.Cleanup(resetStateGlobals)

			installPrometheus = false
			installLogging = true
			loggingConfig.nodeAffinity = tt.nodeAffinity
			loggingConfig.node = tt.node
			loggingConfig.taintNode = tt.taintNode

			_, envs := buildTasks()
			got := envLookup(envs)

			if got["IDO_VLS_NODE_SELECTOR"] != tt.wantSelector {
				t.Errorf("IDO_VLS_NODE_SELECTOR = %q, want %q", got["IDO_VLS_NODE_SELECTOR"], tt.wantSelector)
			}
			if got["IDO_VLS_NODE"] != tt.wantNode {
				t.Errorf("IDO_VLS_NODE = %q, want %q", got["IDO_VLS_NODE"], tt.wantNode)
			}
			if got["IDO_VLS_TAINT_NODE"] != tt.wantTaint {
				t.Errorf("IDO_VLS_TAINT_NODE = %q, want %q", got["IDO_VLS_TAINT_NODE"], tt.wantTaint)
			}
			if got["IDO_VLS_TOLERATIONS"] != loggingTolerations {
				t.Errorf("IDO_VLS_TOLERATIONS = %q, want %q", got["IDO_VLS_TOLERATIONS"], loggingTolerations)
			}
		})
	}
}
