package system

import (
	"reflect"
	"testing"
)

func TestBlurayPlaylistArgs(t *testing.T) {
	path := "/media/Film/BDMV/PLAYLIST/00800.MPLS"
	tests := []struct {
		bin        string
		args, want []string
	}{
		{"ffmpeg", []string{"-ss", "10", "-i", path, "out.png"}, []string{"-ss", "10", "-playlist", "00800", "-i", "bluray:/media/Film", "out.png"}},
		{"ffmpeg", []string{"-ss", "00:00:00", "-i", path, "-ss", "45.000", "out.png"}, []string{"-playlist", "00800", "-i", "bluray:/media/Film", "-ss", "45.000", "out.png"}},
		{"ffprobe", []string{"-v", "error", path}, []string{"-v", "error", "-playlist", "00800", "bluray:/media/Film"}},
		{"mediainfo", []string{path}, []string{path}},
		{"ffmpeg", []string{"-i", "/media/other.mpls"}, []string{"-i", "/media/other.mpls"}},
	}
	for _, test := range tests {
		if got := blurayPlaylistArgs(test.bin, test.args); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: got %v, want %v", test.bin, got, test.want)
		}
	}
}
