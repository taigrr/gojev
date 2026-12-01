package gojev

import (
	"context"
	"errors"
	"testing"

	"github.com/taigrr/fantasy"
)

// Embedding only the evaluation interface deliberately hides optional methods.
type evaluationOnly struct{ fantasy.EvaluationModel }

func TestFallbackLoadLifecycle(t *testing.T) {
	firstErr := errors.New("first unavailable")
	secondErr := errors.New("second unavailable")
	t.Run("joins failures and skips non-loadable members", func(t *testing.T) {
		chain := Fallback(evaluationOnly{stubModel{name: "plain"}}, stubModel{name: "first", loadErr: firstErr}, stubModel{name: "second", loadErr: secondErr})
		err := chain.(interface{ Load(context.Context) error }).Load(context.Background())
		if !errors.Is(err, firstErr) || !errors.Is(err, secondErr) {
			t.Fatalf("load error must preserve both causes: %v", err)
		}
	})
	t.Run("success does not skip later loaders", func(t *testing.T) {
		loaded := false
		chain := Fallback(stubModel{name: "first"}, stubModel{name: "second", loaded: &loaded})
		if err := chain.(interface{ Load(context.Context) error }).Load(context.Background()); err != nil || !loaded {
			t.Fatalf("loaded=%v err=%v", loaded, err)
		}
	})
	t.Run("cancellation stops after failed loader", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		loaded := false
		chain := Fallback(stubModel{name: "first", loadErr: context.Canceled}, stubModel{name: "second", loaded: &loaded})
		err := chain.(interface{ Load(context.Context) error }).Load(ctx)
		if !errors.Is(err, context.Canceled) || loaded {
			t.Fatalf("loaded=%v err=%v", loaded, err)
		}
	})
	for _, chain := range []fantasy.EvaluationModel{Fallback(), Fallback(evaluationOnly{stubModel{name: "plain"}})} {
		if err := chain.(interface{ Load(context.Context) error }).Load(context.Background()); err != nil {
			t.Fatalf("no loaders: %v", err)
		}
	}
}

func TestFallbackClosePreservesAllFailures(t *testing.T) {
	firstErr := errors.New("first close failed")
	secondErr := errors.New("second close failed")
	closed := 0
	chain := Fallback(stubModel{name: "first", closeErr: firstErr, closed: &closed}, evaluationOnly{stubModel{name: "plain", closed: &closed}}, stubModel{name: "second", closeErr: secondErr, closed: &closed}, stubModel{name: "last", closed: &closed})
	err := chain.(interface{ Close() error }).Close()
	if closed != 3 || !errors.Is(err, firstErr) || !errors.Is(err, secondErr) {
		t.Fatalf("closed=%d err=%v", closed, err)
	}
	for _, chain := range []fantasy.EvaluationModel{Fallback(), Fallback(evaluationOnly{stubModel{name: "plain"}})} {
		if err := chain.(interface{ Close() error }).Close(); err != nil {
			t.Fatalf("no closers: %v", err)
		}
	}
}
