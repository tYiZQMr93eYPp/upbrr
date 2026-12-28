// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"slices"
	"testing"

	"github.com/autobrr/upbrr/internal/trackers"
	"github.com/autobrr/upbrr/internal/trackers/impl/unit3d"
	"github.com/autobrr/upbrr/pkg/api"
)

func TestProfileIdentityAndPolicies(t *testing.T) {
	t.Parallel()
	profile := Profile()
	if profile.Name != "NOBS" || profile.BaseURL != "https://nobs.rawsmoke.net" {
		t.Fatalf("profile identity = %q %q", profile.Name, profile.BaseURL)
	}
	if profile.DescriptionGroup != "" || profile.Site.DescriptionThumbnailSize != 600 {
		t.Fatalf("description settings = %q %d", profile.DescriptionGroup, profile.Site.DescriptionThumbnailSize)
	}
	if !profile.Site.AllowSeasonZeroEpisodes {
		t.Fatal("expected special season-zero episodes to be allowed")
	}
	if profile.ValidationPolicy.ID != "unit3d-nobs-policy-v1" {
		t.Fatalf("validation policy ID = %q", profile.ValidationPolicy.ID)
	}
	if profile.ReleaseNamePolicy.ID != "unit3d/nobs/v1" || profile.ReleaseNamePolicy.Structured == nil {
		t.Fatalf("release name policy = %#v", profile.ReleaseNamePolicy)
	}
	if profile.DupePolicy == nil || profile.DupePolicy.ID != "nobs/duplicate/v1" ||
		!slices.Equal(profile.DupePolicy.SlotDimensions, []trackers.DupeDimension{
			trackers.DupeDimensionType, trackers.DupeDimensionResolution,
		}) {
		t.Fatalf("dupe policy = %#v", profile.DupePolicy)
	}
	if policy := unit3d.NewWithProfile(profile).Rules(); !policy.BlockAdult {
		t.Fatal("expected adult content to be blocked")
	}
}

func TestCategoryMapping(t *testing.T) {
	t.Parallel()
	if got := categoryIDs(api.CanonicalCategoryMovie); !slices.Equal(got, []string{"1", "4"}) {
		t.Fatalf("movie categories = %v", got)
	}
	if got := categoryIDs(api.CanonicalCategoryTV); !slices.Equal(got, []string{"2", "5"}) {
		t.Fatalf("TV categories = %v", got)
	}
	tests := []struct {
		name string
		meta api.UploadSubject
		want string
	}{
		{
			name: "movie",
			meta: api.UploadSubject{Identity: api.ExternalIdentity{Category: api.CanonicalCategoryMovie}},
			want: "1",
		},
		{
			name: "TV",
			meta: api.UploadSubject{Identity: api.ExternalIdentity{Category: api.CanonicalCategoryTV}},
			want: "2",
		},
		{
			name: "anime movie",
			meta: api.UploadSubject{Identity: api.ExternalIdentity{Category: api.CanonicalCategoryMovie}, Anime: true},
			want: "4",
		},
		{
			name: "anime TV",
			meta: api.UploadSubject{Identity: api.ExternalIdentity{Category: api.CanonicalCategoryTV}, Anime: true},
			want: "5",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := categoryID(test.meta); got != test.want {
				t.Fatalf("category ID = %q, want %q", got, test.want)
			}
		})
	}
}

func TestFinalizeDescriptionUsesDirectScreenshotsAndRemovesSignature(t *testing.T) {
	t.Parallel()
	input := "[center][url=https://ibb.co/page][img=600]https://i.ibb.co/page/shot.jpg[/img][/url] " +
		"[img=600]https://i.ibb.co/page/shot2.jpg[/img][/center]\n" +
		"[right][url=https://github.com/autobrr/upbrr][size=4]Uploaded by upbrr[/size][/url][/right]"
	got := finalizeDescription(input, api.UploadSubject{}, 600)
	want := "[center][img=600]https://i.ibb.co/page/shot.jpg[/img] [img=600]https://i.ibb.co/page/shot2.jpg[/img][/center]"
	if got != want {
		t.Fatalf("description = %q, want %q", got, want)
	}
}
