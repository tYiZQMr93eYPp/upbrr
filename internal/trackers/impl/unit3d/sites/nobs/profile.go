// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import (
	"github.com/autobrr/upbrr/internal/trackers"
	"github.com/autobrr/upbrr/internal/trackers/impl/unit3d"
)

// Profile returns NOBS's Unit3D site manifest.
func Profile() unit3d.Profile {
	return unit3d.Profile{
		Name:              "NOBS",
		BaseURL:           "https://nobs.rawsmoke.net",
		Rules:             Rules(),
		ValidationPolicy:  ValidationPolicy(),
		ReleaseNamePolicy: namePolicy(),
		DupePolicy: &trackers.DupePolicy{
			ID:         "nobs/duplicate/v1",
			EvidenceID: "nobs-upload-guide",
			SearchScope: trackers.DupeSearchScope{
				MaxPages: 100,
			},
			SlotDimensions: []trackers.DupeDimension{
				trackers.DupeDimensionType,
				trackers.DupeDimensionResolution,
			},
		},
		Site: unit3d.SiteProfile{
			AllowSeasonZeroEpisodes:        true,
			CategoryIDs:                    categoryIDs,
			ResolveCategoryID:              categoryID,
			DescriptionThumbnailSize:       600,
			UnavailableDescriptionControls: []string{"logo", "ThumbnailSize"},
			FinalizeDescription:            finalizeDescription,
		},
	}
}
