package main

import (
	"context"
	"go.uber.org/zap"
	"testing"
	"workflow/service/asset_lifecycle/scheduler"
)

func TestEnvFlagAcceptsDeploymentBooleanValues(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "one", raw: "1", want: true},
		{name: "true", raw: "true", want: true},
		{name: "yes", raw: "yes", want: true},
		{name: "on", raw: "on", want: true},
		{name: "false", raw: "false", want: false},
		{name: "empty", raw: "", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENABLE_CRON_TEST", tc.raw)
			if got := envFlag("ENABLE_CRON_TEST"); got != tc.want {
				t.Fatalf("envFlag() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOSSServerEndpointUsesPublicNetwork(t *testing.T) {
	if !ossServerEndpointUsesPublicNetwork("oss-cn-hangzhou.aliyuncs.com") {
		t.Fatal("public OSS endpoint should be reported")
	}
	if ossServerEndpointUsesPublicNetwork("oss-cn-hangzhou-internal.aliyuncs.com") {
		t.Fatal("internal OSS endpoint should not be reported")
	}
	if ossServerEndpointUsesPublicNetwork("minio.internal.example") {
		t.Fatal("non-Aliyun compatible endpoint should not be reported")
	}
}

func TestMainWorkerOwnership(t *testing.T) {
	for _, tc := range []struct {
		port string
		want int
	}{
		{"8080", 1}, {"8081", 0}, {"18080", 0}, {"19080", 0}, {"", 0}, {"8082", 0},
	} {
		t.Run("port_"+tc.port, func(t *testing.T) {
			starts := 0
			cron := startMainWorkers(tc.port, zap.NewNop(), func() *scheduler.Cron {
				starts++
				return scheduler.New(context.Background(), nil)
			})
			if starts != tc.want || (cron != nil) != (tc.want == 1) {
				t.Fatalf("worker start count=%d, want %d", starts, tc.want)
			}
			if err := cron.Stop(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
