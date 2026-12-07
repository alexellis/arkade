// Copyright (c) arkade author(s) 2026. All rights reserved.
// Licensed under the MIT license. See LICENSE file in the project root for full license information.

package apps

import (
	"testing"
)

func TestMakeInstallCockroachdbTLSFlag(t *testing.T) {
	cmd := MakeInstallCockroachdb()

	flag := cmd.Flags().Lookup("tls")
	if flag == nil {
		t.Fatal("expected --tls flag to be registered")
	}

	if err := cmd.Flags().Set("tls", "true"); err != nil {
		t.Fatalf("failed to set --tls flag: %v", err)
	}

	got, err := cmd.Flags().GetBool("tls")
	if err != nil {
		t.Fatalf("failed to read --tls flag: %v", err)
	}
	if !got {
		t.Fatal("expected --tls flag to be true after setting it")
	}
}
