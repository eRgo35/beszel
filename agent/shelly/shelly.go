// Package shelly reads the current power draw from a Shelly Gen2+ plug
// (fork patch: power chart). Configure it with SHELLY_URL and, if the plug
// has a password, SHELLY_PASSWORD.
package shelly

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/henrygd/beszel/agent/utils"
)

const statusPath = "/rpc/Switch.GetStatus?id=0"

// Plug is a Shelly plug reachable over its local HTTP API.
type Plug struct {
	baseURL  string
	password string
	client   *http.Client
}

// FromEnv returns a Plug if SHELLY_URL is set, otherwise nil.
func FromEnv() *Plug {
	rawURL, _ := utils.GetEnv("SHELLY_URL")
	if rawURL == "" {
		return nil
	}
	password, _ := utils.GetEnv("SHELLY_PASSWORD")
	return New(rawURL, password)
}

// New returns a Plug for the given base URL (e.g. http://192.168.0.30).
func New(baseURL, password string) *Plug {
	return &Plug{
		baseURL:  strings.TrimRight(baseURL, "/"),
		password: password,
		client:   &http.Client{Timeout: 2 * time.Second},
	}
}

// Watts returns the plug's current power draw in watts.
func (p *Plug) Watts() (float64, error) {
	resp, err := p.get("")
	if err != nil {
		return 0, err
	}
	if resp.StatusCode == http.StatusUnauthorized && p.password != "" {
		challenge := resp.Header.Get("WWW-Authenticate")
		resp.Body.Close()
		auth, err := digestAuth(challenge, "GET", statusPath, p.password)
		if err != nil {
			return 0, err
		}
		if resp, err = p.get(auth); err != nil {
			return 0, err
		}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("shelly: HTTP %d", resp.StatusCode)
	}
	var status struct {
		APower *float64 `json:"apower"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return 0, err
	}
	if status.APower == nil {
		return 0, errors.New("shelly: no apower in response")
	}
	return *status.APower, nil
}

func (p *Plug) get(authorization string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, p.baseURL+statusPath, nil)
	if err != nil {
		return nil, err
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	return p.client.Do(req)
}

// digestAuth builds an RFC 7616 Authorization header for the Shelly challenge.
// Shelly Gen2+ uses user "admin", qop=auth and SHA-256.
func digestAuth(challenge, method, uri, password string) (string, error) {
	params, ok := strings.CutPrefix(challenge, "Digest ")
	if !ok {
		return "", errors.New("shelly: unsupported auth challenge")
	}
	fields := parseChallenge(params)
	realm, nonce := fields["realm"], fields["nonce"]
	if realm == "" || nonce == "" {
		return "", errors.New("shelly: incomplete auth challenge")
	}
	if alg := fields["algorithm"]; alg != "" && !strings.EqualFold(alg, "SHA-256") {
		return "", fmt.Errorf("shelly: unsupported digest algorithm %q", alg)
	}
	cnonceBytes := make([]byte, 8)
	if _, err := rand.Read(cnonceBytes); err != nil {
		return "", err
	}
	cnonce := hex.EncodeToString(cnonceBytes)
	const user, nc, qop = "admin", "00000001", "auth"
	ha1 := sha256Hex(user + ":" + realm + ":" + password)
	ha2 := sha256Hex(method + ":" + uri)
	response := sha256Hex(ha1 + ":" + nonce + ":" + nc + ":" + cnonce + ":" + qop + ":" + ha2)
	return fmt.Sprintf(`Digest username="%s", realm="%s", nonce="%s", uri="%s", algorithm=SHA-256, response="%s", qop=%s, nc=%s, cnonce="%s"`,
		user, realm, nonce, uri, response, qop, nc, cnonce), nil
}

// parseChallenge splits `key="value", key=value` pairs.
func parseChallenge(s string) map[string]string {
	fields := make(map[string]string)
	for part := range strings.SplitSeq(s, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		fields[strings.ToLower(key)] = strings.Trim(value, `"`)
	}
	return fields
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
