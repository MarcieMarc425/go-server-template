package logger

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/httplog/v3"
	"github.com/go-chi/traceid"
	"github.com/golang-cz/devslog"

	"github.com/MarcieMarc425/go-server-template/internal/env"
)

type Logger struct {
	Logger *slog.Logger
	Schema *httplog.Schema
	Cfg    *env.Config
}

const localEnv = "local"

// NewLogger creates a new logger instance based on the provided configuration.
func NewLogger(cfg *env.Config) *Logger {
	isLocalhost := cfg.DeployEnv == localEnv

	logFormat := httplog.SchemaECS.Concise(isLocalhost)

	logger := slog.New(logHandler(isLocalhost, &slog.HandlerOptions{
		AddSource:   !isLocalhost,
		ReplaceAttr: logFormat.ReplaceAttr,
		Level:       getLogLevel(cfg.LogConfig.Level),
	}))

	if !isLocalhost {
		logger = logger.With(
			slog.String("app", "go-server-template"),
			slog.String("version", "v1.0.0"),
			slog.String("env", "production"),
		)
	}

	slog.SetDefault(logger)
	slog.SetLogLoggerLevel(slog.LevelError)

	return &Logger{
		Logger: logger,
		Schema: logFormat,
		Cfg:    cfg,
	}
}

// RequestLogger returns a middleware that logs HTTP requests and responses.
func (l *Logger) RequestLogger() func(http.Handler) http.Handler {
	isLocalEnv := l.Cfg.DeployEnv == localEnv
	return httplog.RequestLogger(l.Logger, &httplog.Options{
		// Level defines the verbosity of the request logs:
		// slog.LevelDebug - log all responses (incl. OPTIONS)
		// slog.LevelInfo  - log all responses (excl. OPTIONS)
		// slog.LevelWarn  - log 4xx and 5xx responses only (except for 429)
		// slog.LevelError - log 5xx responses only
		Level: getLogLevel(l.Cfg.LogConfig.Level),

		// Log attributes using given schema/format.
		Schema: l.Schema,

		// RecoverPanics recovers from panics occurring in the underlying HTTP handlers
		// and middlewares. It returns HTTP 500 unless response status was already set.
		//
		// NOTE: Panics are logged as errors automatically, regardless of this setting.
		RecoverPanics: true,

		// Filter out some request logs.
		Skip: func(_ *http.Request, respStatus int) bool {
			return respStatus == 404 || respStatus == 405
		},

		// Select request/response headers to be logged explicitly.
		LogRequestHeaders:  []string{"Origin"},
		LogResponseHeaders: []string{},
		LogRequestBody:     func(_ *http.Request) bool { return isLocalEnv },
		LogResponseBody:    func(_ *http.Request) bool { return isLocalEnv },

		// Log all requests with invalid payload as curl command.
		LogExtraAttrs: func(req *http.Request, reqBody string, respStatus int) []slog.Attr {
			if respStatus == 400 || respStatus == 422 {
				req.Header.Del("Authorization")
				return []slog.Attr{slog.String("curl", httplog.CURL(req, reqBody))}
			}
			return nil
		},
	})
}

func logHandler(isLocalhost bool, handlerOpts *slog.HandlerOptions) slog.Handler {
	if isLocalhost {
		// Pretty logs for localhost development.
		return devslog.NewHandler(os.Stdout, &devslog.Options{
			SortKeys:           true,
			MaxErrorStackTrace: 5,
			MaxSlicePrintSize:  20,
			HandlerOptions:     handlerOpts,
		})
	}

	// JSON logs for production with "traceId".
	return traceid.LogHandler(
		slog.NewJSONHandler(os.Stdout, handlerOpts),
	)
}

func getLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
