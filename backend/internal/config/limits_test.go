package config

import "testing"

func TestLimitSettings(t *testing.T) {
	for _, key := range []string{"AI_LIMIT_PER_VISITOR", "AI_LIMIT_PER_DAY", "CLIENT_IP_HEADER", "CLIENT_IP_HOPS", "OWNER_KEY"} {
		t.Setenv(key, "")
	}
	if c := Load(); c.LimitPerVisitor != 60 || c.LimitPerDay != 300 || c.ClientIPHeader != "" || c.ClientIPHops != 1 || c.OwnerKey != "" {
		t.Errorf("unexpected defaults: %+v", c)
	}

	t.Setenv("AI_LIMIT_PER_VISITOR", "5")
	t.Setenv("AI_LIMIT_PER_DAY", "none")
	t.Setenv("CLIENT_IP_HEADER", " X-Real-IP ")
	t.Setenv("CLIENT_IP_HOPS", "2")
	if c := Load(); c.LimitPerVisitor != 5 || c.LimitPerDay != 300 || c.ClientIPHeader != "X-Real-IP" || c.ClientIPHops != 2 {
		t.Errorf("unexpected settings: %+v", c)
	}
}
