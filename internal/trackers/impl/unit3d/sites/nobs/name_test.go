// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"strconv"
	"strings"
	"testing"

	"github.com/autobrr/upbrr/internal/metadata"
	"github.com/autobrr/upbrr/internal/trackers"
	"github.com/autobrr/upbrr/pkg/api"
)

func TestNOBSNaming(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		request    api.ReleaseNameRequest
		languages  api.LanguageFacts
		subtitles  []string
		seasonInt  int
		episodeInt int
		want       string
	}{
		{
			name: "single Spanish WEB-DL without group",
			request: api.ReleaseNameRequest{
				Category:   "MOVIE",
				Type:       "WEBDL",
				Title:      "Un amor",
				Year:       2023,
				Resolution: "1080p",
				VideoCodec: "H.264",
			},
			languages: nobsLanguageFacts(nobsAudioTrackFact("Spanish", "DD+ 2.0")),
			want:      "Un amor 2023 1080p WEB-DL ESP DD+ 2.0 H.264",
		},
		{
			name: "encode with per-language codecs",
			request: api.ReleaseNameRequest{
				Category:    "MOVIE",
				Type:        "ENCODE",
				Title:       "Como Dios",
				Year:        2003,
				Resolution:  "1080p",
				Source:      "BluRay",
				VideoEncode: "x264",
				Tag:         "-FLUX",
			},
			languages: nobsLanguageFacts(
				nobsAudioTrackFact("Spanish", "DTS 5.1"),
				nobsAudioTrackFact("English", "DD 5.1"),
			),
			want: "Como Dios 2003 1080p BluRay ESP DTS 5.1 ING DD 5.1 x264-FLUX",
		},
		{
			name: "remux with DUAL audio and Atmos",
			request: api.ReleaseNameRequest{
				Category:   "MOVIE",
				Type:       "REMUX",
				Title:      "Example Movie",
				Year:       2010,
				Resolution: "1080p",
				Source:     "BluRay",
				VideoCodec: "HEVC",
				Tag:        "-FraMeSToR",
			},
			languages: nobsLanguageFacts(
				nobsAudioTrackFact("Spanish", "TrueHD 7.1 Atmos"),
				nobsAudioTrackFact("English", "TrueHD 7.1 Atmos"),
			),
			want: "Example Movie 2010 1080p BluRay REMUX HEVC DUAL TrueHD 7.1 Atmos-FraMeSToR",
		},
		{
			name: "TV episode with AKA before year and DUAL audio",
			request: api.ReleaseNameRequest{
				Category:   "TV",
				Type:       "WEBDL",
				Title:      "Tulsa King",
				AltTitle:   "AKA Other Title",
				Year:       2022,
				SearchYear: "2022",
				Season:     "S04",
				Episode:    "E09",
				Resolution: "1080p",
				Service:    "SKY",
				VideoCodec: "H.264",
				Tag:        "-SPWEB",
			},
			languages: nobsLanguageFacts(
				nobsAudioTrackFact("Spanish", "DD+ 5.1"),
				nobsAudioTrackFact("English", "DD+ 5.1"),
			),
			seasonInt:  4,
			episodeInt: 9,
			want:       "Tulsa King AKA Other Title 2022 S04E09 1080p SKY WEB-DL DUAL DD+ 5.1 H.264-SPWEB",
		},
		{
			name: "VOSE uses Spanish subtitles",
			request: api.ReleaseNameRequest{
				Category:   "TV",
				Type:       "WEBDL",
				Title:      "Doctor Who",
				Year:       2018,
				SearchYear: "2018",
				Season:     "S11",
				Episode:    "E03",
				Resolution: "1080p",
				VideoCodec: "H.264",
				Tag:        "-GRP",
			},
			languages:  nobsLanguageFacts(nobsAudioTrackFact("English", "DD 5.1")),
			subtitles:  []string{"Spanish"},
			seasonInt:  11,
			episodeInt: 3,
			want:       "Doctor Who 2018 S11E03 1080p WEB-DL VOSE ING DD 5.1 H.264-GRP",
		},
		{
			name: "VO without Spanish audio or subtitles",
			request: api.ReleaseNameRequest{
				Category:   "MOVIE",
				Type:       "WEBDL",
				Title:      "Original",
				Year:       2024,
				Resolution: "1080p",
				VideoCodec: "H.264",
				Tag:        "-GRP",
			},
			languages: nobsLanguageFacts(nobsAudioTrackFact("Japanese", "DTS 5.1")),
			want:      "Original 2024 1080p WEB-DL VO JAP DTS 5.1 H.264-GRP",
		},
		{
			name: "TV season pack omits episode title",
			request: api.ReleaseNameRequest{
				Category:   "TV",
				Type:       "WEBRIP",
				Title:      "Élite",
				Year:       2018,
				SearchYear: "2018",
				Season:     "S05",
				Resolution: "1080p",
				VideoCodec: "H.265",
			},
			languages: nobsLanguageFacts(nobsAudioTrackFact("Spanish", "AAC 5.1")),
			seasonInt: 5,
			want:      "Élite 2018 S05 1080p WEBRip ESP AAC 5.1 H.265",
		},
		{
			name: "remux DVD omits resolution and codec",
			request: api.ReleaseNameRequest{
				Category: "MOVIE",
				Type:     "REMUX",
				Title:    "Ultravioleta",
				Year:     2006,
				Source:   "PAL DVD",
				DiscType: "DVD",
			},
			languages: nobsLanguageFacts(
				nobsAudioTrackFact("Spanish", "DD 5.1"),
				nobsAudioTrackFact("English", "DD 5.1"),
			),
			want: "Ultravioleta 2006 PAL DVD REMUX DUAL DD 5.1",
		},
		{
			name: "DVDRip uses system source without resolution",
			request: api.ReleaseNameRequest{
				Category:    "MOVIE",
				Type:        "DVDRIP",
				Title:       "Old Movie",
				Year:        1999,
				Resolution:  "480p",
				Source:      "NTSC DVD",
				VideoEncode: "XviD",
			},
			languages: nobsLanguageFacts(nobsAudioTrackFact("Spanish", "DD 2.0")),
			want:      "Old Movie 1999 NTSC DVDRip ESP DD 2.0 XviD",
		},
		{
			name: "Latin Spanish uses LAT code",
			request: api.ReleaseNameRequest{
				Category:   "MOVIE",
				Type:       "WEBDL",
				Title:      "Latina",
				Year:       2024,
				Resolution: "1080p",
				VideoCodec: "H.264",
			},
			languages: nobsLanguageFacts(nobsAudioTrackFact("Spanish (Latin America)", "DD+ 5.1")),
			want:      "Latina 2024 1080p WEB-DL LAT DD+ 5.1 H.264",
		},
		{
			name: "DE is ALE and French FRA",
			request: api.ReleaseNameRequest{
				Category:   "MOVIE",
				Type:       "WEBDL",
				Title:      "Multi",
				Year:       2024,
				Resolution: "1080p",
				VideoCodec: "H.264",
				Tag:        "-GRP",
			},
			languages: nobsLanguageFacts(
				nobsAudioTrackFact("French", "DD 5.1"),
				nobsAudioTrackFact("German", "DD 5.1"),
				nobsAudioTrackFact("Spanish", "DD 5.1"),
			),
			want: "Multi 2024 1080p WEB-DL ESP DD 5.1 FRA DD 5.1 ALE DD 5.1 H.264-GRP",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			subject := nobsSubject(t, test.request)
			subject.LanguageFacts = test.languages
			subject.SubtitleLanguages = test.subtitles
			subject.LanguageFacts.SubtitleLanguages = test.subtitles
			subject.SeasonInt = test.seasonInt
			subject.EpisodeInt = test.episodeInt
			if got := nobsName(t, subject); got != test.want {
				t.Fatalf("name = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNOBSNamingManualAndOpaqueBehavior(t *testing.T) {
	t.Parallel()
	subject := nobsSubject(t, api.ReleaseNameRequest{
		Category:   "MOVIE",
		Type:       "WEBDL",
		Title:      "Example",
		Year:       2026,
		Resolution: "1080p",
		VideoCodec: "H.264",
		Tag:        "-NOGRP",
	})
	subject.LanguageFacts = nobsLanguageFacts(nobsAudioTrackFact("Spanish", "DD+ 5.1"))
	if got, want := nobsName(t, subject), "Example 2026 1080p WEB-DL ESP DD+ 5.1 H.264"; got != want {
		t.Fatalf("no-group name = %q, want %q", got, want)
	}
	requested := "Opaque Manual Name"
	if got := nobsNameWithOverride(t, subject, &requested); got != requested {
		t.Fatalf("opaque name = %q, want %q", got, requested)
	}
}

func nobsSubject(t *testing.T, request api.ReleaseNameRequest) api.UploadSubject {
	t.Helper()
	result := metadata.BuildReleaseName(request, api.NopLogger{})
	if result.GeneratedName == nil {
		t.Fatal("generated name document is missing")
	}
	season := parseNOBSPositive(request.Season, "S")
	episode := parseNOBSPositive(request.Episode, "E")
	return api.UploadSubject{
		SourcePath:       "nobs",
		ReleaseName:      result.Name,
		ReleaseNameNoTag: result.NameNoTag,
		GeneratedName:    result.GeneratedName,
		Identity: api.ExternalIdentity{
			SourcePath: "nobs",
			Generation: 1,
			Category:   api.CanonicalCategory(request.Category),
		},
		Release: api.ReleaseInfo{
			Category:   request.Category,
			Title:      request.Title,
			Year:       request.Year,
			Resolution: request.Resolution,
			Source:     request.Source,
			Group:      strings.TrimPrefix(request.Tag, "-"),
		},
		Type:        request.Type,
		DiscType:    request.DiscType,
		Source:      request.Source,
		VideoCodec:  request.VideoCodec,
		VideoEncode: request.VideoEncode,
		Audio:       request.Audio,
		HDR:         request.HDR,
		Tag:         request.Tag,
		SeasonInt:   season,
		EpisodeInt:  episode,
	}
}

func parseNOBSPositive(value, prefix string) int {
	trimmed := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(value)), prefix)
	number, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0
	}
	return number
}

