// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"context"
	"strings"
	"testing"

	"github.com/autobrr/upbrr/pkg/api"
)

func nobsValidationSubject() api.TrackerValidationSubject {
	return api.TrackerValidationSubject{
		SourcePath: "Example Show",
		FileList: []string{
			"Example Show/Example Show S01E01.mkv",
		},
		Container: "mkv",
		Type:      "WEBDL",
		Identity:  api.ExternalIdentity{Category: api.CanonicalCategoryTV},
		Release:   api.ReleaseInfo{Resolution: "1080p"},
		AssetFacts: api.AssetFacts{
			Status: api.MetadataEvidenceStatusComplete,
			MediaInfoText: api.AssetEvidence{
				Status: api.MetadataEvidenceStatusComplete,
				Ready:  true,
				Count:  1,
			},
		},
	}
}

func TestValidationRejectsInvalidContentNames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		mutate     func(*api.TrackerValidationSubject)
		wantFailed bool
	}{
		{name: "valid names"},
		{
			name: "valid accents and punctuation",
			mutate: func(s *api.TrackerValidationSubject) {
				s.SourcePath = "El señor - La comunidad & 'amigos' ñ"
				s.FileList = []string{"El señor - La comunidad & 'amigos' ñ/El señor - La comunidad & 'amigos'.mkv"}
			},
		},
		{
			name: "forbidden colon",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/Example: Show.mkv"}
			},
			wantFailed: true,
		},
		{
			name: "forbidden question mark",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/Who?.mkv"}
			},
			wantFailed: true,
		},
		{
			name: "forbidden folder character",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/Season 1|Extras/Episode.mkv"}
			},
			wantFailed: true,
		},
		{
			name: "reserved Windows name",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/CON.mkv"}
			},
			wantFailed: true,
		},
		{
			name: "reserved Windows name with extension",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/com1.mkv"}
			},
			wantFailed: true,
		},
		{
			name: "trailing space",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/Episode.mkv "}
			},
			wantFailed: true,
		},
		{
			name: "trailing dot",
			mutate: func(s *api.TrackerValidationSubject) {
				s.FileList = []string{"Example Show/Episode.mkv."}
			},
			wantFailed: true,
		},
		{
			name: "single-file torrent ignores source folder name",
			mutate: func(s *api.TrackerValidationSubject) {
				s.SourcePath = "Bad:Folder"
				s.PackageFacts.Scope = api.SubmissionContentScopeSingleFile
				s.FileList = []string{"Bad:Folder/Good Episode.mkv"}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			subject := nobsValidationSubject()
			if test.mutate != nil {
				test.mutate(&subject)
			}
			failures, err := checkRules(context.Background(), subject, api.NopLogger{})
			if err != nil {
				t.Fatal(err)
			}
			failed := hasNOBSFailure(failures, "nobs_invalid_filename")
			if failed != test.wantFailed {
				t.Fatalf("filename failure = %t, want %t: %#v", failed, test.wantFailed, failures)
			}
		})
	}
}

