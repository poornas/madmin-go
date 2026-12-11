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
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
)

// clusterTierAPI is the API path for cluster tier admin APIs. There is at most
// one cluster tier, so unlike tierAPI it takes no name.
const clusterTierAPI = "cluster-tier"

// AddClusterTier configures the tier this deployment drains to as it fills up.
// cfg must describe a MinIO remote; build it with NewClusterTier.
func (adm *AdminClient) AddClusterTier(ctx context.Context, cfg *TierConfig) error {
	if cfg == nil || cfg.Type != MinIO || cfg.MinIO == nil {
		return ErrClusterTierNotMinIO
	}
	cfg.Cluster = true
	cfg.Name = ClusterTierName

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	encData, err := EncryptData(adm.getSecretKey(), data)
	if err != nil {
		return err
	}

	reqData := requestData{
		relPath: path.Join(adminAPIPrefix, clusterTierAPI),
		content: encData,
	}

	resp, err := adm.executeMethod(ctx, http.MethodPut, reqData)
	defer closeResponse(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusNoContent {
		return httpRespToErrorResponse(resp)
	}
	return nil
}

// ClusterTierInfo returns the configured cluster tier, with its credentials
// redacted.
func (adm *AdminClient) ClusterTierInfo(ctx context.Context) (*TierConfig, error) {
	reqData := requestData{
		relPath: path.Join(adminAPIPrefix, clusterTierAPI),
	}

	resp, err := adm.executeMethod(ctx, http.MethodGet, reqData)
	defer closeResponse(resp)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, httpRespToErrorResponse(resp)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var cfg TierConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// EditClusterTier updates the credentials of the configured cluster tier.
func (adm *AdminClient) EditClusterTier(ctx context.Context, creds TierCreds) error {
	data, err := json.Marshal(creds)
	if err != nil {
		return err
	}

	encData, err := EncryptData(adm.getSecretKey(), data)
	if err != nil {
		return err
	}

	reqData := requestData{
		relPath: path.Join(adminAPIPrefix, clusterTierAPI),
		content: encData,
	}

	resp, err := adm.executeMethod(ctx, http.MethodPost, reqData)
	defer closeResponse(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusNoContent {
		return httpRespToErrorResponse(resp)
	}
	return nil
}

// RemoveClusterTier removes the configured cluster tier. The remote is not
// required to be reachable or empty when opts.Force is set.
func (adm *AdminClient) RemoveClusterTier(ctx context.Context, opts RemoveTierOpts) error {
	queryVals := url.Values{}
	queryVals.Set("force", strconv.FormatBool(opts.Force))

	reqData := requestData{
		relPath:     path.Join(adminAPIPrefix, clusterTierAPI),
		queryValues: queryVals,
	}

	resp, err := adm.executeMethod(ctx, http.MethodDelete, reqData)
	defer closeResponse(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusNoContent {
		return httpRespToErrorResponse(resp)
	}
	return nil
}
