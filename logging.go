package main

import (
	"context"
	"io"
	"log/slog"
)

type splitHandler struct {
	out, err slog.Handler
}

func newSplitHandler(out, err io.Writer) slog.Handler {
	return splitHandler{slog.NewTextHandler(out, nil), slog.NewTextHandler(err, &slog.HandlerOptions{Level: slog.LevelError})}
}

func (h splitHandler) pick(l slog.Level) slog.Handler {
	if l >= slog.LevelError {
		return h.err
	}
	return h.out
}

func (h splitHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return h.pick(l).Enabled(ctx, l)
}

func (h splitHandler) Handle(ctx context.Context, r slog.Record) error {
	return h.pick(r.Level).Handle(ctx, r)
}

func (h splitHandler) WithAttrs(a []slog.Attr) slog.Handler {
	return splitHandler{h.out.WithAttrs(a), h.err.WithAttrs(a)}
}

func (h splitHandler) WithGroup(n string) slog.Handler {
	return splitHandler{h.out.WithGroup(n), h.err.WithGroup(n)}
}
