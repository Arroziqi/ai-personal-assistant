package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type stubAI struct {
	name string
	err  error
	out  any
}

func (s *stubAI) Organize(_ context.Context, _ string) (*Organized, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.out.(*Organized), nil
}
func (s *stubAI) Summarize(_ context.Context, _ string) (*Summary, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.out.(*Summary), nil
}
func (s *stubAI) Extract(_ context.Context, _ string) (*Extracted, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.out.(*Extracted), nil
}
func (s *stubAI) Chat(_ context.Context, _ ChatRequest) (*ChatReply, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.out.(*ChatReply), nil
}

func TestFallbackPrimarySucceeds(t *testing.T) {
	primary := &stubAI{name: "primary", out: &Organized{Intent: "create_task", Confidence: 0.9}}
	secondary := &stubAI{name: "secondary"}
	f := NewFallback(primary, secondary)

	got, err := f.Organize(context.Background(), "x")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if got.Intent != "create_task" {
		t.Fatalf("want from primary, got %+v", got)
	}
}

func TestFallbackPrimaryErrorsUseSecondary(t *testing.T) {
	primary := &stubAI{name: "primary", err: errors.New("network down")}
	secondary := &stubAI{name: "secondary", out: &Organized{Intent: "create_note", Confidence: 0.7}}
	f := NewFallback(primary, secondary)

	got, err := f.Organize(context.Background(), "x")
	if err != nil {
		t.Fatalf("secondary should have succeeded: %v", err)
	}
	if got.Intent != "create_note" {
		t.Fatalf("want from secondary, got %+v", got)
	}
}

func TestFallbackBothFailReturnsPrimaryError(t *testing.T) {
	primary := &stubAI{name: "primary", err: errors.New("primary down")}
	secondary := &stubAI{name: "secondary", err: errors.New("secondary down")}
	f := NewFallback(primary, secondary)

	_, err := f.Organize(context.Background(), "x")
	if err == nil || !strings.Contains(err.Error(), "primary down") {
		t.Fatalf("want primary error, got %v", err)
	}
}

func TestFallbackAllMethods(t *testing.T) {
	primary := &stubAI{err: errors.New("primary down")}
	// secondary routes requests to the right per-method stub via dispatch.
	secondary := &dispatchStub{
		summarize: &Summary{Summary: "ok"},
		extract:   &Extracted{ActionItems: []string{"a"}},
		chat:      &ChatReply{Reply: "hi"},
	}
	f := NewFallback(primary, secondary)

	if _, err := f.Summarize(context.Background(), "x"); err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if _, err := f.Extract(context.Background(), "x"); err != nil {
		t.Fatalf("extract: %v", err)
	}
	if _, err := f.Chat(context.Background(), ChatRequest{Message: "hi"}); err != nil {
		t.Fatalf("chat: %v", err)
	}
}

type dispatchStub struct {
	summarize *Summary
	extract   *Extracted
	chat      *ChatReply
}

func (d *dispatchStub) Organize(_ context.Context, _ string) (*Organized, error) { return nil, nil }
func (d *dispatchStub) Summarize(_ context.Context, _ string) (*Summary, error)   { return d.summarize, nil }
func (d *dispatchStub) Extract(_ context.Context, _ string) (*Extracted, error)   { return d.extract, nil }
func (d *dispatchStub) Chat(_ context.Context, _ ChatRequest) (*ChatReply, error) { return d.chat, nil }