func TestValidationRequiresContainerAndScreenshots(t *testing.T) {
	t.Parallel()
	subject := nobsValidationSubject()
	subject.Container = "mp4"
	failures, err := checkRules(context.Background(), subject, api.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	if !hasNOBSFailure(failures, "nobs_container") {
		t.Fatalf("expected container failure: %#v", failures)
	}

	disc := nobsValidationSubject()
	disc.Type = "DISC"
	disc.DiscType = "BDMV"
	disc.Container = ""
	disc.AssetFacts.BDInfo = api.AssetEvidence{
		Status: api.MetadataEvidenceStatusComplete,
		Ready:  true,
		Count:  1,
	}
	failures, err = checkRules(context.Background(), disc, api.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	if hasNOBSFailure(failures, "nobs_container") {
		t.Fatalf("disc upload should not require MKV container: %#v", failures)
	}

	descriptions := []struct {
		name        string
		description string
		wantFailed  bool
	}{
		{
			name: "four centered direct screenshots",
			description: "[center][img=600]https://i.ibb.co/a/1.jpg[/img] [img=600]https://i.ibb.co/a/2.png[/img]\n" +
				"[img=600]https://i.ibb.co/a/3.jpg[/img] [img=600]https://i.ibb.co/a/4.jpg[/img][/center]",
		},
		{
			name: "three screenshots",
			description: "[center][img=600]https://i.ibb.co/a/1.jpg[/img] [img=600]https://i.ibb.co/a/2.png[/img] " +
				"[img=600]https://i.ibb.co/a/3.jpg[/img][/center]",
			wantFailed: true,
		},
		{
			name: "viewer links are not direct images",
			description: "[center][img=600]https://ibb.co/a1[/img] [img=600]https://ibb.co/a2[/img] " +
				"[img=600]https://ibb.co/a3[/img] [img=600]https://ibb.co/a4[/img][/center]",
			wantFailed: true,
		},
		{
			name: "screenshots outside center block",
			description: "[img=600]https://i.ibb.co/a/1.jpg[/img] [img=600]https://i.ibb.co/a/2.png[/img] " +
				"[img=600]https://i.ibb.co/a/3.jpg[/img] [img=600]https://i.ibb.co/a/4.jpg[/img]",
			wantFailed: true,
		},
		{
			name: "wrong width",
			description: "[center][img=350]https://i.ibb.co/a/1.jpg[/img] [img=350]https://i.ibb.co/a/2.png[/img] " +
				"[img=350]https://i.ibb.co/a/3.jpg[/img] [img=350]https://i.ibb.co/a/4.jpg[/img][/center]",
			wantFailed: true,
		},
	}
	for _, test := range descriptions {
		t.Run(test.name, func(t *testing.T) {
			subject := nobsValidationSubject()
			subject.DescriptionGroupsFinal = true
			subject.DescriptionOverride = test.description
			failures, err := checkRules(context.Background(), subject, api.NopLogger{})
			if err != nil {
				t.Fatal(err)
			}
			failed := hasNOBSFailure(failures, "nobs_description_screenshots")
			if failed != test.wantFailed {
				t.Fatalf("description failure = %t, want %t: %#v", failed, test.wantFailed, failures)
			}
			for _, failure := range failures {
				if failure.Rule == "nobs_description_screenshots" && !strings.Contains(failure.Reason, "4") {
					t.Fatalf("reason should name the minimum: %q", failure.Reason)
				}
			}
		})
	}
}

func TestValidationRequiresMediaInfoText(t *testing.T) {
	t.Parallel()
	subject := nobsValidationSubject()
	subject.AssetFacts = api.AssetFacts{Status: api.MetadataEvidenceStatusComplete}
	failures, err := checkRules(context.Background(), subject, api.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	failure, ok := findNOBSFailure(failures, "nobs_required_assets_mediainfo_text")
	if !ok || failure.Disposition != api.RuleDispositionAdvisory {
		t.Fatalf("expected advisory missing-evidence failure: %#v", failures)
	}

	subject.AssetFacts.MediaInfoText = api.AssetEvidence{Status: api.MetadataEvidenceStatusComplete}
	failures, err = checkRules(context.Background(), subject, api.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	failure, ok = findNOBSFailure(failures, "nobs_required_assets_mediainfo_text")
	if !ok || failure.Disposition != api.RuleDispositionStrict {
		t.Fatalf("expected strict MediaInfo failure: %#v", failures)
	}
}

func TestValidationStablePolicy(t *testing.T) {
	t.Parallel()
	policy := ValidationPolicy()
	if policy.ID != "unit3d-nobs-policy-v1" {
		t.Fatalf("policy ID = %q", policy.ID)
	}
	if _, err := policy.Check(context.Background(), nobsValidationSubject(), nil); err != nil {
		t.Fatalf("policy check: %v", err)
	}
}

func hasNOBSFailure(failures []api.RuleFailure, rule string) bool {
	_, ok := findNOBSFailure(failures, rule)
	return ok
}

func findNOBSFailure(failures []api.RuleFailure, rule string) (api.RuleFailure, bool) {
	for _, failure := range failures {
		if failure.Rule == rule {
			return failure, true
		}
	}
	return api.RuleFailure{}, false
}
