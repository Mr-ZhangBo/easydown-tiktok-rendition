# Picking a TikTok video for a pixel-limited Go worker

A preview worker has a budget of 921,600 pixels per frame and needs sound. The first video in a post is 1080 × 1920. The next one fits the budget exactly, but has no audio. Which one would your queue pick?

I work on EasyDown. I wrote this small Go package so a worker can make that decision locally from one response. The [EasyDown TikTok API reference](https://easydown.org/docs/en/api/tiktok) describes the media fields for a single supported public post. The developer API uses credits and a server-side Bearer token. The browser downloader is free. This example works offline without either service.

## A three-entry fixture

These are synthetic entries in the order a client might receive them.

| Index | Dimensions | Pixels per frame | Audio | Decision |
|---:|---|---:|:---:|---|
| 0 | 1080 × 1920 | 2,073,600 | yes | Over budget |
| 1 | 720 × 1280 | 921,600 | no | Missing audio |
| 2 | 540 × 960 | 518,400 | yes | Use this entry |

Checking height alone would treat a 720 × 1280 portrait differently from a 1280 × 720 landscape. Their decoded pixel counts match. A separate width or height limit still needs its own check.

## Try both policies

In a Go module, run `go get github.com/Mr-ZhangBo/easydown-tiktok-rendition@v0.1.0`. Save this as `main.go` and run `go run .`.

```go
package main

import (
    "fmt"

    "github.com/Mr-ZhangBo/easydown-tiktok-rendition"
)

func main() {
    videos := []rendition.Video{
        {Width: 1080, Height: 1920, HasAudio: true},
        {Width: 720, Height: 1280, HasAudio: false},
        {Width: 540, Height: 960, HasAudio: true},
    }
    policy := rendition.Policy{MaxPixels: 720 * 1280, RequireAudio: true}
    for _, audio := range []bool{true, false} {
        policy.RequireAudio = audio
        i, ok := policy.Pick(videos)
        if !ok {
            fmt.Println("No eligible video")
            continue
        }
        v := videos[i]
        fmt.Printf("index %d, %dx%d\n", i, v.Width, v.Height)
    }
}
```

Expected output

```text
index 2, 540x960
index 1, 720x1280
```

## Connect the selector to a response

After a successful parse, read the width, height and audio flag from each entry in `data.media.videos`. Keep the same order, including entries with incomplete dimensions. Use the returned index to look up the original record so its delivery URL and required headers stay together. Keep signed URLs out of logs.

If a post contains only photos, send its images through the gallery path in source order. If no video meets a hard audio requirement, report that outcome. Retrying the same paid lookup just to change the selection policy can cost another credit.

The selector skips nonpositive dimensions, checks the budget before multiplication and keeps the first entry on equal area. It runs in one pass with constant extra space. Pixel count alone cannot predict file size, bitrate or codec support.
