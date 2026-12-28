// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"strings"

	"github.com/autobrr/upbrr/internal/trackers/impl/unit3d"
	"github.com/autobrr/upbrr/pkg/api"
)

func categoryIDs(category api.CanonicalCategory) []string {
	return map[api.CanonicalCategory][]string{
		api.CanonicalCategoryMovie: {"1", "4"},
		api.CanonicalCategoryTV:    {"2", "5"},
	}[category]
}

func categoryID(meta api.UploadSubject) string {
	if meta.Anime {
		category := unit3d.Category(meta)
		if strings.EqualFold(category, "MOVIE") {
			return "4"
		}
		if strings.EqualFold(category, "TV") {
			return "5"
		}
	}
	return unit3d.DefaultCategoryID(meta)
}
