/*
Copyright © 2026 Bartłomiej Święcki (byo)

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package dynamiclink

// Public-layer part of dynamic links (format, signature validation, forward
// progress) lives in github.com/cinode/go-core/public/blobtypes/dynamicpublic.
// This package only adds the private layer on top of it: encryption key
// derivation, link data encryption / decryption and its validation.

import (
	"crypto/ed25519"
	"fmt"
	"io"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/blobtypes/dynamicpublic"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/internal/utilities/cipherfactory"
	"github.com/cinode/go/pkg/internal/utilities/validatingreader"
)

// Private-layer errors
var (
	ErrInvalidDynamicLinkInternalReservedByte = fmt.Errorf(
		"%w: invalid value of the internal reserved byte",
		dynamicpublic.ErrInvalidDynamicData,
	)
	ErrInvalidDynamicLinkIVMismatch = fmt.Errorf(
		"%w: iv mismatch",
		dynamicpublic.ErrInvalidDynamicData,
	)
	ErrInvalidDynamicLinkKeyMismatch = fmt.Errorf(
		"%w: key mismatch",
		dynamicpublic.ErrInvalidDynamicData,
	)
	ErrInvalidDynamicLinkKeyValidationBlock = fmt.Errorf(
		"%w: invalid key validation block",
		dynamicpublic.ErrInvalidDynamicData,
	)
	ErrInvalidDynamicLinkKeyValidationBlockSignature = fmt.Errorf(
		"%w signature",
		ErrInvalidDynamicLinkKeyValidationBlock,
	)
)

const (
	reservedByteValue = dynamicpublic.ReservedByteValue

	signatureForEncryptionKeyGeneration = dynamicpublic.SignaturePrefixEncryptionKeyGeneration
)

func ivGeneratorPrefilled(name *blob.Name, contentVersion uint64) cipherfactory.IVGenerator {
	ivGenerator := cipherfactory.NewIVGenerator(blobtypes.Dynamic)

	storeDynamicSizeBuff(ivGenerator, name.Bytes())
	storeUint64(ivGenerator, contentVersion)

	return ivGenerator
}

func keyValidationSeed(name *blob.Name) []byte {
	return append(
		[]byte{signatureForEncryptionKeyGeneration},
		name.Bytes()...,
	)
}

func validateKeyInLinkData(d *dynamicpublic.PublicReader, key *common.BlobKey, r io.Reader) error {
	// At the beginning of the data there's the key validation block,
	// that block contains a proof that the encryption key was deterministically derived
	// from the blob name (thus preventing weak key attack)

	signature, err := readDynamicSizeBuff(r, "key validation block")
	if err != nil {
		return err
	}

	// Key validation block contains the signature of data seed
	if !ed25519.Verify(d.PublicKey(), keyValidationSeed(d.BlobName()), signature) {
		return ErrInvalidDynamicLinkKeyValidationBlockSignature
	}

	// That signature is fed into the key generator and builds the key
	keyGenerator := cipherfactory.NewKeyGenerator(blobtypes.Dynamic)
	_, _ = keyGenerator.Write(signature)
	generatedKey := keyGenerator.Generate()

	if !generatedKey.Equal(key) {
		return ErrInvalidDynamicLinkKeyMismatch
	}

	return nil
}

// ReadLinkData reads and verifies the public dataset of a dynamic link from given
// io.Reader and returns a reader of its decrypted and validated link data
func ReadLinkData(name *blob.Name, r io.Reader, key *common.BlobKey) (io.Reader, error) {
	pr, err := dynamicpublic.FromPublicData(name, r)
	if err != nil {
		return nil, err
	}

	return GetLinkDataReader(pr, key)
}

// GetLinkDataReader decrypts and validates link data of a verified public dataset
// with given encryption key
func GetLinkDataReader(d *dynamicpublic.PublicReader, key *common.BlobKey) (io.Reader, error) {
	iv := common.BlobIVFromBytes(d.IV())

	r, err := cipherfactory.StreamCipherReader(key, iv, d.GetEncryptedBlobDataReader())
	if err != nil {
		return nil, err
	}

	// While reading the data, it will be tee-ed to the hasher for IV calculation.
	ivHasher := ivGeneratorPrefilled(d.BlobName(), d.ContentVersion())
	r = io.TeeReader(r, ivHasher)

	// Check the reserved byte, must be 0 now
	b, err := readByte(r, "internal reserved byte")
	if err != nil {
		return nil, err
	}
	if b != reservedByteValue {
		return nil, ErrInvalidDynamicLinkInternalReservedByte
	}

	err = validateKeyInLinkData(d, key, r)
	if err != nil {
		return nil, err
	}

	return validatingreader.CheckOnEOF(
		r,
		func() error {
			if !iv.Equal(ivHasher.Generate()) {
				return ErrInvalidDynamicLinkIVMismatch
			}

			return nil
		},
	), nil
}
