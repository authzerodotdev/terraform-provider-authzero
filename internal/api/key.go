package api

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"

	"github.com/go-jose/go-jose/v4"
)

const minRSABits = 2048

var ErrKey = errors.New("the private key must be a PEM file or a JWK with an EC P-256 or P-384, Ed25519 or RSA key of at least 2048 bits")

type Key struct {
	signer    crypto.Signer
	id        string
	algorithm jose.SignatureAlgorithm
}

func ParseKey(raw []byte) (Key, error) {
	if block, _ := pem.Decode(raw); block != nil {
		return parsePEM(block)
	}
	var k jose.JSONWebKey
	if err := json.Unmarshal(raw, &k); err != nil || !k.Valid() || k.IsPublic() {
		return Key{}, ErrKey
	}
	return newKey(k.Key, k.KeyID)
}

func parsePEM(block *pem.Block) (Key, error) {
	var parsed any
	var err error
	switch block.Type {
	case "PRIVATE KEY":
		parsed, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		parsed, err = x509.ParseECPrivateKey(block.Bytes)
	case "RSA PRIVATE KEY":
		parsed, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	default:
		return Key{}, ErrKey
	}
	if err != nil {
		return Key{}, ErrKey
	}
	return newKey(parsed, "")
}

func newKey(parsed any, id string) (Key, error) {
	switch k := parsed.(type) {
	case *ecdsa.PrivateKey:
		switch k.Curve {
		case elliptic.P256():
			return Key{k, id, jose.ES256}, nil
		case elliptic.P384():
			return Key{k, id, jose.ES384}, nil
		}
	case ed25519.PrivateKey:
		return Key{k, id, jose.EdDSA}, nil
	case *rsa.PrivateKey:
		if k.N.BitLen() >= minRSABits {
			return Key{k, id, jose.RS256}, nil
		}
	}
	return Key{}, ErrKey
}

func (k Key) sign(typ string, embed bool, claims any) (string, error) {
	opts := (&jose.SignerOptions{EmbedJWK: embed}).WithType(jose.ContentType(typ))
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: k.algorithm, Key: jose.JSONWebKey{Key: k.signer, KeyID: k.id}}, opts)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signed, err := s.Sign(payload)
	if err != nil {
		return "", err
	}
	return signed.CompactSerialize()
}
