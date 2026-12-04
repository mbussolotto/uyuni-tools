// SPDX-FileCopyrightText: 2026 SUSE LLC
//
// SPDX-License-Identifier: Apache-2.0

package utils

import "testing"

func TestDemoFailsOnPurpose(t *testing.T) {
	t.Fatal("this failure is on purpose")
}
