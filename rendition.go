// Package rendition selects a video by decoded pixel count and audio needs.
// It only uses metadata. Keep the original media records for delivery.
package rendition

// Video contains the fields used to rank an entry in data.media.videos.
// Missing dimensions disqualify an entry. Missing hasAudio counts as false.
type Video struct {
	Width    int64 `json:"width"`
	Height   int64 `json:"height"`
	HasAudio bool  `json:"hasAudio"`
}

// Policy sets the maximum pixels per frame and an optional audio requirement.
type Policy struct {
	MaxPixels    int64
	RequireAudio bool
}

// Pick returns the original zero-based index of the largest eligible video.
// Equal pixel counts preserve source order. No match, including a nonpositive
// budget, returns -1, false. Pick never sorts or modifies the input.
func (p Policy) Pick(videos []Video) (int, bool) {
	best := -1
	var largest int64
	for i, v := range videos {
		if v.Width <= 0 || v.Height <= 0 || (p.RequireAudio && !v.HasAudio) {
			continue
		}
		// Compare before multiplying to avoid overflow on malformed dimensions.
		if v.Width > p.MaxPixels/v.Height {
			continue
		}
		if pixels := v.Width * v.Height; pixels > largest {
			best, largest = i, pixels
		}
	}
	return best, best >= 0
}
