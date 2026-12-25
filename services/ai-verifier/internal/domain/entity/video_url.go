package entity

import "regexp"

// The API has the same pattern in its video_url.go: change both together.
var youtubePattern = regexp.MustCompile(`^https?://(?:(?:www|m)\.)?(?:youtube\.com/(?:watch\?(?:[^#]*&)?v=|embed/|shorts/|live/)|youtu\.be/)([\w-]{11})(?:[?&#/]|$)`)

// YouTubeURL rebuilds the link from the video id, so no other part of the user's text reaches the model.
func YouTubeURL(raw string) (string, bool) {
	match := youtubePattern.FindStringSubmatch(raw)
	if match == nil {
		return "", false
	}
	return "https://www.youtube.com/watch?v=" + match[1], true
}
