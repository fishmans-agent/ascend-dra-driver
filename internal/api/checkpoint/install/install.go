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

// Package install registers the internal and versioned checkpoint types with a
// runtime.Scheme.
package install

import (
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"

	checkpointapi "github.com/Project-HAMi/hami-dra-driver/internal/api/checkpoint"
	v1 "github.com/Project-HAMi/hami-dra-driver/internal/api/checkpoint/v1"
)

func Install(scheme *runtime.Scheme) {
	utilruntime.Must(checkpointapi.AddToScheme(scheme))
	utilruntime.Must(v1.AddToScheme(scheme))
}

// NewScheme returns a scheme that decodes any supported checkpoint version.
func NewScheme() *runtime.Scheme {
	scheme := runtime.NewScheme()
	Install(scheme)
	return scheme
}
