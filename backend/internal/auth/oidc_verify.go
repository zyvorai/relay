// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

func verifyRS256(key *rsa.PublicKey, signed, sig string) error {
	sigBytes, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(signed))
	if err = rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sigBytes); err != nil {
		return errors.New("invalid signature")
	}
	return nil
}
