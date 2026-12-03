package system

import (
	"path/filepath"
	"strings"
)

// blurayPlaylistArgs opens a selected MPLS as a libbluray timeline for every
// ffmpeg and ffprobe operation, including subtitle scans and frame capture.
func blurayPlaylistArgs(bin string, args []string) []string {
	name := strings.TrimSuffix(strings.ToLower(filepath.Base(bin)), ".exe")
	if name != "ffmpeg" && name != "ffprobe" {
		return args
	}
	for i, arg := range args {
		if !strings.EqualFold(filepath.Ext(arg), ".mpls") || !strings.EqualFold(filepath.Base(filepath.Dir(arg)), "PLAYLIST") {
			continue
		}
		bdmv := filepath.Dir(filepath.Dir(arg))
		playlist := strings.TrimSuffix(filepath.Base(arg), filepath.Ext(arg))
		if !strings.EqualFold(filepath.Base(bdmv), "BDMV") || len(playlist) != 5 {
			continue
		}
		for _, c := range playlist {
			if c < '0' || c > '9' {
				return args
			}
		}
		insert := i
		if i > 0 && args[i-1] == "-i" {
			insert = i - 1
		}
		// Input-side seeking through libbluray can hang on some discs. The
		// screenshot runner uses output-side timestamps for playlists.
		if name == "ffmpeg" {
			for j := 0; j+1 < insert; j++ {
				if args[j] == "-ss" && args[j+1] == "00:00:00" {
					args = append(append([]string{}, args[:j]...), args[j+2:]...)
					i -= 2
					insert -= 2
					break
				}
			}
		}
		result := make([]string, 0, len(args)+2)
		result = append(result, args[:insert]...)
		result = append(result, "-playlist", playlist)
		result = append(result, args[insert:i]...)
		result = append(result, "bluray:"+filepath.Dir(bdmv))
		result = append(result, args[i+1:]...)
		return result
	}
	return args
}
