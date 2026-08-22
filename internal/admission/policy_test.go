package admission

import (
	"errors"
	"testing"
	"time"
)

func TestPolicyEvaluatesAndClonesDecision(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, err := New(Config{IDPrefix: "berth", RequiredRole: "planner", MinPriority: 2, MaxUnits: 10, MinimumLead: time.Minute, RequiredAttributes: []string{"vessel", "berth"}}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	request := Request{ID: "berth-1", Actor: "alice", Role: "planner", Priority: 2, Units: 4, ScheduledAt: now.Add(time.Hour), ExpiresAt: now.Add(2 * time.Hour), Attributes: map[string]string{"vessel": "v1", "berth": "b1"}}
	decision, err := policy.Evaluate(request)
	if err != nil {
		t.Fatal(err)
	}
	if !decision.ActiveAt(request.ScheduledAt) || decision.ActiveAt(request.ExpiresAt) {
		t.Fatal("active boundary invalid")
	}
	clone := decision.Clone()
	clone.Attributes["vessel"] = "v2"
	if decision.Attribute("vessel") != "v1" {
		t.Fatal("clone shared attributes")
	}
}
func TestPolicyRejectsRoleCapacityAndWindow(t *testing.T) {
	now := time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC)
	policy, _ := New(Config{IDPrefix: "slot", RequiredRole: "tower", MinPriority: 3, MaxUnits: 2, MinimumLead: time.Minute, RequiredAttributes: []string{"flight"}}, func() time.Time { return now })
	base := Request{ID: "slot-1", Actor: "alice", Role: "tower", Priority: 3, Units: 1, ScheduledAt: now.Add(time.Hour), ExpiresAt: now.Add(2 * time.Hour), Attributes: map[string]string{"flight": "f1"}}
	cases := []Request{base, base, base, base}
	cases[0].Role = "wrong"
	cases[1].Units = 3
	cases[2].ScheduledAt = now
	delete(cases[3].Attributes, "flight")
	for index, candidate := range cases {
		if _, err := policy.Evaluate(candidate); !errors.Is(err, ErrInvalid) {
			t.Fatalf("case %d error=%v", index, err)
		}
	}
	base.ExpiresAt = base.ScheduledAt
	if _, err := policy.Evaluate(base); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error=%v", err)
	}
}
