//
// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <http://www.gnu.org/licenses/>.
//

package madmin

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestNewClusterTier(t *testing.T) {
	cfg, err := NewClusterTier("https://warm.example.net", "access", "secret", "bucket", MinIOPrefix("cold/"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Name != ClusterTierName {
		t.Fatalf("name = %q, want %q", cfg.Name, ClusterTierName)
	}
	if !cfg.Cluster {
		t.Fatal("Cluster not set")
	}
	if cfg.Type != MinIO || cfg.MinIO == nil {
		t.Fatalf("type = %s, want minio", cfg.Type)
	}
	if cfg.Prefix() != "cold/" {
		t.Fatalf("prefix = %q, want %q", cfg.Prefix(), "cold/")
	}
}

// Clone redacts credentials but must not drop what marks the tier a cluster
// tier; the console and mc tell the two apart by that field alone.
func TestClusterTierCloneKeepsClusterFlag(t *testing.T) {
	cfg, err := NewClusterTier("https://warm.example.net", "access", "secret", "bucket")
	if err != nil {
		t.Fatal(err)
	}
	clone := cfg.Clone()
	if !clone.Cluster {
		t.Fatal("Clone dropped Cluster")
	}
	if clone.MinIO.SecretKey != "REDACTED" {
		t.Fatalf("secret key = %q, want REDACTED", clone.MinIO.SecretKey)
	}
}

func TestUnmarshalClusterTierRejectsNonMinIO(t *testing.T) {
	cfg, err := NewTierS3("S3TIER", "access", "secret", "bucket")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Cluster = true
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	var got TierConfig
	if err := json.Unmarshal(b, &got); !errors.Is(err, ErrClusterTierNotMinIO) {
		t.Fatalf("err = %v, want ErrClusterTierNotMinIO", err)
	}
}

func TestClusterTierRoundTripsThroughJSON(t *testing.T) {
	cfg, err := NewClusterTier("https://warm.example.net", "access", "secret", "bucket")
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	var got TierConfig
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Equal(*cfg) {
		t.Fatalf("round trip changed the config: %+v", got)
	}
}

// The cluster tier's name is the server's, so a caller that marks a config as
// one sends no name and must not be rejected for it.
func TestUnmarshalClusterTierNamesItself(t *testing.T) {
	body := `{"Version":"v1","Type":"minio","Cluster":true,` +
		`"MinIO":{"Endpoint":"https://warm.example.net","AccessKey":"access",` +
		`"SecretKey":"secret","Bucket":"bucket"}}`

	var got TierConfig
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != ClusterTierName {
		t.Fatalf("name = %q, want %q", got.Name, ClusterTierName)
	}
}

// An ordinary tier still needs one.
func TestUnmarshalOrdinaryTierStillNeedsAName(t *testing.T) {
	body := `{"Version":"v1","Type":"minio",` +
		`"MinIO":{"Endpoint":"https://warm.example.net","AccessKey":"access",` +
		`"SecretKey":"secret","Bucket":"bucket"}}`

	var got TierConfig
	if err := json.Unmarshal([]byte(body), &got); !errors.Is(err, ErrTierNameEmpty) {
		t.Fatalf("err = %v, want ErrTierNameEmpty", err)
	}
}
