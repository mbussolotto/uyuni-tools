// SPDX-FileCopyrightText: 2026 SUSE LLC
//
// SPDX-License-Identifier: Apache-2.0

package utils

// DemoLongLine returns a string, and this comment does not end with a period
func DemoLongLine() string {
	return "this line is much longer than the limit of one hundred and twenty characters that the linter enforces here, on purpose"
}
