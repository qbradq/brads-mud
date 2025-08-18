package server

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// responseCache is the cache of responses.
var responseCache = map[string]cacheItem{}

// cacheItem represents one item in the cache.
type cacheItem struct {
	Data    string
	Expires time.Time
}

// Returns a possibly cached HTTP response.
func cachedGet(uri string) (string, error) {
	r, ok := responseCache[uri]
	if ok && r.Expires.After(time.Now()) {
		return r.Data, nil
	}
	resp, err := http.Get(uri)
	if err != nil {
		server.Logger.Error(err)
		return "", err
	}
	d, err := io.ReadAll(resp.Body)
	if err != nil {
		server.Logger.Error(err)
		return "", err
	}
	if resp.StatusCode != 200 {
		server.Logger.Error(err)
		return "", err
	}
	r.Data = string(d)
	ccs := resp.Header.Get("Cache-Control")
	ccsParts := strings.Split(ccs, ",")
	var maxAgeN int64
	for _, cc := range ccsParts {
		cc = strings.TrimSpace(cc)
		cc = strings.ToLower(cc)
		if !strings.HasPrefix(cc, "max-age=") {
			continue
		}
		v, err := strconv.ParseInt(cc[8:], 10, 32)
		if err == nil {
			maxAgeN = v
		}

	}
	r.Expires = time.Now().Add(time.Second * time.Duration(maxAgeN))
	responseCache[uri] = r
	return r.Data, nil
}

// cachedGetGoogleDiscoveryDocument returns the Google discovery document.
func cachedGetGoogleDiscoveryDocument() (map[string]any, error) {
	ret := map[string]any{}
	d, err := cachedGet(os.Getenv("GOOGLE_OID_DISCOVERY"))
	if err != nil {
		server.Logger.Error(err)
		return nil, err
	}
	if err := json.Unmarshal([]byte(d), &ret); err != nil {
		server.Logger.Error(err)
		return nil, err
	}
	return ret, nil
}

// cachedGetGoogleOIDKeysDocument returns the Google OpenID keys document.
func cachedGetGoogleOIDKeysDocument() ([]map[string]any, error) {
	tmp := struct {
		Keys []map[string]any `json:"keys"`
	}{
		Keys: []map[string]any{},
	}
	dd, err := cachedGetGoogleDiscoveryDocument()
	if err != nil {
		server.Logger.Error(err)
		return nil, err
	}
	jwksURI := dd["jwks_uri"]
	d, err := cachedGet(jwksURI.(string))
	if err != nil {
		server.Logger.Error(err)
		return nil, err
	}
	if err := json.Unmarshal([]byte(d), &tmp); err != nil {
		server.Logger.Error(err)
		return nil, err
	}
	return tmp.Keys, nil
}

// cachedGetGoogleOIDKey returns the public key associated with the given kid.
func cachedGetGoogleOIDKey(kid string) (*rsa.PublicKey, error) {
	keys, err := cachedGetGoogleOIDKeysDocument()
	if err != nil {
		server.Logger.Error(err)
		return nil, err
	}
	for _, key := range keys {
		if strings.ToLower(key["alg"].(string)) != "rs256" {
			continue
		}
		if kid == key["kid"] {
			nd, err := base64.RawURLEncoding.DecodeString(key["n"].(string))
			if err != nil {
				server.Logger.Error(err)
				return nil, err
			}
			ed, err := base64.RawURLEncoding.DecodeString(key["e"].(string))
			if err != nil {
				server.Logger.Error(err)
				return nil, err
			}
			n := big.NewInt(0).SetBytes(nd)
			eBuf := make([]byte, 8)
			copy(eBuf[8-len(ed):], ed)
			e := int(binary.BigEndian.Uint64(eBuf))
			return &rsa.PublicKey{
				N: n,
				E: e,
			}, nil
		}
	}
	err = errors.New("key not found")
	server.Logger.Error(err)
	return nil, err
}
