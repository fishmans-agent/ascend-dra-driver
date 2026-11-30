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
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/apimachinery/pkg/runtime/serializer/json"
	"k8s.io/utils/ptr"

	checkpointapi "github.com/Project-HAMi/hami-dra-driver/internal/api/checkpoint"
	checkpointinstall "github.com/Project-HAMi/hami-dra-driver/internal/api/checkpoint/install"
	checkpointv1 "github.com/Project-HAMi/hami-dra-driver/internal/api/checkpoint/v1"
)

// checkpointSerializer returns a decoder that reads any supported checkpoint
// version into the internal type and an encoder that writes v1.
func checkpointSerializer() (runtime.Decoder, runtime.Encoder) {
	scheme := checkpointinstall.NewScheme()
	// Checkpoints are only read and written by the driver, so strict decoding
	// would catch little; performance is the better trade-off.
	serializerJSON := json.NewSerializerWithOptions(json.DefaultMetaFactory, scheme, scheme,
		json.SerializerOptions{Pretty: true, Strict: false})
	codecs := serializer.NewCodecFactory(scheme)
	return codecs.UniversalDecoder(checkpointapi.SchemeGroupVersion),
		codecs.EncoderForVersion(serializerJSON, checkpointv1.SchemeGroupVersion)
}

// readCheckpoint returns the Checkpoint at path. A missing file is an empty
// Checkpoint.
func readCheckpoint(path string, decoder runtime.Decoder) (*checkpointapi.Checkpoint, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	checkpoint := new(checkpointapi.Checkpoint)
	if data != nil {
		_, _, err = decoder.Decode(data, ptr.To(checkpointapi.SchemeGroupVersion.WithKind("Checkpoint")), checkpoint)
		if err != nil {
			return nil, fmt.Errorf("decode checkpoint %s: %w", path, err)
		}
	}
	return checkpoint, nil
}

// writeCheckpoint atomically replaces the file at path with checkpoint: it
// writes a temp file in the same directory, syncs it and renames it over path.
func writeCheckpoint(path string, encoder runtime.Encoder, checkpoint *checkpointapi.Checkpoint) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "tmp-checkpoint-*")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	defer func() {
		if err1 := tmp.Close(); err1 != nil && !errors.Is(err1, fs.ErrClosed) && err == nil {
			err = fmt.Errorf("close temp file: %w", err1)
		}
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if err := encoder.Encode(checkpoint, tmp); err != nil {
		return fmt.Errorf("encode to temp file %s: %w", tmp.Name(), err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("rename %s to %s: %w", tmp.Name(), path, err)
	}
	return nil
}

func (s *DeviceState) getCheckpoint() (*CheckpointState, error) {
	checkpoint, err := readCheckpoint(s.checkpointPath, s.checkpointDecoder)
	if err != nil {
		return nil, err
	}
	return checkpointStateFromAPI(checkpoint), nil
}

func (s *DeviceState) putCheckpoint(state *CheckpointState) error {
	return writeCheckpoint(s.checkpointPath, s.checkpointEncoder, checkpointStateToAPI(state))
}
