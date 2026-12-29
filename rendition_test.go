package rendition_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/Mr-ZhangBo/easydown-tiktok-rendition"
)

func ExamplePolicy_Pick() {
	const media = `{"videos":[
        {"width":1080,"height":1920,"hasAudio":true},
        {"width":720,"height":1280,"hasAudio":false},
        {"width":540,"height":960,"hasAudio":true}
    ]}`
	var m struct {
		Videos []rendition.Video `json:"videos"`
	}
	if err := json.Unmarshal([]byte(media), &m); err != nil {
		panic(err)
	}
	p := rendition.Policy{MaxPixels: 720 * 1280, RequireAudio: true}
	if i, ok := p.Pick(m.Videos); ok {
		fmt.Println(i, m.Videos[i].Width, m.Videos[i].Height)
	}
	// Output: 2 540 960
}

func TestPick(t *testing.T) {
	type V = rendition.Video
	silent := V{Width: 720, Height: 1280}
	small := V{Width: 540, Height: 960, HasAudio: true}
	big := V{Width: 1080, Height: 1920, HasAudio: true}
	landscape := V{Width: 960, Height: 540, HasAudio: true}
	const cap720 = 720 * 1280
	for _, tc := range []struct {
		name   string
		cap    int64
		audio  bool
		videos []V
		want   int
	}{
		{"no videos", cap720, false, nil, -1},
		{"audio required", cap720, true, []V{big, silent, small}, 2},
		{"silent allowed at exact cap", cap720, false, []V{big, small, silent}, 2},
		{"audio missing", cap720, true, []V{silent}, -1},
		{"all over budget", cap720 - 1, false, []V{silent, big}, -1},
		{"equal area keeps first", cap720, true, []V{landscape, small}, 0},
		{"missing and negative dimensions", cap720, false, []V{{Height: 4}, {Width: 2}, {Width: -2, Height: -2}}, -1},
		{"zero budget", 0, false, []V{small}, -1},
		{"negative budget", -1, false, []V{small}, -1},
		{"overflow cannot win", math.MaxInt64, false, []V{small, {Width: math.MaxInt64, Height: 3}}, 0},
		{"largest valid product", math.MaxInt64, false, []V{{Width: math.MaxInt64, Height: 1}}, 0},
		{"skip unknown dimensions", cap720, true, []V{{HasAudio: true}, landscape}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]V(nil), tc.videos...)
			got, ok := (rendition.Policy{MaxPixels: tc.cap, RequireAudio: tc.audio}).Pick(tc.videos)
			if got != tc.want || ok != (tc.want >= 0) {
				t.Fatalf("Pick() = %v, %v, want index %v", got, ok, tc.want)
			}
			if !reflect.DeepEqual(tc.videos, before) {
				t.Fatal("input modified")
			}
		})
	}
}
