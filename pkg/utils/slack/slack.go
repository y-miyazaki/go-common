// Package slack provides Slack integration utilities.
package slack

import (
	"fmt"
	"unicode/utf8"
)

// SlackMessageLimit sets slack message limit.
const SlackMessageLimit int = 1800

// GetSlackAWSTitle returns the slack title.
func GetSlackAWSTitle(function, accountID, region, service, env string) string {
	title := function
	// AccountID
	if accountID != "" {
		title = fmt.Sprintf("%s | AccountID: %s", title, accountID)
	}
	// Region
	if region != "" {
		title = fmt.Sprintf("%s | Region: %s", title, region)
	}
	// Service
	if service != "" {
		title = fmt.Sprintf("%s | Service: %s", title, service)
	}
	// Env
	if env != "" {
		title = fmt.Sprintf("%s | Env: %s", title, env)
	}
	return title
}

// GetSlackLog returns log as a Slack code block cut to at most SlackMessageLimit bytes, never inside a character.
// It does not escape log: use slackfmt.CodeBlock for text that does not come from your own code.
func GetSlackLog(log string) string {
	if len(log) > SlackMessageLimit {
		cut := SlackMessageLimit
		for cut > 0 && !utf8.RuneStart(log[cut]) {
			cut--
		}
		return "```" + log[:cut] + "\n...(too long message)```"
	}
	return "```" + log + "```"
}
