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

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"errors"
	"io"

	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/blobtypes/dynamicpublic"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/internal/utilities/cipherfactory"
	"github.com/cinode/go/pkg/utilities/golang"
)

var (
	ErrInvalidDynamicLinkAuthInfo = errors.New("invalid dynamic link auth info")
)

type Publisher struct {
	privKey ed25519.PrivateKey
	dynamicpublic.Public
}

func nonceFromRand(randSource io.Reader) (uint64, error) {
	var nonceBytes [8]byte
	_, err := io.ReadFull(randSource, nonceBytes[:])
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(nonceBytes[:]), nil
}

func Create(randSource io.Reader) (*Publisher, error) {
	_, privKey, err := ed25519.GenerateKey(randSource)
	if err != nil {
		return nil, err
	}

	nonce, err := nonceFromRand(randSource)
	if err != nil {
		return nil, err
	}

	return newPublisher(privKey, nonce), nil
}

func newPublisher(privKey ed25519.PrivateKey, nonce uint64) *Publisher {
	return &Publisher{
		privKey: privKey,
		// Can not fail - public key of a valid private key always has a valid size
		Public: golang.Must(dynamicpublic.NewPublic(privKey.Public().(ed25519.PublicKey), nonce)),
	}
}

func FromAuthInfo(authInfo *common.AuthInfo) (*Publisher, error) {
	authInfoBytes := authInfo.Bytes()
	if len(authInfoBytes) != 1+ed25519.SeedSize+8 || authInfoBytes[0] != 0 {
		return nil, ErrInvalidDynamicLinkAuthInfo
	}

	privKey := ed25519.NewKeyFromSeed(authInfoBytes[1 : 1+ed25519.SeedSize])
	nonce := binary.BigEndian.Uint64(authInfoBytes[1+ed25519.SeedSize:])

	return newPublisher(privKey, nonce), nil
}

func ReNonce(p *Publisher, randSource io.Reader) (*Publisher, error) {
	nonce, err := nonceFromRand(randSource)
	if err != nil {
		return nil, err
	}

	return newPublisher(p.privKey, nonce), nil
}

func (dl *Publisher) AuthInfo() *common.AuthInfo {
	var ret [1 + ed25519.SeedSize + 8]byte
	ret[0] = reservedByteValue
	copy(ret[1:], dl.privKey.Seed())
	binary.BigEndian.PutUint64(ret[1+ed25519.SeedSize:], dl.Nonce())
	return common.AuthInfoFromBytes(ret[:])
}

func (dl *Publisher) calculateEncryptionKey() (key *common.BlobKey, signature []byte) {
	signature = ed25519.Sign(dl.privKey, keyValidationSeed(dl.BlobName()))

	keyGenerator := cipherfactory.NewKeyGenerator(blobtypes.Dynamic)
	_, _ = keyGenerator.Write(signature)
	key = keyGenerator.Generate()

	// Key validation block - it is used to ensure the key was generated in a correct way
	return key, signature
}

func (dl *Publisher) EncryptionKey() *common.BlobKey {
	key, _ := dl.calculateEncryptionKey()
	return key
}

func (dl *Publisher) UpdateLinkData(r io.Reader, version uint64) (*dynamicpublic.PublicReader, *common.BlobKey, error) {
	encryptionKey, kvb := dl.calculateEncryptionKey()

	// key validation block precedes the link data
	unencryptedLinkBuff := bytes.NewBuffer(nil)
	storeByte(unencryptedLinkBuff, reservedByteValue)
	storeDynamicSizeBuff(unencryptedLinkBuff, kvb)

	_, err := io.Copy(unencryptedLinkBuff, r)
	if err != nil {
		return nil, nil, err
	}

	unencryptedLink := unencryptedLinkBuff.Bytes()

	ivGenerator := ivGeneratorPrefilled(dl.BlobName(), version)
	_, _ = ivGenerator.Write(unencryptedLink)
	iv := ivGenerator.Generate()

	// Can not fail - the key and the iv come from their generators
	encryptedLinkBuff := bytes.NewBuffer(nil)
	w := golang.Must(cipherfactory.StreamCipherWriter(encryptionKey, iv, encryptedLinkBuff))

	// Can not fail - writes to bytes.Buffer never fail
	_ = golang.Must(w.Write(unencryptedLink))

	// Signing (public layer format) is done by the core,
	// can not fail - sizes of the private key and the iv are always valid
	pr := golang.Must(dynamicpublic.NewSigned(dl.privKey, dl.Nonce(), version, iv.Bytes(), encryptedLinkBuff.Bytes()))

	return pr, encryptionKey, nil
}
