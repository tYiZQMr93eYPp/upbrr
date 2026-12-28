// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/autobrr/upbrr/internal/config"
	"github.com/autobrr/upbrr/internal/languageutil"
	"github.com/autobrr/upbrr/internal/trackers"
	"github.com/autobrr/upbrr/internal/trackers/impl/unit3d"
	"github.com/autobrr/upbrr/pkg/api"
)

var nobsAudioLabelReplacer = strings.NewReplacer(
	"Dolby TrueHD", "TrueHD",
	"Dolby Digital Plus", "DD+",
	"Dolby Digital", "DD",
	"DTS-HD Master Audio", "DTS-HD MA",
	"DTS-HD High Resolution Audio", "DTS-HD HRA",
	"DTS-HD High Res Audio", "DTS-HD HRA",
	"E-AC-3", "DD+",
	"E-AC3", "DD+",
	"EAC3", "DD+",
	"DDP", "DD+",
	"AC-3", "DD",
	"AC3", "DD",
)

func namePolicy() trackers.ReleaseNamePolicyBinding {
	return trackers.StructuredReleaseNamePolicy("unit3d/nobs/v1", trackers.StructuredNamePolicy{
		Defaults: applyNOBSNameDefaults,
	})
}

func applyNOBSNameDefaults(editor *trackers.NameEditor, meta api.UploadSubject, _ config.TrackerConfig) error {
	if err := editor.MoveBefore(api.NameRoleAlternateTitle, api.NameRoleYear); err != nil {
		return fmt.Errorf("move NOBS alternate title before year: %w", err)
	}
	if strings.EqualFold(unit3d.Category(meta), "TV") && meta.SeasonInt > 0 {
		if err := editor.Omit(api.NameRoleEpisodeTitle); err != nil {
			return fmt.Errorf("omit NOBS episode title: %w", err)
		}
	}
	if err := applyNOBSDVDNames(editor, meta); err != nil {
		return err
	}
	anchor := api.NameRoleResolution
	if component, _ := editor.Component(anchor); !component.Present {
		anchor = api.NameRoleRepack
	}
	if component, _ := editor.Component(anchor); component.Present {
		for _, role := range []api.ReleaseNameRole{api.NameRoleEdition, api.NameRoleEditionDisplay} {
			if err := editor.MoveAfter(role, anchor); err != nil {
				return fmt.Errorf("move NOBS %s after %s: %w", role, anchor, err)
			}
		}
	}
	if err := applyNOBSAudio(editor, meta); err != nil {
		return err
	}
	if err := normalizeNOBSHi10P(editor, meta); err != nil {
		return err
	}
	return omitNOBSNoGroup(editor, meta)
}

func applyNOBSDVDNames(editor *trackers.NameEditor, meta api.UploadSubject) error {
	releaseType := strings.ToUpper(strings.TrimSpace(meta.Type))
	source := strings.ToUpper(strings.TrimSpace(meta.Source))
	discType := strings.ToUpper(strings.TrimSpace(meta.DiscType))
	dvdRip := releaseType == "DVDRIP"
	if !dvdRip && discType != "DVD" && !strings.Contains(source, "DVD") {
		return nil
	}
	if dvdRip {
		label := "DVDRip"
		if system := nobsDVDSystem(meta); system != "" {
			label = system + " DVDRip"
		}
		if err := editor.Set(api.NameRoleSource, label); err != nil {
			return fmt.Errorf("set NOBS DVDRip source: %w", err)
		}
		if err := editor.Include(api.NameRoleSource); err != nil {
			return fmt.Errorf("include NOBS DVDRip source: %w", err)
		}
		if err := editor.Omit(api.NameRoleVideoFormat); err != nil {
			return fmt.Errorf("omit NOBS DVDRip video format: %w", err)
		}
	} else if releaseType == "ENCODE" || releaseType == "REMUX" {
		if err := unit3d.ApplyDVDNameDefaults(editor, meta, false); err != nil {
			return fmt.Errorf("apply NOBS DVD naming: %w", err)
		}
	}
	if err := editor.Omit(api.NameRoleResolution); err != nil {
		return fmt.Errorf("omit NOBS DVD resolution: %w", err)
	}
	if discType == "DVD" && (releaseType == "DISC" || releaseType == "REMUX") {
		if err := editor.Omit(api.NameRoleVideoCodec); err != nil {
			return fmt.Errorf("omit NOBS DVD video codec: %w", err)
		}
	}
	return nil
}

