package main

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// The certificate fingerprint identifies a non-exportable key in the login
// keychain. Only the fingerprint is stored on disk, outside mise dot sync.
func identity() (string, error) {
	path := filepath.Join(home, ".local/state/local-apps/signing.sha1")
	data, err := os.ReadFile(path)
	if err == nil {
		key := strings.TrimSpace(string(data))
		if !regexp.MustCompile("^[A-F0-9]{40}$").MatchString(key) {
			return "", fmt.Errorf("invalid fingerprint in %s", path)
		}
		return key, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "app-identity-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	key, err := createIdentity(tmp)
	if err != nil {
		return "", err
	}
	return key, replace(path, []byte(key+"\n"), nil)
}

func createIdentity(tmp string) (string, error) {
	conf := filepath.Join(tmp, "openssl.cnf")
	cert := filepath.Join(tmp, "cert.pem")
	private := filepath.Join(tmp, "key.pem")
	p12 := filepath.Join(tmp, "id.p12")
	if err := os.WriteFile(conf, []byte(certConfig), 0600); err != nil {
		return "", err
	}
	if err := run("/usr/bin/openssl", "req", "-new", "-x509", "-config", conf, "-newkey", "rsa:3072", "-nodes", "-sha256", "-days", "3650", "-keyout", private, "-out", cert); err != nil {
		return "", err
	}
	data, err := os.ReadFile(cert)
	if err != nil {
		return "", err
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return "", fmt.Errorf("invalid generated certificate")
	}
	pass := rand.Text()
	cmd := exec.Command("/usr/bin/openssl", "pkcs12", "-export", "-inkey", private, "-in", cert, "-name", "Local App Signing", "-out", p12, "-passout", "stdin")
	cmd.Stdin = strings.NewReader(pass + "\n")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}
	chain := filepath.Join(home, "Library/Keychains/login.keychain-db")
	if err := run("/usr/bin/security", "import", p12, "-k", chain, "-x", "-P", pass, "-T", "/usr/bin/codesign"); err != nil {
		return "", err
	}
	// codesign uses SHA-1 to select a certificate. Release archives use SHA-256.
	return fmt.Sprintf("%X", sha1.Sum(block.Bytes)), nil
}

const certConfig = `[req]
prompt=no
distinguished_name=dn
x509_extensions=sign
[dn]
CN=Local App Signing
[sign]
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature
extendedKeyUsage=critical,codeSigning
subjectKeyIdentifier=hash
`
