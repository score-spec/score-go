// Copyright 2024 Humanitec
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package loader

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/score-spec/score-go/types"
)

func TestNormalize(t *testing.T) {
	const text = "Hello World\n"
	textPath := filepath.Join(t.TempDir(), "test_file.txt")
	if err := os.WriteFile(textPath, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}

	var tests = []struct {
		Name         string
		Input        *types.Workload
		Output       *types.Workload
		Error        error
		ErrorContext string
	}{
		{
			Name: "Embeds source files",
			Input: &types.Workload{
				ApiVersion: "score.dev/v1b1",
				Metadata: types.WorkloadMetadata{
					"name": "hello-world",
				},
				Containers: types.WorkloadContainers{
					"hello": types.Container{
						Files: map[string]types.ContainerFile{
							"/etc/hello-world/config.yaml": {
								Source:   stringRef(textPath),
								Mode:     stringRef("666"),
								NoExpand: boolRef(true),
							},
							"/etc/hello-world/binary": {
								Source: stringRef("./test_binary_file"),
							},
						},
					},
				},
			},
			Output: &types.Workload{
				ApiVersion: "score.dev/v1b1",
				Metadata: types.WorkloadMetadata{
					"name": "hello-world",
				},
				Containers: types.WorkloadContainers{
					"hello": types.Container{
						Files: map[string]types.ContainerFile{
							"/etc/hello-world/config.yaml": {
								Mode:     stringRef("666"),
								Content:  stringRef(text),
								NoExpand: boolRef(true),
							},
							"/etc/hello-world/binary": {
								BinaryContent: stringRef("XVLOjEyq5FKgHDGMAYMdp+crq4I="),
							},
						},
					},
				},
			},
		},
		{
			Name: "Errors when the source file does not exist",
			Input: &types.Workload{
				ApiVersion: "score.dev/v1b1",
				Metadata: types.WorkloadMetadata{
					"name": "hello-world",
				},
				Containers: types.WorkloadContainers{
					"hello": types.Container{
						Files: map[string]types.ContainerFile{
							"/etc/hello-world/config.yaml": {
								Source:   stringRef("./not_existing.txt"),
								Mode:     stringRef("666"),
								NoExpand: boolRef(true),
							},
						},
					},
				},
			},
			Error:        os.ErrNotExist,
			ErrorContext: "embedding file './not_existing.txt' for container 'hello'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			var err = Normalize(tt.Input, "./fixtures")
			if tt.Error != nil {
				assert.ErrorIs(t, err, tt.Error)
				assert.ErrorContains(t, err, tt.ErrorContext)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.Output, tt.Input)
			}
		})
	}
}