func nobsDVDSystem(meta api.UploadSubject) string {
	source := strings.ToUpper(strings.TrimSpace(meta.Source))
	switch {
	case strings.Contains(source, "PAL"):
		return "PAL"
	case strings.Contains(source, "NTSC"):
		return "NTSC"
	}
	switch strings.ToLower(strings.TrimSpace(meta.Release.Resolution)) {
	case "576i", "576p":
		return "PAL"
	case "480i", "480p":
		return "NTSC"
	}
	return ""
}

type nobsAudioTrack struct {
	lang      string
	audio     string
	code      string
	isSpanish bool
}

func applyNOBSAudio(editor *trackers.NameEditor, meta api.UploadSubject) error {
	for _, role := range []api.ReleaseNameRole{api.NameRoleDualAudio, api.NameRoleDubbed, api.NameRoleLanguageMarker} {
		if err := editor.Omit(role); err != nil {
			return fmt.Errorf("omit NOBS %s: %w", role, err)
		}
	}
	value := nobsAudioValue(meta)
	if value == "" {
		return nil
	}
	if err := editor.Set(api.NameRoleAudio, value); err != nil {
		return fmt.Errorf("set NOBS audio: %w", err)
	}
	if err := editor.Include(api.NameRoleAudio); err != nil {
		return fmt.Errorf("include NOBS audio: %w", err)
	}
	return nil
}

func nobsAudioValue(meta api.UploadSubject) string {
	tracks := nobsProgrammeAudioTracks(meta)
	if len(tracks) == 0 {
		return ""
	}
	hasSpanish := slices.ContainsFunc(tracks, func(track nobsAudioTrack) bool { return track.isSpanish })
	if hasSpanish {
		if len(tracks) == 1 {
			return tracks[0].code + " " + tracks[0].audio
		}
		if len(tracks) == 2 {
			espIndex, otherIndex := -1, -1
			for index, track := range tracks {
				if track.code == "ESP" {
					espIndex = index
				} else if !track.isSpanish {
					otherIndex = index
				}
			}
			if espIndex >= 0 && otherIndex >= 0 &&
				strings.EqualFold(tracks[espIndex].audio, tracks[otherIndex].audio) &&
				nobsOriginalMatches(meta, tracks[otherIndex].lang) {
				return "DUAL " + tracks[espIndex].audio
			}
		}
		ordered := slices.Clone(tracks)
		slices.SortStableFunc(ordered, func(left, right nobsAudioTrack) int {
			return nobsSpanishOrder(left) - nobsSpanishOrder(right)
		})
		parts := make([]string, 0, len(ordered))
		for _, track := range ordered {
			parts = append(parts, track.code+" "+track.audio)
		}
		return strings.Join(parts, " ")
	}
	marker := "VO"
	if nobsHasSpanishSubtitle(meta) {
		marker = "VOSE"
	}
	parts := make([]string, 0, len(tracks))
	for _, track := range tracks {
		parts = append(parts, track.code+" "+track.audio)
	}
	return marker + " " + strings.Join(parts, " ")
}

func nobsSpanishOrder(track nobsAudioTrack) int {
	switch track.code {
	case "ESP":
		return 0
	case "LAT":
		return 1
	default:
		return 2
	}
}

func nobsOriginalMatches(meta api.UploadSubject, language string) bool {
	facts := meta.LanguageFacts
	if !facts.OriginalLanguagesKnown || len(facts.OriginalLanguages) == 0 {
		return true
	}
	code := languageutil.NormalizeLanguageCode(language)
	for _, original := range facts.OriginalLanguages {
		if languageutil.SameLanguage(original, language) {
			return true
		}
		if code != "" && languageutil.NormalizeLanguageCode(original) == code {
			return true
		}
	}
	return false
}

