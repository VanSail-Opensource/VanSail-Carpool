package xnode

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/ids"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/secret"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func NewCredentials() (Credentials, error) {
	uuid, err := ids.New()
	if err != nil {
		return Credentials{}, err
	}
	password, err := ids.Token(32)
	if err != nil {
		return Credentials{}, err
	}
	classic, err := ids.Token(32)
	if err != nil {
		return Credentials{}, err
	}
	one, two := make([]byte, 16), make([]byte, 32)
	if _, err = rand.Read(one); err != nil {
		return Credentials{}, err
	}
	if _, err = rand.Read(two); err != nil {
		return Credentials{}, err
	}
	return Credentials{UUID: uuid, Trojan: password, Shadowsocks: classic, SS2022_128: base64.StdEncoding.EncodeToString(one), SS2022_256: base64.StdEncoding.EncodeToString(two), Inbound: map[string]json.RawMessage{}}, nil
}
func identityScope(identity Identity) string {
	if identity.UserID != "" {
		return "user." + identity.UserID
	}
	return "service." + identity.ServiceName
}
func loadCredentials(vault *secret.Vault, identity Identity) (Credentials, error) {
	raw, err := vault.Decrypt("xnode.identity."+identityScope(identity), identity.CredentialsCipher)
	if err != nil {
		return Credentials{}, err
	}
	var credentials Credentials
	err = wire.Decode([]byte(raw), &credentials)
	return credentials, err
}
func sealCredentials(vault *secret.Vault, identity Identity, credentials Credentials) (string, error) {
	raw, err := json.Marshal(credentials)
	if err != nil {
		return "", err
	}
	return vault.Encrypt("xnode.identity."+identityScope(identity), string(raw))
}

func inboundCredential(inbound map[string]any, credentials Credentials) (json.RawMessage, error) {
	tag, _ := inbound["tag"].(string)
	if value := credentials.Inbound[tag]; len(value) > 0 {
		if _, exists := inbound["reverseTag"]; !exists {
			return value, nil
		}
	}
	account, err := inboundAccount(inbound, credentials)
	if err != nil {
		return nil, err
	}
	return json.Marshal(account)
}

// inboundAccount returns an independent object for client-side overrides.
func inboundAccount(inbound map[string]any, credentials Credentials) (map[string]any, error) {
	tag, _ := inbound["tag"].(string)
	if value := credentials.Inbound[tag]; len(value) > 0 {
		var account map[string]any
		if json.Unmarshal(value, &account) != nil || account == nil {
			return nil, ErrInvalid
		}
		return account, applyReverseTag(inbound, account)
	}
	settings, _ := inbound["settings"].(map[string]any)
	protocol, _ := inbound["protocol"].(string)
	account := map[string]any{}
	switch protocol {
	case "vless", "vmess":
		account["id"] = credentials.UUID
		stream, _ := inbound["streamSettings"].(map[string]any)
		if protocol == "vless" {
			flow, explicit := settings["flow"]
			if flow == "xtls-rprx-vision" || !explicit && (stream["network"] == "tcp" || stream["network"] == "raw") && (stream["security"] == "tls" || stream["security"] == "reality") {
				account["flow"] = "xtls-rprx-vision"
			}
		}
	case "trojan":
		account["password"] = credentials.Trojan
	case "hysteria":
		account["auth"] = credentials.UUID
	case "shadowsocks":
		method, _ := settings["method"].(string)
		switch method {
		case "chacha20-ietf-poly1305":
			account["method"], account["password"] = method, credentials.Shadowsocks
		case "2022-blake3-aes-128-gcm":
			account["password"] = credentials.SS2022_128
		case "2022-blake3-aes-256-gcm":
			account["password"] = credentials.SS2022_256
		default:
			return nil, ErrInvalid
		}
	case "socks", "http", "mixed":
		account["pass"] = credentials.Trojan
	default:
		return nil, ErrInvalid
	}
	return account, applyReverseTag(inbound, account)
}

// applyReverseTag authorizes a VLESS reverse portal bridge account. The tag is
// administrator-authored on the inbound and is consumed as the runtime outbound
// handler name the bridge registers. A reverseTagPrefix derives a distinct tag
// from the bridge UUID so one portal can carry per-member dedicated egress
// tunnels without sharing an identity.
func applyReverseTag(inbound map[string]any, account map[string]any) error {
	raw, exists := inbound["reverseTag"]
	if exists {
		tag, ok := raw.(string)
		if !ok || !wire.ValidName(tag) || inbound["protocol"] != "vless" {
			return ErrInvalid
		}
		account["reverse"] = map[string]any{"tag": tag}
		return nil
	}
	raw, exists = inbound["reverseTagPrefix"]
	if !exists {
		return nil
	}
	prefix, ok := raw.(string)
	if !ok || !wire.ValidName(prefix) || len(prefix) > 48 || inbound["protocol"] != "vless" {
		return ErrInvalid
	}
	uuid, _ := account["id"].(string)
	hex := strings.ReplaceAll(strings.ToLower(uuid), "-", "")
	if len(hex) != 32 || strings.Trim(hex, "0123456789abcdef") != "" {
		return ErrInvalid
	}
	tag := prefix + hex
	if !wire.ValidName(tag) {
		return ErrInvalid
	}
	account["reverse"] = map[string]any{"tag": tag}
	return nil
}
