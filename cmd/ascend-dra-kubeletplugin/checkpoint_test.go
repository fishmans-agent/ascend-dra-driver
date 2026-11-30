/*
 * Copyright The Kubernetes Authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	drapbv1 "k8s.io/kubelet/pkg/apis/dra/v1"
	cdiapi "tags.cncf.io/container-device-interface/pkg/cdi"
	cdispec "tags.cncf.io/container-device-interface/specs-go"

	checkpointapi "github.com/Project-HAMi/hami-dra-driver/internal/api/checkpoint"
)

// fixtureCheckpointState is the content of testdata/legacy-checkpoint.json,
// which was written by the kubelet checkpointmanager-based code.
func fixtureCheckpointState() *CheckpointState {
	return &CheckpointState{
		PreparedClaims: PreparedClaims{
			"claim-uid-1": PreparedDevices{
				{
					Device: drapbv1.Device{RequestNames: []string{"npu"}, PoolName: "node-a", DeviceName: "npu-0", CDIDeviceIDs: []string{"ascend.project-hami.io/npu=claim-uid-1-npu-0"}},
					ContainerEdits: &cdiapi.ContainerEdits{ContainerEdits: &cdispec.ContainerEdits{
						Env:         []string{"ASCEND_VISIBLE_DEVICES=0"},
						DeviceNodes: []*cdispec.DeviceNode{{Path: "/dev/davinci0"}},
					}},
				},
				{
					Device: drapbv1.Device{RequestNames: []string{"vnpu"}, PoolName: "node-a", DeviceName: "npu-1-vir02", CDIDeviceIDs: []string{"ascend.project-hami.io/npu=claim-uid-1-npu-1-vir02"}},
				},
			},
			"claim-uid-2": PreparedDevices{
				{Device: drapbv1.Device{PoolName: "node-a", DeviceName: "npu-2"}},
			},
		},
	}
}

func TestReadWriteCheckpointRoundtrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), DriverPluginCheckpointFile)
	decoder, encoder := checkpointSerializer()

	checkpoint, err := readCheckpoint(path, decoder)
	require.NoError(t, err)
	assert.Equal(t, new(checkpointapi.Checkpoint), checkpoint)
	assert.Equal(t, newCheckpointState(), checkpointStateFromAPI(checkpoint))

	want := fixtureCheckpointState()
	require.NoError(t, writeCheckpoint(path, encoder, checkpointStateToAPI(want)))
	checkpoint, err = readCheckpoint(path, decoder)
	require.NoError(t, err)
	assert.Equal(t, want, checkpointStateFromAPI(checkpoint))

	require.NoError(t, writeCheckpoint(path, encoder, checkpointStateToAPI(newCheckpointState())))
	checkpoint, err = readCheckpoint(path, decoder)
	require.NoError(t, err)
	assert.Equal(t, newCheckpointState(), checkpointStateFromAPI(checkpoint))
}

func TestReadCheckpointCorrupt(t *testing.T) {
	path := filepath.Join(t.TempDir(), DriverPluginCheckpointFile)
	require.NoError(t, os.WriteFile(path, []byte(`{"apiVersion":"checkpoint.internal.ascend.project-hami.io/v1","kind":"Checkpoint","preparedClaims":`), 0o600))
	decoder, _ := checkpointSerializer()
	_, err := readCheckpoint(path, decoder)
	assert.Error(t, err)
}

func TestMigrateLegacyCheckpoint(t *testing.T) {
	legacy, err := os.ReadFile("testdata/legacy-checkpoint.json")
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), DriverPluginCheckpointFile)
	require.NoError(t, os.WriteFile(path, legacy, 0o600))
	decoder, encoder := checkpointSerializer()

	require.NoError(t, migrateLegacyCheckpoint(path, encoder))
	migrated, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(migrated), `"apiVersion": "checkpoint.internal.ascend.project-hami.io/v1"`)
	assert.Contains(t, string(migrated), `"kind": "Checkpoint"`)
	assert.NotContains(t, string(migrated), `"checksum"`)
	checkpoint, err := readCheckpoint(path, decoder)
	require.NoError(t, err)
	assert.Equal(t, fixtureCheckpointState(), checkpointStateFromAPI(checkpoint))

	// Second run: the file is in the new format and is left untouched.
	require.NoError(t, migrateLegacyCheckpoint(path, encoder))
	again, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, migrated, again)
	checkpoint, err = readCheckpoint(path, decoder)
	require.NoError(t, err)
	assert.Equal(t, fixtureCheckpointState(), checkpointStateFromAPI(checkpoint))
}

func TestMigrateLegacyCheckpointBadChecksum(t *testing.T) {
	legacy, err := os.ReadFile("testdata/legacy-checkpoint.json")
	require.NoError(t, err)
	tampered := []byte(strings.Replace(string(legacy), `"device_name":"npu-2"`, `"device_name":"npu-3"`, 1))
	require.NotEqual(t, legacy, tampered)
	path := filepath.Join(t.TempDir(), DriverPluginCheckpointFile)
	require.NoError(t, os.WriteFile(path, tampered, 0o600))
	_, encoder := checkpointSerializer()

	assert.Error(t, migrateLegacyCheckpoint(path, encoder))
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, tampered, after, "a corrupt legacy checkpoint must not be overwritten")
}

func TestMigrateLegacyCheckpointMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), DriverPluginCheckpointFile)
	_, encoder := checkpointSerializer()
	require.NoError(t, migrateLegacyCheckpoint(path, encoder))
	_, err := os.Stat(path)
	assert.True(t, os.IsNotExist(err))
}