func nobsProgrammeAudioTracks(meta api.UploadSubject) []nobsAudioTrack {
	var tracks []nobsAudioTrack
	seen := make(map[string]struct{})
	for index := range meta.LanguageFacts.Tracks {
		track := &meta.LanguageFacts.Tracks[index]
		if track.Kind != api.MediaTrackAudio || track.Commentary {
			continue
		}
		if track.Role != "" && track.Role != api.AudioRoleProgramme && track.Role != api.AudioRoleAlternateMix {
			continue
		}
		language := firstNOBSLanguage(track.Languages)
		if language == "" {
			continue
		}
		code, isSpanish := nobsLanguageCode(language)
		if code == "" {
			continue
		}
		audio := nobsAudioTrackLabel(*track)
		if audio == "" {
			continue
		}
		if _, duplicate := seen[code]; duplicate {
			continue
		}
		seen[code] = struct{}{}
		tracks = append(tracks, nobsAudioTrack{
			lang:      language,
			audio:     audio,
			code:      code,
			isSpanish: isSpanish,
		})
	}
	if len(tracks) == 0 {
		tracks = nobsFallbackAudioTrack(meta)
	}
	return tracks
}

// nobsFallbackAudioTrack uses aggregate facts only when exactly one programme
// language is known, so each language keeps a single unambiguous audio label.
func nobsFallbackAudioTrack(meta api.UploadSubject) []nobsAudioTrack {
	audio := strings.TrimSpace(meta.Audio)
	if audio == "" {
		return nil
	}
	var languages []string
	for _, language := range meta.AudioLanguages {
		if code, _ := nobsLanguageCode(language); code != "" {
			if !slices.Contains(languages, code) {
				languages = append(languages, code)
			}
		}
	}
	if len(languages) != 1 {
		return nil
	}
	language := firstNOBSLanguage(meta.AudioLanguages)
	if language == "" {
		return nil
	}
	code, isSpanish := nobsLanguageCode(language)
	if code == "" {
		return nil
	}
	label := normalizeNOBSAudioLabel(audio)
	if label == "" {
		return nil
	}
	return []nobsAudioTrack{{
		lang:      language,
		audio:     label,
		code:      code,
		isSpanish: isSpanish,
	}}
}

func firstNOBSLanguage(languages []string) string {
	for _, value := range languages {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		switch strings.ToLower(trimmed) {
		case "und", "undetermined", "unknown", "unknown language", "mul", "multiple", "multiple languages", "zxx", "no linguistic content":
			continue
		}
		if !languageutil.IsIdentifiedLanguage(trimmed) {
			continue
		}
		return trimmed
	}
	return ""
}

func nobsLanguageCode(language string) (code string, spanish bool) {
	lowered := strings.ToLower(strings.TrimSpace(language))
	if lowered == "" {
		return "", false
	}
	iso := languageutil.NormalizeLanguageCode(language)
	if iso == "es" || languageutil.SameLanguage(language, "Spanish") {
		if strings.Contains(lowered, "latin") || strings.Contains(lowered, "latino") ||
			strings.Contains(lowered, "419") || strings.Contains(lowered, "es-mx") {
			return "LAT", true
		}
		return "ESP", true
	}
	switch iso {
	case "ca":
		return "CAT", false
	case "eu":
		return "EUS", false
	case "gl":
		return "GAL", false
	case "en":
		return "ING", false
	case "fr":
		return "FRA", false
	case "de":
		return "ALE", false
	case "it":
		return "ITA", false
	case "pt":
		return "POR", false
	case "ja":
		return "JAP", false
	case "ko":
		return "COR", false
	case "zh":
		return "CHI", false
	case "ru":
		return "RUS", false
	case "nl":
		return "NEE", false
	case "pl":
		return "POL", false
	case "sv":
		return "SUE", false
	case "no", "nb", "nn":
		return "NOR", false
	case "da":
		return "DIN", false
	case "fi":
		return "FIN", false
	case "cs":
		return "CHE", false
	case "hu":
		return "HUN", false
	case "el":
		return "GRE", false
	case "tr":
		return "TUR", false
	case "ar":
		return "ARA", false
	case "he":
		return "HEB", false
	case "hi":
		return "HIN", false
	case "th":
		return "TAI", false
	case "vi":
		return "VIE", false
	case "id":
		return "IND", false
	case "uk":
		return "UCR", false
	case "ro":
		return "RUM", false
	case "bg":
		return "BUL", false
	case "hr":
		return "CRO", false
	case "sr":
		return "SER", false
	case "sk":
		return "ESL", false
	case "fa":
		return "PER", false
	case "ms":
		return "MAL", false
	case "tl":
		return "TAG", false
	}
	display := languageutil.NormalizeLanguageDisplay(language)
	if display == "" {
		display = language
	}
	runes := []rune(strings.ToUpper(strings.TrimSpace(display)))
	if len(runes) > 3 {
		runes = runes[:3]
	}
	return string(runes), false
}

