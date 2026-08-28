package ai

import (
	"context"
	"errors"
	"testing"
)

type mockAI struct{ out *Organized }

func (m mockAI) Organize(_ context.Context, _ string) (*Organized, error) {
	if m.out == nil {
		return nil, errors.New("boom")
	}
	return m.out, nil
}

func TestOrganizedRequiresConfirmation(t *testing.T) {
	low := &Organized{Confidence: 0.5}
	if !low.RequiresConfirmation() {
		t.Fatal("low confidence should require confirmation")
	}
	high := &Organized{Confidence: 0.95}
	if high.RequiresConfirmation() {
		t.Fatal("high confidence should not require confirmation")
	}
}

func TestMockAI(t *testing.T) {
	m := mockAI{out: &Organized{Intent: "create_task", Confidence: 0.9}}
	out, err := m.Organize(context.Background(), "x")
	if err != nil || out.Intent != "create_task" {
		t.Fatalf("unexpected: %v %+v", err, out)
	}
}
