//
// SPDX-FileCopyrightText: Copyright 2024-2026 Frank Schwab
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
// Version: 2.0.0
//
// Change history:
//    2024-02-01: V1.0.0: Created.
//    2026-12-28: V2.0.0: Verify file signatures (format 1) and file hashes (format 2).
//

package filesignature

import (
	"bytes"
	"filesigner/base32encoding"
	"filesigner/filehasher"
	"filesigner/hashsignature"
	"filesigner/maphelper"
	"fmt"
	"path/filepath"
)

// ******** Private types ********

// entryCheckFunc checks if the decoded entry from the signatures file matches the hash value of the file.
type entryCheckFunc func(hashValue []byte, entryValue []byte) bool

// ******** Public functions ********

// VerifyFileSignatures verifies the hash values of files with the file signatures of a format 1 signatures file.
func VerifyFileSignatures(hashVerifier hashsignature.HashVerifier,
	fileSignatures map[string]string,
	fileHashList map[string]*filehasher.HashResult) ([]string, []error) {
	return verifyFileEntries(`Signature`, fileSignatures, fileHashList, hashVerifier.VerifyHash)
}

// VerifyFileHashes verifies the hash values of files with the file hashes of a format 2 signatures file.
// The file hashes themselves are protected by the data signature, which must have been verified before.
func VerifyFileHashes(fileHashes map[string]string,
	fileHashList map[string]*filehasher.HashResult) ([]string, []error) {
	return verifyFileEntries(`Hash`, fileHashes, fileHashList, bytes.Equal)
}

// ******** Private functions ********

// verifyFileEntries checks the hash values of all files in fileHashList against the entries from the signatures file.
func verifyFileEntries(entryName string,
	fileEntries map[string]string,
	fileHashList map[string]*filehasher.HashResult,
	check entryCheckFunc) ([]string, []error) {
	successCollection := make([]string, 0, len(fileHashList))
	errCollection := make([]error, 0, len(fileHashList))

	for _, filePath := range maphelper.SortedKeys(fileEntries) {
		normalizedFilePath := filepath.FromSlash(filePath)
		fileHashResult, haveHashForFilePath := fileHashList[normalizedFilePath]
		if !haveHashForFilePath {
			continue
		}

		entryValue, err := base32encoding.DecodeFromString(fileEntries[filePath])
		if err != nil {
			errCollection = append(errCollection, fmt.Errorf(`%s of file '%s' has invalid encoding: %w`, entryName, normalizedFilePath, err))
			continue
		}

		if check(fileHashResult.HashValue, entryValue) {
			successCollection = append(successCollection, normalizedFilePath)
		} else {
			errCollection = append(errCollection, fmt.Errorf(`File '%s' has been modified`, normalizedFilePath))
		}
	}

	return successCollection, errCollection
}
