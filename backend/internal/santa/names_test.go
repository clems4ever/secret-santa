package santa_test

import (
	"testing"

	"secretsanta/internal/santa"
)

func TestPublicName(t *testing.T) {
	for in, want := range map[string]string{
		"Bob Chen":                   "Bob C.",
		"Carla Gómez":                "Carla G.",
		"  Emma   Schmidt  ":         "Emma S.",
		"Jean-Pierre de La Fontaine": "Jean-Pierre F.",
		"Anne-Sophie Élise Durand":   "Anne-Sophie D.",
		"Cher":                       "Cher",
		"david okafor":               "david O.",
		"Łukasz Żółw":                "Łukasz Ż.",
		"王 小明":                       "王 小.",
		"jane.doe@example.com":       "Jane D.",
		"carla_gomez+santa@x.org":    "Carla G.",
		"jdoe42@example.com":         "Jdoe42",
		"@example.com":               "?",
		"":                           "?",
		"   ":                        "?",
	} {
		if got := santa.PublicName(in); got != want {
			t.Errorf("PublicName(%q) = %q, want %q", in, got, want)
		}
	}
}
