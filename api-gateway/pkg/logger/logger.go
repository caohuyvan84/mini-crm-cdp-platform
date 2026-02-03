package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// New creates a new structured logger with correlation ID support
func New(level string) *logrus.Logger {
	logger := logrus.New()

	// Set log level
	logLevel, err := logrus.ParseLevel(level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	logger.SetLevel(logLevel)

	// Set JSON formatter for structured logging
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
		},
	})

	// Set output to stdout
	logger.SetOutput(os.Stdout)

	return logger
}

// WithCorrelationID adds correlation ID to log entry
func WithCorrelationID(logger *logrus.Logger, correlationID string) *logrus.Entry {
	return logger.WithField("correlation_id", correlationID)
}

// WithRequestInfo adds request information to log entry
func WithRequestInfo(logger *logrus.Logger, method, path, userAgent, clientIP string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"method":     method,
		"path":       path,
		"user_agent": userAgent,
		"client_ip":  clientIP,
	})
}
