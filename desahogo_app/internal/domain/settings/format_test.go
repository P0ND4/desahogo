package settings

import "testing"

func TestFormatBytesFollowsTheLanguage(t *testing.T) {
	cases := []struct {
		bytes int64
		lang  string
		want  string
	}{
		{18_400_000_000, "en", "18.4 GB"},
		{18_400_000_000, "es", "18,4 GB"},
		{18_000_000_000, "es", "18 GB"},
		{494_380_000_000, "en", "494 GB"},
		{2_000_000_000_000, "en", "2 TB"},
		{512, "en", "512 B"},
		{0, "es", "0 B"},
		{-3, "en", "0 B"},
		{1_550_000, "fr", "1,6 MB"},
		{18_400_000_000, "pt-BR", "18,4 GB"},
		{18_400_000_000, "de", "18,4 GB"},
		{18_400_000_000, "it", "18,4 GB"},
		{18_400_000_000, "nl", "18,4 GB"},
		{18_400_000_000, "ru", "18,4 GB"},
		{18_400_000_000, "tr", "18,4 GB"},
		{18_400_000_000, "ja", "18.4 GB"},
		{18_400_000_000, "zh-Hans", "18.4 GB"},
		{18_400_000_000, "ko", "18.4 GB"},
		{18_400_000_000, "klingon", "18.4 GB"},
	}
	for _, c := range cases {
		if got := FormatBytes(c.bytes, c.lang); got != c.want {
			t.Errorf("FormatBytes(%d, %q) = %q, want %q", c.bytes, c.lang, got, c.want)
		}
	}
}
