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
)

// ******** Private types ********

// mlDsaHashSigner contains the objects necessary for signing a hash with ML-DSA-65.
type mlDsaHashSigner struct {
	privateKey *mldsa.PrivateKey
	isValid    bool
}

// ******** Type creation ********

// NewMlDsaHashSigner creates a new mlDsaHashSigner.
func NewMlDsaHashSigner() (HashSigner, error) {
	var err error

	result := &mlDsaHashSigner{
		isValid: true,
	}

	result.privateKey, err = mldsa.GenerateKey(mlDsaParameters())
	if err != nil {
		return nil, err
	}

	return result, nil
}

// ******** Public functions ********

// PublicKey returns a copy of the public key.
func (hs *mlDsaHashSigner) PublicKey() ([]byte, error) {
	err := hs.checkValidity()
	if err != nil {
		return nil, err
	}

	// Bytes returns a new slice, so this already is a copy.
	return hs.privateKey.PublicKey().Bytes(), nil
}

// SignHash signs the supplied hash value.
func (hs *mlDsaHashSigner) SignHash(hashValue []byte) ([]byte, error) {
	err := hs.checkValidity()
	if err != nil {
		return nil, err
	}

	// ML-DSA hashes the message itself with SHAKE256, so the hash value can be signed directly.
	// The io.Reader argument is ignored by ML-DSA. The signature is hedged, i.e. randomized.
	return hs.privateKey.Sign(nil, hashValue, mlDsaOptions)
}

// Destroy removes the private key, so the signer is no longer usable.
func (hs *mlDsaHashSigner) Destroy() {
	if hs.isValid {
		// The mldsa package does not offer a way to overwrite the private key.
		// So the reference is dropped and the key is left to the garbage collector.
		hs.privateKey = nil
		hs.isValid = false
	}
}

// ******** Private functions ********

// checkValidity checks if this mlDsaHashSigner is usable.
func (hs *mlDsaHashSigner) checkValidity() error {
	if hs.isValid {
		return nil
	}

	return IsDestroyedErr
}
