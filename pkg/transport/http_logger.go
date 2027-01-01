// Package transport provides HTTP transport layer utilities including logging middleware.
package transport

import (
	"fmt"
	"net/http"
	"time"

	"github.com/y-miyazaki/go-common/pkg/logger"

	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
)

const (
	// HTTPStatusCodeDivisor is used for HTTP status code classification
	HTTPStatusCodeDivisor = 100
	// HTTPClientErrorThreshold is the minimum status code for client/server errors (4xx, 5xx)
	HTTPClientErrorThreshold = 4
	// HTTPLoggerTypeExternal defines the external type.
	HTTPLoggerTypeExternal HTTPLoggerType = "external"
	// HTTPLoggerTypeInternal defines the internal type.
	HTTPLoggerTypeInternal HTTPLoggerType = "internal"
)

// HTTPLoggerType defines the transport type.
type HTTPLoggerType string

// HTTPLogger struct.
type HTTPLogger struct {
	http.RoundTripper
	logger *logger.Logger
	Type   HTTPLoggerType
}

// HTTPZapLogger struct.
type HTTPZapLogger struct {
	http.RoundTripper
	logger *logger.ZapLogger
	Type   HTTPLoggerType
}

// HTTPSlogLogger struct.
type HTTPSlogLogger struct {
	http.RoundTripper
	logger *logger.SlogLogger
	Type   HTTPLoggerType
}

// NewTransportHTTPLogger get http.RoundTripper.
func NewTransportHTTPLogger(
	l *logger.Logger,
	transportType HTTPLoggerType,
) http.RoundTripper {
	return &HTTPLogger{
		http.DefaultTransport,
		l,
		transportType,
	}
}

// NewTransportHTTPZapLogger get http.RoundTripper.
func NewTransportHTTPZapLogger(
	l *logger.ZapLogger,
	transportType HTTPLoggerType,
) http.RoundTripper {
	return &HTTPZapLogger{
		http.DefaultTransport,
		l,
		transportType,
	}
}

// NewTransportHTTPSlogLogger get http.RoundTripper.
func NewTransportHTTPSlogLogger(
	l *logger.SlogLogger,
	transportType HTTPLoggerType,
) http.RoundTripper {
	return &HTTPSlogLogger{
		http.DefaultTransport,
		l,
		transportType,
	}
}

// RoundTrip logs transparently.
func (t HTTPLogger) RoundTrip(req *http.Request) (*http.Response, error) {
	timeBefore := time.Now()
	response, err := t.RoundTripper.RoundTrip(req)
	timeAfter := time.Now()

	log := t.logger.WithFields(logrus.Fields{
		"url":           logger.SanitizeURL(req.URL),
		"method":        req.Method,
		"protocol":      req.Proto,
		"duration":      timeAfter.Sub(timeBefore).String(),
		"transportType": t.Type,
	})
	if response != nil {
		log = log.WithField("status", response.StatusCode)
	}
	if err != nil || (response != nil && response.StatusCode/HTTPStatusCodeDivisor >= HTTPClientErrorThreshold) {
		log.WithError(err).Error()
	} else {
		log.Info()
	}
	if err != nil {
		return nil, fmt.Errorf("round trip: %w", err)
	}
	return response, nil
}

// RoundTrip logs transparently.
func (t HTTPZapLogger) RoundTrip(req *http.Request) (*http.Response, error) {
	timeBefore := time.Now()
	response, err := t.RoundTripper.RoundTrip(req)
	timeAfter := time.Now()

	log := t.logger.With(
		zap.String("url", logger.SanitizeURL(req.URL)),
		zap.String("method", req.Method),
		zap.String("protocol", req.Proto),
		zap.String("duration", timeAfter.Sub(timeBefore).String()),
		zap.Any("transportType", t.Type),
	)
	if response != nil {
		log = log.With(zap.Int("status", response.StatusCode))
	}
	if err != nil || (response != nil && response.StatusCode/HTTPStatusCodeDivisor >= HTTPClientErrorThreshold) {
		log.WithError(err).Error("")
	} else {
		log.Info("")
	}
	if err != nil {
		return nil, fmt.Errorf("round trip: %w", err)
	}
	return response, nil
}

// RoundTrip logs transparently.
func (t HTTPSlogLogger) RoundTrip(req *http.Request) (*http.Response, error) {
	timeBefore := time.Now()
	response, err := t.RoundTripper.RoundTrip(req)
	timeAfter := time.Now()

	logArgs := []any{
		"url", logger.SanitizeURL(req.URL),
		"method", req.Method,
		"protocol", req.Proto,
		"duration", timeAfter.Sub(timeBefore).String(),
		"transportType", t.Type,
	}
	if response != nil {
		logArgs = append(logArgs, "status", response.StatusCode)
	}

	if err != nil || (response != nil && response.StatusCode/HTTPStatusCodeDivisor >= HTTPClientErrorThreshold) {
		if err != nil {
			logArgs = append(logArgs, "error", err.Error())
		}
		t.logger.Error("HTTP request failed", logArgs...)
	} else {
		t.logger.Info("HTTP request completed", logArgs...)
	}
	if err != nil {
		return nil, fmt.Errorf("round trip: %w", err)
	}
	return response, nil
}
