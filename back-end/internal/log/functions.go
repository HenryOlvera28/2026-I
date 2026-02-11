package log

import (
	"context"
	"log/slog"
)

// Info logs an informational message to info.log.
//
//	Parameters:
//	  - <ctx>: context.Context - the context to use for logging.
//	  - <msg>: string - the log message.
//	  - <fields>: ...any - custom fields to include in the log.
func Info(ctx context.Context, msg string, fields ...any) {
	simpleLog(ctx, slog.LevelInfo, msg, fields...)
}

//	deprecated
//
// Success logs an informational message to success.log.
//
//	Parameters:
//	  - <ctx>: context.Context - the context to use for logging.
//	  - <msg>: string - the log message.
//	  - <fields>: ...any - custom fields to include in the log.
func Success(ctx context.Context, msg string, fields ...any) {
	simpleLog(ctx, slog.LevelInfo, msg, fields...)
}

// Error logs an error message to error.log.
//
//	Parameters:
//	  - <ctx>: context.Context - the context to use for logging.
//	  - <msg>: string - the log message.
//	  - <fields>: ...any - custom fields to include in the log.
func Error(ctx context.Context, msg string, fields ...any) {
	simpleLog(ctx, slog.LevelError, msg, fields...)
}

// Debug logs a debug message to debug.log.
//
//	Parameters:
//	  - <ctx>: context.Context - the context to use for logging.
//	  - <msg>: string - the log message.
//	  - <fields>: ...any - custom fields to include in the log.
func Debug(ctx context.Context, msg string, fields ...any) {
	simpleLog(ctx, slog.LevelDebug, msg, fields...)
}

// Warning logs a warning message to warning.log.
//
//	Parameters:
//	  - <ctx>: context.Context - the context to use for logging.
//	  - <msg>: string - the log message.
//	  - <fields>: ...any - custom fields to include in the log.
func Warning(ctx context.Context, msg string, fields ...any) {
	simpleLog(ctx, slog.LevelWarn, msg, fields...)
}
