package eip634

import (
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
)

// Global keys defined by EIP-634.
const (
	KeyAvatar      = "avatar"
	KeyDescription = "description"
	KeyDisplay     = "display"
	KeyEmail       = "email"
	KeyKeywords    = "keywords"
	KeyMail        = "mail"
	KeyNotice      = "notice"
	KeyLocation    = "location"
	KeyPhone       = "phone"
	KeyURL         = "url"
)

// Service keys EIP-634 recommends.
const (
	KeyGitHub   = "com.github"
	KeyPeepeth  = "com.peepeth"
	KeyLinkedIn = "com.linkedin"
	KeyTwitter  = "com.twitter"
	KeyKeybase  = "io.keybase"
	KeyTelegram = "org.telegram"
)

// Legacy keys from earlier drafts, worth querying as a fallback for the service key they were renamed to.
const (
	LegacyKeyGitHub  = "vnd.github"
	LegacyKeyPeepeth = "vnd.peepeth"
	LegacyKeyTwitter = "vnd.twitter"
)

// IsGlobalKey reports whether key has the global key form: non-empty and only lower-case letters, digits and '-'.
func IsGlobalKey(key string) bool {
	if key == "" {
		return false
	}
	for i := range len(key) {
		if c := key[i]; !ops.IsLower(c) && !ops.IsDigit(c) && c != '-' {
			return false
		}
	}
	return true
}

// IsServiceKey reports whether key has the service key form: reverse dot notation with at least one dot and no empty segment.
func IsServiceKey(key string) bool {
	if key == "" || key[0] == '.' || key[len(key)-1] == '.' {
		return false
	}
	dot := false
	for i := 1; i < len(key); i++ {
		if key[i] != '.' {
			continue
		}
		if key[i-1] == '.' {
			return false
		}
		dot = true
	}
	return dot
}

// IsValidDisplay reports whether a display record may be shown for name: EIP-634 requires it to equal name under case folding.
func IsValidDisplay(name, display string) bool {
	return display != "" && strings.EqualFold(name, display)
}
