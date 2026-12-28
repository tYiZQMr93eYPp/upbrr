// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"regexp"
	"strings"

	descriptionunit3d "github.com/autobrr/upbrr/internal/description/unit3d"
	"github.com/autobrr/upbrr/pkg/api"
)

var (
	nobsLinkedImagePattern       = regexp.MustCompile(`(?is)\[url=[^\]]+\]\s*(\[img(?:=[^\]]*)?\][^\[]*?\[/img\])\s*\[/url\]`)
	nobsUploaderSignaturePattern = regexp.MustCompile(`(?is)\[(?:right|align=right)\]\s*\[url=https://github\.com/(?:Audionut|autobrr)/upbrr\].*?\[/url\]\s*\[/(?:right|align)\]`)
)

// finalizeDescription applies NOBS's direct centered screenshot markup and
// removes uploader attribution footers the site does not allow.
func finalizeDescription(description string, _ api.UploadSubject, _ int) string {
	value := strings.TrimSpace(description)
	if value == "" {
		return ""
	}
	value = strings.ReplaceAll(value, descriptionunit3d.DefaultSignature, "")
	value = nobsUploaderSignaturePattern.ReplaceAllString(value, "")
	value = nobsLinkedImagePattern.ReplaceAllString(value, "$1")
	return strings.TrimSpace(value)
}
