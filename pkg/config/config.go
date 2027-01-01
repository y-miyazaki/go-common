// Package config provides configuration management utilities.
package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/y-miyazaki/go-common/pkg/infrastructure"
	"github.com/y-miyazaki/go-common/pkg/logger"

	"github.com/sirupsen/logrus"
	"github.com/slack-go/slack"
)

// Config sets base configurations.
type Config struct {
	Logger      *logger.Logger
	SlackClient *slack.Client
}

// Setting sets base configurations.
type Setting struct {
	LoggerFormatter       string
	LoggerOut             string
	LoggerLevel           string
	SlackOauthAccessToken string
}

// NewConfig sets base configurations.
func NewConfig(setting *Setting) *Config {
	return buildConfig(setting.LoggerFormatter, setting.LoggerOut, setting.LoggerLevel, setting.SlackOauthAccessToken)
}

// buildConfig builds the logger and, when a token is given, the Slack client.
// It panics on an unsupported formatter, out, or level.
func buildConfig(loggerFormatter, loggerOut, loggerLevel, slackOauthAccessToken string) *Config {
	config := &Config{
		Logger:      nil,
		SlackClient: nil,
	}

	// -------------------------------------------------------------
	// set Logger
	// -------------------------------------------------------------
	l := &logrus.Logger{
		Out:          os.Stdout,
		Hooks:        make(logrus.LevelHooks),
		Formatter:    nil,
		ReportCaller: false,
		Level:        logrus.InfoLevel,
		ExitFunc:     os.Exit,
		BufferPool:   nil,
	}

	// formatter
	formatter := strings.ToLower(loggerFormatter)
	switch formatter {
	case "json":
		l.Formatter = &logrus.JSONFormatter{
			TimestampFormat:   "",
			DisableTimestamp:  false,
			DisableHTMLEscape: false,
			DataKey:           "",
			FieldMap:          nil,
			CallerPrettyfier:  nil,
			PrettyPrint:       false,
		}
	case "text":
		l.Formatter = &logrus.TextFormatter{
			ForceColors:               false,
			DisableColors:             false,
			ForceQuote:                false,
			DisableQuote:              false,
			EnvironmentOverrideColors: false,
			DisableTimestamp:          false,
			FullTimestamp:             false,
			TimestampFormat:           "",
			DisableSorting:            false,
			SortingFunc:               nil,
			DisableLevelTruncation:    false,
			PadLevelText:              false,
			QuoteEmptyFields:          false,
			FieldMap:                  nil,
			CallerPrettyfier:          nil,
		}
	default:
		panic("Only json and text can be selected for formatter.")
	}

	// out
	out := strings.ToLower(loggerOut)
	switch out {
	case "stdout":
		l.Out = os.Stdout
	default:
		panic("Only stdout can be selected for out.")
	}

	// level
	level, err := logrus.ParseLevel(loggerLevel)
	if err != nil {
		panic(fmt.Sprintf("level can't set %q: %v", loggerLevel, err))
	}
	l.Level = level
	config.Logger = logger.NewLogger(l)

	// -------------------------------------------------------------
	// set Slack
	// -------------------------------------------------------------
	if slackOauthAccessToken != "" {
		config.SlackClient = infrastructure.NewSlack(
			&infrastructure.SlackConfig{
				OauthAccessToken: slackOauthAccessToken,
			},
		)
	}
	return config
}
