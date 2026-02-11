package log

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var logger *slog.Logger

type LoggerLevel string

type LogOptions struct {
	FilePath    string
	Development bool
	Prefix      string
	MaxKeys     int
	MaxVal      int
}

var debugWriter, errorWriter, infoWriter, warnWriter io.Writer

func Init() error {
	opts := LogOptions{}
	opts.FilePath = ".tmp"
	opts.MaxKeys = 16
	opts.MaxVal = 500
	opts.Prefix = "custom."

	levelVar := slog.LevelVar{}
	levelVar.Set(slog.LevelDebug)

	_ = os.MkdirAll(opts.FilePath, 0o755)
	open := func(name string) io.Writer {
		f, _ := os.OpenFile(
			filepath.Join(opts.FilePath, name),
			os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644,
		)
		return f
	}
	debugWriter = open("debug.log")
	infoWriter = open("info.log")
	warnWriter = open("warn.log")
	errorWriter = open("error.log")

	optsHandler := &slog.HandlerOptions{
		Level: &levelVar,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key != slog.SourceKey {
				return a
			}
			return slog.Attr{}
		},
	}
	stdoutHandler := slog.NewJSONHandler(os.Stdout, optsHandler)
	logger = slog.New(stdoutHandler)

	slog.SetDefault(logger)
	return nil
}

// simpleLog logs a message with optional formatting and custom fields, without trace or context enrichment.
//
// Designed for quick and clean logging when structured metadata is not required.
//
//	Parameters:
//	  - <ctx>: context.Context - the context for logging (not enriched).
//	  - <level>: slog.Level - the log level (e.g., slog.LevelInfo).
//	  - <msg>: string - the message to log.
//	  - <fields>: ...any - optional custom fields to include in the log output.
func simpleLog(ctx context.Context, level slog.Level, msg string, fields ...any) {
	fileBuilder := new(strings.Builder)
	log.Println(strings.Repeat("=", 45))
	var attrs []slog.Attr
	for k, field := range fields {
		attrs = append(attrs, convertToSlogAttrs(fmt.Sprintf("[Arg #%d]", k+1), field))
	}
	fmt.Fprintf(fileBuilder, "DEBUG Simple Log:\n")
	jsonLine := logToJSON(ctx, level, msg, attrs)
	fmt.Fprintf(fileBuilder, "%s\n", jsonLine)
	// ======================================
	logger.LogAttrs(ctx, level, msg, attrs...)
	// ======================================
	fileBuilder.WriteString("\n")
	fileMu := new(sync.Mutex)
	fileMu.Lock()
	defer fileMu.Unlock()
	writeLogFile(level, fileBuilder)
}

func writeLogFile(level slog.Level, b *strings.Builder) {
	switch level {
	case slog.LevelDebug:
		debugWriter.Write([]byte(b.String()))
	case slog.LevelError:
		errorWriter.Write([]byte(b.String()))
	case slog.LevelInfo:
		infoWriter.Write([]byte(b.String()))
	case slog.LevelWarn:
		warnWriter.Write([]byte(b.String()))
	}
}

func convertToSlogAttrs(k string, field any) slog.Attr {
	switch v := field.(type) {
	case string:
		return slog.String(k, v)
	case int64:
		return slog.Int64(k, v)
	case int:
		return slog.Int(k, v)
	case float64:
		return slog.Float64(k, v)
	case map[string]any:
		var attr []slog.Attr
		for key, val := range v {
			attr = append(attr, convertToSlogAttrs(key, val))
		}
		return slog.Any(k, attr)
	case map[string]string:
		return slog.Any(k, v)
	case slog.Attr:
		return v
	default:
		return slog.Any(k, v)
	}
}

func logToJSON(ctx context.Context, level slog.Level, msg string, attrs []slog.Attr) string {
	var buf bytes.Buffer
	h := slog.NewJSONHandler(&buf, &slog.HandlerOptions{AddSource: true})
	r := slog.NewRecord(time.Now().UTC(), level, msg, 0)
	r.AddAttrs(attrs...)
	_ = h.Handle(ctx, r)
	return strings.TrimRight(buf.String(), "\n")
}
