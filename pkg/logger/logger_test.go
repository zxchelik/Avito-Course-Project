package logger

import "testing"

func TestNewNotNil(t *testing.T) {
	t.Parallel()
	envs := []EnvString{"local", "dev", "prod", "unknown"}
	for _, env := range envs {
		if l := New(env); l == nil {
			t.Fatalf("expected logger for env %s to be non-nil", env)
		}
	}
}
