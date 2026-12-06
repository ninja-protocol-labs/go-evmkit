package eip634

import (
	"strings"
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
	return key != "" && strings.Trim(key, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// IsServiceKey reports whether key has the service key form: reverse dot notation with at least one dot and no empty segment.
func IsServiceKey(key string) bool {
	return strings.Contains(key, ".") && !strings.Contains(key, "..") && !strings.HasPrefix(key, ".") && !strings.HasSuffix(key, ".")
}

// IsValidDisplay reports whether a display record may be shown for name: EIP-634 requires it to equal name under case folding.
func IsValidDisplay(name, display string) bool {
	return display != "" && strings.EqualFold(name, display)
}
