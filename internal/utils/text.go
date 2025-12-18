package utils

import (
	"regexp"
	"strings"
)

func FormatTextForHTML(text string) string {
	return strings.ReplaceAll(text, "\n", "<br>")
}

func ExtractHashtags(text string) []string {
	re := regexp.MustCompile(`#\w+`)
	matches := re.FindAllString(text, -1)

	var hashtags []string
	for _, match := range matches {
		hashtags = append(hashtags, strings.TrimPrefix(match, "#"))
	}

	return hashtags
}

func ExtractMentions(text string) []string {
	re := regexp.MustCompile(`@\w+`)
	matches := re.FindAllString(text, -1)

	var mentions []string
	for _, match := range matches {
		mentions = append(mentions, strings.TrimPrefix(match, "@"))
	}

	return mentions
}

func AddTagsToText(text string) string {
	hashtagRe := regexp.MustCompile(`#(\w+)`)
	text = hashtagRe.ReplaceAllString(text, `<a href="/hashtag/$1" class="hashtag">#$1</a>`)

	mentionRe := regexp.MustCompile(`@(\w+)`)
	text = mentionRe.ReplaceAllString(text, `<a href="/user/$1" class="mention">@$1</a>`)

	return text
}

func TruncateString(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func ValidateUsername(username string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)
	return re.MatchString(username)
}

func ValidateEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}