func nobsLanguageFacts(tracks ...api.MediaTrackFacts) api.LanguageFacts {
	languages := make([]string, 0, len(tracks))
	for _, track := range tracks {
		languages = append(languages, track.Languages...)
	}
	return api.LanguageFacts{Tracks: tracks, ProgrammeLanguages: languages}
}

func nobsAudioTrackFact(language, label string) api.MediaTrackFacts {
	return api.MediaTrackFacts{
		Kind:       api.MediaTrackAudio,
		Role:       api.AudioRoleProgramme,
		Languages:  []string{language},
		Codec:      label,
		AudioLabel: label,
	}
}

func nobsName(t *testing.T, subject api.UploadSubject) string {
	t.Helper()
	return nobsNameWithOverride(t, subject, nil)
}

func nobsNameWithOverride(t *testing.T, subject api.UploadSubject, requested *string) string {
	t.Helper()
	prepared, failure := trackers.PrepareInputWithReleaseNamePolicy(trackers.PreparationInput{
		Tracker:             "NOBS",
		Meta:                subject,
		RequestedUploadName: requested,
	}, namePolicy())
	if failure != nil {
		t.Fatal(failure)
	}
	name, err := prepared.ReviewedUploadName()
	if err != nil {
		t.Fatal(err)
	}
	return name
}
