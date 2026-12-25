package ai

import (
	"context"
	"fmt"
)

// FallbackClient mencoba primary, lalu fallback ke secondary saat error apapun.
type FallbackClient struct {
	primary   Client
	secondary Client
}

func NewFallback(primary, secondary Client) Client {
	return &FallbackClient{primary: primary, secondary: secondary}
}

func (f *FallbackClient) call(fn func(Client) (any, error)) (any, error) {
	res, err := fn(f.primary)
	if err == nil {
		return res, nil
	}
	primaryErr := err
	res, err = fn(f.secondary)
	if err != nil {
		// primary err retained; secondary wrapped untuk context
		return nil, fmt.Errorf("primary: %w; secondary: %v", primaryErr, err)
	}
	return res, nil
}

func (f *FallbackClient) Organize(ctx context.Context, text string) (*Organized, error) {
	res, err := f.call(func(c Client) (any, error) { return c.Organize(ctx, text) })
	if err != nil {
		return nil, err
	}
	return res.(*Organized), nil
}

func (f *FallbackClient) Summarize(ctx context.Context, content string) (*Summary, error) {
	res, err := f.call(func(c Client) (any, error) { return c.Summarize(ctx, content) })
	if err != nil {
		return nil, err
	}
	return res.(*Summary), nil
}

func (f *FallbackClient) Extract(ctx context.Context, content string) (*Extracted, error) {
	res, err := f.call(func(c Client) (any, error) { return c.Extract(ctx, content) })
	if err != nil {
		return nil, err
	}
	return res.(*Extracted), nil
}

func (f *FallbackClient) Chat(ctx context.Context, req ChatRequest) (*ChatReply, error) {
	res, err := f.call(func(c Client) (any, error) { return c.Chat(ctx, req) })
	if err != nil {
		return nil, err
	}
	return res.(*ChatReply), nil
}