func nobsHasSpanishSubtitle(meta api.UploadSubject) bool {
	lists := [][]string{
		meta.LanguageFacts.SubtitleLanguages,
		meta.LanguageFacts.FullSubtitleLanguages,
		meta.SubtitleLanguages,
	}
	for _, list := range lists {
		for _, language := range list {
			if languageutil.SameLanguage(language, "Spanish") || languageutil.NormalizeLanguageCode(language) == "es" {
				return true
			}
		}
	}
	return false
}

func nobsAudioTrackLabel(track api.MediaTrackFacts) string {
	label := strings.TrimSpace(track.AudioLabel)
	if label != "" {
		return normalizeNOBSAudioLabel(label)
	}
	codec := normalizeNOBSAudioLabel(track.Codec)
	channels := nobsChannelsLabel(track)
	return strings.TrimSpace(codec + " " + channels)
}

func normalizeNOBSAudioLabel(value string) string {
	value = nobsAudioLabelReplacer.Replace(strings.TrimSpace(value))
	return strings.Join(strings.Fields(value), " ")
}

func nobsChannelsLabel(track api.MediaTrackFacts) string {
	if layout := strings.TrimSpace(track.ChannelLayout); layout != "" {
		return layout
	}
	switch track.Channels {
	case 1:
		return "1.0"
	case 2:
		return "2.0"
	case 6:
		return "5.1"
	case 8:
		return "7.1"
	case 0:
		return ""
	default:
		return strconv.Itoa(track.Channels)
	}
}

func normalizeNOBSHi10P(editor *trackers.NameEditor, meta api.UploadSubject) error {
	if nobsHi10PAllowed(meta) {
		return nil
	}
	for _, role := range []api.ReleaseNameRole{api.NameRoleVideoCodec, api.NameRoleVideoEncode} {
		component, ok := editor.Component(role)
		if !ok || !component.Present {
			continue
		}
		value := strings.Join(slices.DeleteFunc(strings.Fields(component.Value), func(field string) bool {
			return strings.EqualFold(field, "Hi10P")
		}), " ")
		if value == component.Value {
			continue
		}
		if value == "" {
			if err := editor.Omit(role); err != nil {
				return fmt.Errorf("omit NOBS Hi10P %s: %w", role, err)
			}
			continue
		}
		if err := editor.Set(role, value); err != nil {
			return fmt.Errorf("remove NOBS Hi10P from %s: %w", role, err)
		}
	}
	return nil
}

func nobsHi10PAllowed(meta api.UploadSubject) bool {
	hdr := strings.ToUpper(strings.TrimSpace(meta.HDR))
	sdr := hdr == "" || hdr == "SDR"
	codec := strings.ToUpper(strings.TrimSpace(meta.VideoCodec + " " + meta.VideoEncode))
	avc := strings.Contains(codec, "AVC") || strings.Contains(codec, "H.264") || strings.Contains(codec, "H264") || strings.Contains(codec, "X264")
	tenBit := strings.Contains(strings.TrimSpace(meta.BitDepth), "10")
	return sdr && avc && tenBit
}

func omitNOBSNoGroup(editor *trackers.NameEditor, meta api.UploadSubject) error {
	tag := strings.TrimSpace(strings.TrimPrefix(meta.Tag, "-"))
	group, ok := editor.Component(api.NameRoleGroup)
	if !ok {
		return nil
	}
	if tag == "" || unit3d.IsNoGroupTag(tag) ||
		(group.Present && unit3d.IsNoGroupTag(strings.TrimPrefix(strings.TrimSpace(group.Value), "-"))) {
		if err := editor.Omit(api.NameRoleGroup); err != nil {
			return fmt.Errorf("omit NOBS group: %w", err)
		}
	}
	return nil
}
