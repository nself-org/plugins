package hostedtier

import (
	"context"
	"testing"
)

func TestBillingMarkerNarrow(t *testing.T) {
	for _, note := range []string{"see billing docs", "raise your spending limit"} {
		f := &fakeFunnel{runs: []CheckRun{run("completed", "failure", t0, t0)}, notes: map[int64][]string{7: {note}}}
		o := observer(t, f, Config{}, t0)
		got := o.Decide(context.Background(), "abc", t0)
		if got.Decision != Use || got.Reason != ReasonFailure {
			t.Fatalf("%q must stay red: %+v", note, got)
		}
		if again := o.Decide(context.Background(), "abc", t0); again.Reason != ReasonFailure {
			t.Fatalf("%q must not mark the breaker: %+v", note, again)
		}
	}
}

func TestSkippedHostedHandsOver(t *testing.T) {
	for _, conclusion := range []string{"skipped", "neutral"} {
		f := &fakeFunnel{runs: []CheckRun{run("completed", conclusion, t0, t0)}}
		got := observer(t, f, Config{}, t0).Decide(context.Background(), "abc", t0)
		if got.Decision != HandOver || got.Reason != ReasonNotRun || len(got.Residual) != 0 {
			t.Fatalf("%s: %+v", conclusion, got)
		}
	}
	f := &fakeFunnel{runs: []CheckRun{run("completed", "skipped", t0, t0)}, notes: map[int64][]string{7: {billingText}}}
	if got := observer(t, f, Config{}, t0).Decide(context.Background(), "abc", t0); got.Reason != ReasonBilling {
		t.Fatalf("skipped for billing: %+v", got)
	}
}

func TestHostedSuccessResidualIgnoresOtherApp(t *testing.T) {
	other := CheckRun{ID: 9, Name: DefaultContext, AppID: 1, Status: "completed", Conclusion: "failure", CreatedAt: t0.Add(1)}
	f := &fakeFunnel{runs: []CheckRun{run("completed", "success", t0, t0), other}}
	got := observer(t, f, Config{}, t0).Decide(context.Background(), "abc", t0)
	if got.Decision != Use || got.Reason != ReasonSuccess {
		t.Fatalf("got %s/%s", got.Decision, got.Reason)
	}
	if len(got.Residual) != 1 || got.Residual[0] != "secrets.gitleaks" {
		t.Fatalf("residual: %v", got.Residual)
	}
}
