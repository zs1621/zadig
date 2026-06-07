// gen-encrypted-key.go — generates a valid encryptedKey for the aslan
// cloud_service endpoint. The flow is:
//   1. Generate a random 16-byte AES key
//   2. Encrypt the AES key with the RSA public key (PKCS#1 v1.5)
//   3. base64-encode the ciphertext
//   4. URL-encode the result (the server does url.QueryUnescape first)
//
// Usage: go run gen-encrypted-key.go
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"net/url"
	"os"
)

// Public key extracted from the zadig-rsa-key secret in the zadig-oss namespace.
const rsaPublicKeyPEM = `-----BEGIN RSA PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA1u0StahzOSBLQN0xr2d3
N/nFong0tjP7SsMWp2vSOEGVV+ZWiujxZtS6KcAzxLd9doXqJqJIsPNRAtwA1NOx
+ENlVLm/p6rW18DrbXcZJglOFJ6aomOV61GI4OFUxOSqnWeUmkE1VetgBq7yeaAG
RPJzXVWy+8nQTgYi4zbgbno1kimgjEZ3zpWleWvfhYArerFX2SL7Q/DzkMl6vJSW
bW+04YJ+ikLZUyaS56m8dPkExhA1YEBpz3PwrTKucCgoBDqHx9XSJrU+39T4oiqa
jtaNis7lb0cPTiwGkPDeL1H2FZ47cND0hSRop8uQlJvK9BOTGZywKwStmE7ZOq71
wwIDAQAB
-----END RSA PUBLIC KEY-----`

func main() {
	// 1. Generate a random 16-byte AES key
	aesKey := make([]byte, 16)
	if _, err := rand.Read(aesKey); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// 2. Parse the RSA public key (PEM-encoded PKIX/SPKI format)
	block, _ := pem.Decode([]byte(rsaPublicKeyPEM))
	if block == nil {
		fmt.Fprintln(os.Stderr, "failed to parse PEM block")
		os.Exit(1)
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parse pub:", err)
		os.Exit(1)
	}
	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		fmt.Fprintln(os.Stderr, "not an RSA public key")
		os.Exit(1)
	}

	// 3. Encrypt the AES key with RSA-PKCS1v15 (default for Go's rsa.EncryptPKCS1v15)
	cipher, err := rsa.EncryptPKCS1v15(rand.Reader, rsaPub, aesKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "encrypt:", err)
		os.Exit(1)
	}

	// 4. base64-encode
	b64 := base64.StdEncoding.EncodeToString(cipher)

	// 5. URL-encode (server does url.QueryUnescape first; spaces become '+' after)
	encoded := url.QueryEscape(b64)

	fmt.Println(encoded)
}
