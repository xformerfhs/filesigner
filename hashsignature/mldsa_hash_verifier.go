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
// Author: Claude Opus 5.5
//
// Version: 1.0.0
//
// Change history:
//    2026-12-28: V1.0.0: Created.
//

package hashsignature

import (
	"crypto/mldsa"
	"fmt"
)

// ******** Private types ********

// mlDsaHashVerifier contains the objects necessary for signature verification with ML-DSA-65.
type mlDsaHashVerifier struct {
	publicKey *mldsa.PublicKey
}

// ******** Private constants ********

// mlDsaPublicKeyLength is the length of an ML-DSA-65 public key.
const mlDsaPublicKeyLength = mldsa.MLDSA65PublicKeySize

// ******** Private variables ********

// mlDsaOptions contains the ML-DSA options used for signing and verification.
// The context string binds the signatures to filesigner.
var mlDsaOptions = &mldsa.Options{Context: `filesigner`}

// ******** Type creation ********

// NewMlDsaHashVerifier creates a new mlDsaHashVerifier.
func NewMlDsaHashVerifier(publicKey []byte) (HashVerifier, error) {
	lenKey := len(publicKey)
	if lenKey != mlDsaPublicKeyLength {
		return nil, fmt.Errorf(`Bad ml-dsa public key length: %d`, lenKey)
	}

	pk, err := mldsa.NewPublicKey(mlDsaParameters(), publicKey)
	if err != nil {
		return nil, fmt.Errorf(`Invalid public key: %v`, err)
	}

	return &mlDsaHashVerifier{publicKey: pk}, nil
}

// ******** Public functions ********

// VerifyHash verifies the supplied hash with the supplied signature.
func (hv *mlDsaHashVerifier) VerifyHash(hashValue []byte, signature []byte) bool {
	return mldsa.Verify(hv.publicKey, hashValue, signature, mlDsaOptions) == nil
}

// ******** Private functions ********

// mlDsaParameters returns the ML-DSA parameter set used by filesigner.
// ML-DSA-65 is used, as it offers security category 3 with considerably smaller keys and signatures than ML-DSA-87.
func mlDsaParameters() mldsa.Parameters {
	return mldsa.MLDSA65()
}
