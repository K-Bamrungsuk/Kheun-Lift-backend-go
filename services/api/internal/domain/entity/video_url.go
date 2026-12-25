package entity

import "regexp"

// Same pattern as ai-verifier's video_url.go, which Go's internal rule stops the API from importing.
var youtubePattern = regexp.MustCompile(`^https?://(?:(?:www|m)\.)?(?:youtube\.com/(?:watch\?(?:[^#]*&)?v=|embed/|shorts/|live/)|youtu\.be/)([\w-]{11})(?:[?&#/]|$)`)

// YouTubeVideoID returns the 11-character video id of a YouTube link.
func YouTubeVideoID(raw string) (string, bool) {
	match := youtubePattern.FindStringSubmatch(raw)
	if match == nil {
		return "", false
	}
	return match[1], true
}
