// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/autobrr/upbrr/internal/trackers"
	"github.com/autobrr/upbrr/internal/trackers/impl/unit3d"
	"github.com/autobrr/upbrr/pkg/api"
)

const nobsMinimumScreenshots = 4

var (
	nobsReservedNames = map[string]struct{}{
		"CON":  {},
		"PRN":  {},
		"AUX":  {},
		"NUL":  {},
		"COM1": {},
		"COM2": {},
		"COM3": {},
		"COM4": {},
		"COM5": {},
		"COM6": {},
		"COM7": {},
		"COM8": {},
		"COM9": {},
		"LPT1": {},
		"LPT2": {},
		"LPT3": {},
		"LPT4": {},
		"LPT5": {},
		"LPT6": {},
		"LPT7": {},
		"LPT8": {},
		"LPT9": {},
	}
	nobsCenterBlockPattern     = regexp.MustCompile(`(?is)\[center\](.*?)\[/center\]`)
	nobsSizedScreenshotPattern = regexp.MustCompile(`(?is)\[img=600\]\s*(https?://[^\s\[]+?)\s*\[/img\]`)
)

// ValidationPolicy enforces NOBS's upload-guide and description requirements.
func ValidationPolicy() trackers.ValidationPolicyBinding {
	return trackers.ValidationPolicyBinding{
		ID:    "unit3d-nobs-policy-v1",
		Check: checkRules,
	}
}

func checkRules(ctx context.Context, meta api.TrackerValidationSubject, _ api.Logger) ([]api.RuleFailure, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("context canceled: %w", err)
	}
	var failures []api.RuleFailure
	disc := unit3d.IsDiscType(meta.DiscType) ||
		strings.EqualFold(strings.TrimSpace(meta.Type), "DISC") ||
		strings.EqualFold(strings.TrimSpace(meta.Release.Type), "DISC")
	if !disc && !strings.EqualFold(strings.TrimSpace(meta.Container), "mkv") {
		failures = append(failures, trackers.NewRuleFailure(
			"nobs_container",
			"NOBS requires a Matroska (.mkv) container for non-disc uploads.",
			api.RuleDispositionStrict,
		))
	}
	failures = append(failures, nobsFilenameFailures(meta)...)
	failures = append(failures, nobsRequiredAssetFailures(meta)...)
	if meta.DescriptionGroupsFinal {
		failures = append(failures, nobsDescriptionFailures(meta)...)
	}
	return failures, nil
}

func nobsFilenameFailures(meta api.TrackerValidationSubject) []api.RuleFailure {
	var failures []api.RuleFailure
	seen := make(map[string]struct{})
	for _, name := range nobsContentNames(meta) {
		if _, duplicate := seen[name]; duplicate {
			continue
		}
		seen[name] = struct{}{}
		if reason := nobsInvalidContentName(name); reason != "" {
			failures = append(failures, trackers.NewRuleFailure(
				"nobs_invalid_filename",
				fmt.Sprintf("NOBS rejects file or folder name %q: %s (Invalid Filenames In Torrent Files!).", name, reason),
				api.RuleDispositionStrict,
			))
		}
	}
	return failures
}

// nobsContentNames lists every file and folder name included in the prepared
// torrent scope. Single-file uploads use the selected file name only. Raw path
// elements are kept so trailing dots and spaces are still detected.
func nobsContentNames(meta api.TrackerValidationSubject) []string {
	var names []string
	sourceParts := splitNOBSRawPath(meta.SourcePath)
	if len(sourceParts) > 0 && meta.PackageFacts.Scope != api.SubmissionContentScopeSingleFile {
		names = append(names, sourceParts[len(sourceParts)-1])
	}
	for _, entry := range meta.FileList {
		parts := splitNOBSRawPath(entry)
		if len(parts) == 0 {
			continue
		}
		if meta.PackageFacts.Scope == api.SubmissionContentScopeSingleFile {
			names = append(names, parts[len(parts)-1])
			continue
		}
		relative := parts
		switch {
		case len(sourceParts) > 0 && len(parts) > len(sourceParts) && nobsPathHasPrefix(parts, sourceParts):
			relative = parts[len(sourceParts):]
		case len(sourceParts) > 0 && nobsPathHasPrefix(parts, sourceParts):
			continue
		case nobsAbsolutePath(entry):
			relative = parts[len(parts)-1:]
		}
		for _, part := range relative {
			if part != "" && part != "." && part != ".." {
				names = append(names, part)
			}
		}
	}
	return names
}

func splitNOBSRawPath(value string) []string {
	trimmed := strings.TrimRight(strings.ReplaceAll(value, `\`, "/"), "/")
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, "/")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func nobsPathHasPrefix(parts []string, prefix []string) bool {
	if len(parts) < len(prefix) {
		return false
	}
	for index := range prefix {
		if !strings.EqualFold(parts[index], prefix[index]) {
			return false
		}
	}
	return true
}

func nobsAbsolutePath(value string) bool {
	trimmed := strings.TrimSpace(value)
	if strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, `\\`) {
		return true
	}
	return len(trimmed) >= 2 && trimmed[1] == ':'
}

func nobsInvalidContentName(name string) string {
	if strings.ContainsAny(name, `\/:*?"<>|`) {
		return `contains a forbidden character (\ / : * ? " < > |)`
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return "ends with a dot or space"
	}
	base := name
	if index := strings.IndexByte(base, '.'); index >= 0 {
		base = base[:index]
	}
	if _, reserved := nobsReservedNames[strings.ToUpper(strings.TrimSpace(base))]; reserved {
		return "uses a reserved Windows device name"
	}
	return ""
}

func nobsDescriptionFailures(meta api.TrackerValidationSubject) []api.RuleFailure {
	images := make(map[string]struct{})
	for _, block := range nobsCenterBlockPattern.FindAllStringSubmatch(meta.DescriptionOverride, -1) {
		for _, match := range nobsSizedScreenshotPattern.FindAllStringSubmatch(block[1], -1) {
			rawURL := strings.TrimSpace(match[1])
			if nobsDirectImageURL(rawURL) {
				images[rawURL] = struct{}{}
			}
		}
	}
	if len(images) < nobsMinimumScreenshots {
		return []api.RuleFailure{trackers.NewRuleFailure(
			"nobs_description_screenshots",
			fmt.Sprintf("NOBS requires at least %d distinct direct screenshots inside centered [img=600] tags in the final description.", nobsMinimumScreenshots),
			api.RuleDispositionStrict,
		)}
	}
	return nil
}

func nobsDirectImageURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return false
	}
	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".avif", ".gif":
		return true
	default:
		return false
	}
}

func nobsRequiredAssetFailures(meta api.TrackerValidationSubject) []api.RuleFailure {
	var requirements []trackers.AssetRequirement
	switch strings.ToUpper(strings.TrimSpace(meta.DiscType)) {
	case "BDMV":
		requirements = append(requirements, trackers.AssetRequirement{Kind: trackers.AssetKindBDInfo})
	case "DVD":
		requirements = append(requirements, trackers.AssetRequirement{Kind: trackers.AssetKindDVDVOBMediaInfo})
	default:
		requirements = append(requirements, trackers.AssetRequirement{Kind: trackers.AssetKindMediaInfoText})
	}
	return trackers.ValidateRequiredAssets(meta.AssetFacts, trackers.RequiredAssetPolicy{
		Evidence: trackers.EvidencePredicatePolicy{
			Rule:                       "nobs_required_assets",
			ViolationDisposition:       api.RuleDispositionStrict,
			MissingEvidenceDisposition: api.RuleDispositionAdvisory,
		},
		Requirements: requirements,
	})
}
