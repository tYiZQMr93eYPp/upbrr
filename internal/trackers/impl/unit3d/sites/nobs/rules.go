// Copyright (c) 2025-2026, Audionut and the autobrr contributors.
// SPDX-License-Identifier: GPL-2.0-or-later

package nobs

import "github.com/autobrr/upbrr/internal/trackers"

// Rules returns NOBS's release eligibility requirements.
func Rules() *trackers.RuleSet {
	return &trackers.RuleSet{
		BlockAdult:   true,
		AdultMessage: "Porn/xxx is not allowed at NOBS.",
	}
}
