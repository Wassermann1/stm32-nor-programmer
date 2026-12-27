package logger

import (
	"io"
	"log/slog"
	"os"

	"fyne.io/fyne/v2/data/binding"
)

// io.Writer implementation for slog
type bindingWriter struct {
	b binding.String
}

func (w *bindingWriter) Write(p []byte) (n int, err error) {
	cur, _ := w.b.Get()
	_ = w.b.Set(cur + string(p))
	return len(p), nil
}

func Init(buffer binding.String) {
	multi := io.MultiWriter(os.Stdout, &bindingWriter{buffer})
	logger := slog.New(slog.NewTextHandler(multi, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.String(slog.TimeKey, a.Value.Time().Format("02/01 15:04:05"))
			}
			return a
		},
	}))
	slog.SetDefault(logger)
}
