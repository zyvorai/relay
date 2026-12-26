// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package domain

import "testing"

func TestBackoffDuration(t *testing.T) {
	cases := []struct {
		n    int
		want string
	}{
		{0, "2s"},
		{1, "4s"},
		{2, "8s"},
		{3, "16s"},
		{4, "32s"},
		{5, "1m0s"},
		{6, "1m0s"},
		{10, "1m0s"},
		{-1, "2s"},
	}
	for _, c := range cases {
		got := BackoffDuration(c.n)
		if got.String() != c.want {
			t.Fatalf("BackoffDuration(%d)=%s want %s", c.n, got, c.want)
		}
	}
}
