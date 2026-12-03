package apm

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	SignatureSchemaVersion = 1
	maxIndexSize           = 16 << 20 // 16 MiB
	maxSigSize             = 64 << 10 // 64 KiB
	maxKeySize             = 64 << 10 // 64 KiB
)

type KeyFile struct {
	SchemaVersion int    `json:"schema_version"`
	Algorithm     string `json:"algorithm"`
	KeyID         string `json:"key_id"`
	PublicKey     string `json:"public_key"`
	PrivateKey    string `json:"private_key,omitempty"`
}

type SignatureFile struct {
	SchemaVersion int    `json:"schema_version"`
	Algorithm     string `json:"algorithm"`
	KeyID         string `json:"key_id"`
	Signature     string `json:"signature"`
	SignedAt      string `json:"signed_at"`
}

func computeKeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

// GenerateKeyPair creates an Ed25519 signing key pair.
// The private key is written with 0600 permissions; existing files are never overwritten.
func GenerateKeyPair(privPath, pubPath string) (KeyFile, error) {
	for _, p := range []string{privPath, pubPath} {
		if _, err := os.Lstat(p); err == nil {
			return KeyFile{}, fmt.Errorf("key file already exists; refusing to overwrite: %s", p)
		} else if !os.IsNotExist(err) {
			return KeyFile{}, err
		}
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return KeyFile{}, fmt.Errorf("generate ed25519 key: %w", err)
	}
	keyID := computeKeyID(pub)
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	privB64 := base64.StdEncoding.EncodeToString(priv)

	privDoc := KeyFile{
		SchemaVersion: SignatureSchemaVersion,
		Algorithm:     "ed25519",
		KeyID:         keyID,
		PublicKey:     pubB64,
		PrivateKey:    privB64,
	}
	pubDoc := KeyFile{
		SchemaVersion: SignatureSchemaVersion,
		Algorithm:     "ed25519",
		KeyID:         keyID,
		PublicKey:     pubB64,
	}

	privBytes, err := json.MarshalIndent(privDoc, "", "  ")
	if err != nil {
		return KeyFile{}, err
	}
	pubBytes, err := json.MarshalIndent(pubDoc, "", "  ")
	if err != nil {
		return KeyFile{}, err
	}

	if err := atomicWriteFile(privPath, append(privBytes, '\n'), 0600); err != nil {
		return KeyFile{}, err
	}
	if err := atomicWriteFile(pubPath, append(pubBytes, '\n'), 0644); err != nil {
		_ = os.Remove(privPath)
		return KeyFile{}, err
	}
	return pubDoc, nil
}

func readBoundedFile(path string, maxBytes int64) ([]byte, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("expected regular file: %s", path)
	}
	if st.Size() > maxBytes {
		return nil, fmt.Errorf("file %s exceeds maximum allowed size (%d bytes)", path, maxBytes)
	}
	return os.ReadFile(path)
}

func parsePublicKey(pubBytes []byte) (KeyFile, ed25519.PublicKey, error) {
	var kf KeyFile
	if err := json.Unmarshal(pubBytes, &kf); err != nil {
		return KeyFile{}, nil, fmt.Errorf("parse public key: %w", err)
	}
	if kf.SchemaVersion != SignatureSchemaVersion || kf.Algorithm != "ed25519" {
		return KeyFile{}, nil, fmt.Errorf("unsupported public key format or algorithm %q", kf.Algorithm)
	}
	raw, err := base64.StdEncoding.DecodeString(kf.PublicKey)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return KeyFile{}, nil, fmt.Errorf("invalid ed25519 public key")
	}
	pub := ed25519.PublicKey(raw)
	if kf.KeyID != computeKeyID(pub) {
		return KeyFile{}, nil, fmt.Errorf("public key ID mismatch")
	}
	return kf, pub, nil
}

// SignFile signs the exact bytes of targetPath using privKeyPath and writes sigPath.
func SignFile(targetPath, privKeyPath, sigPath string) error {
	privBytes, err := readBoundedFile(privKeyPath, maxKeySize)
	if err != nil {
		return fmt.Errorf("read private key: %w", err)
	}
	var kf KeyFile
	if err := json.Unmarshal(privBytes, &kf); err != nil {
		return fmt.Errorf("parse private key: %w", err)
	}
	if kf.SchemaVersion != SignatureSchemaVersion || kf.Algorithm != "ed25519" {
		return fmt.Errorf("unsupported private key format")
	}
	rawPriv, err := base64.StdEncoding.DecodeString(kf.PrivateKey)
	if err != nil || len(rawPriv) != ed25519.PrivateKeySize {
		return fmt.Errorf("invalid ed25519 private key")
	}
	priv := ed25519.PrivateKey(rawPriv)
	pub := priv.Public().(ed25519.PublicKey)
	keyID := computeKeyID(pub)
	if kf.KeyID != "" && kf.KeyID != keyID {
		return fmt.Errorf("private key ID mismatch")
	}

	data, err := readBoundedFile(targetPath, maxIndexSize)
	if err != nil {
		return fmt.Errorf("read target file: %w", err)
	}

	sig := ed25519.Sign(priv, data)
	sf := SignatureFile{
		SchemaVersion: SignatureSchemaVersion,
		Algorithm:     "ed25519",
		KeyID:         keyID,
		Signature:     base64.StdEncoding.EncodeToString(sig),
		SignedAt:      time.Now().UTC().Format(time.RFC3339),
	}
	out, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(sigPath, append(out, '\n'), 0644)
}

// VerifyBytesSignature verifies sigBytes over exact data bytes against pubBytes.
func VerifyBytesSignature(data, sigBytes, pubBytes []byte) error {
	if int64(len(data)) > maxIndexSize {
		return fmt.Errorf("signed payload exceeds size limit")
	}
	kf, pub, err := parsePublicKey(pubBytes)
	if err != nil {
		return err
	}
	var sf SignatureFile
	if err := json.Unmarshal(sigBytes, &sf); err != nil {
		return fmt.Errorf("parse signature: %w", err)
	}
	if sf.SchemaVersion != SignatureSchemaVersion || sf.Algorithm != "ed25519" {
		return fmt.Errorf("unsupported signature format or algorithm %q", sf.Algorithm)
	}
	if sf.KeyID != kf.KeyID {
		return fmt.Errorf("untrusted signing key %q (expected %q)", sf.KeyID, kf.KeyID)
	}
	rawSig, err := base64.StdEncoding.DecodeString(sf.Signature)
	if err != nil || len(rawSig) != ed25519.SignatureSize {
		return fmt.Errorf("invalid ed25519 signature encoding")
	}
	if !ed25519.Verify(pub, data, rawSig) {
		return fmt.Errorf("ed25519 signature verification failed")
	}
	return nil
}

// VerifyFileSignature verifies sigPath over targetPath using pubKeyPath.
func VerifyFileSignature(targetPath, sigPath, pubKeyPath string) error {
	data, err := readBoundedFile(targetPath, maxIndexSize)
	if err != nil {
		return fmt.Errorf("read signed file: %w", err)
	}
	sigBytes, err := readBoundedFile(sigPath, maxSigSize)
	if err != nil {
		return fmt.Errorf("read signature file: %w", err)
	}
	pubBytes, err := readBoundedFile(pubKeyPath, maxKeySize)
	if err != nil {
		return fmt.Errorf("read public key: %w", err)
	}
	return VerifyBytesSignature(data, sigBytes, pubBytes)
}
