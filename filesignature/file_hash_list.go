//
// SPDX-FileCopyrightText: Copyright 2026 Frank Schwab
//
// SPDX-License-Identifier: Apache-2.0
//
// SPDX-FileType: SOURCE
//
// Licensed under the Apache License, Version 2.0 (the "License");
// You may not use this file except in compliance with the License.
//
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// Author: Frank Schwab
//
// Version: 1.0.0
//
// Change history:
//    2026-12-28: V1.0.0: Created. Replaces the signing of individual files.
//

package filesignature

import (
	"filesigner/base32encoding"
	"filesigner/filehasher"
	"filesigner/maphelper"
	"path/filepath"
)

// ******** Public functions ********

// EncodeFileHashes converts the hash values of files into the file hash list of the signatures file.
// It returns the map from slash-separated file path to encoded hash value and the sorted list of file paths.
func EncodeFileHashes(hashResultList map[string]*filehasher.HashResult) (map[string]string, []string) {
	filePathList := maphelper.SortedKeys(hashResultList)

	fileHashes := make(map[string]string, len(filePathList))
	for _, filePath := range filePathList {
		fileHashes[filepath.ToSlash(filePath)] = base32encoding.EncodeToString(hashResultList[filePath].HashValue)
	}

	return fileHashes, filePathList
}
