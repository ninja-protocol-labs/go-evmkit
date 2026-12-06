package eip634

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeyConstants(t *testing.T) {
	for _, key := range []string{KeyAvatar, KeyDescription, KeyDisplay, KeyEmail, KeyKeywords, KeyMail, KeyNotice, KeyLocation, KeyPhone, KeyURL} {
		require.True(t, IsGlobalKey(key), key)
		require.False(t, IsServiceKey(key), key)
	}
	for _, key := range []string{KeyGitHub, KeyPeepeth, KeyLinkedIn, KeyTwitter, KeyKeybase, KeyTelegram, LegacyKeyGitHub, LegacyKeyPeepeth, LegacyKeyTwitter} {
		require.True(t, IsServiceKey(key), key)
		require.False(t, IsGlobalKey(key), key)
	}
	require.Equal(t, []string{"avatar", "description", "display", "email", "keywords", "mail", "notice", "location", "phone", "url"}, []string{KeyAvatar, KeyDescription, KeyDisplay, KeyEmail, KeyKeywords, KeyMail, KeyNotice, KeyLocation, KeyPhone, KeyURL})
	require.Equal(t, []string{"com.github", "com.peepeth", "com.linkedin", "com.twitter", "io.keybase", "org.telegram"}, []string{KeyGitHub, KeyPeepeth, KeyLinkedIn, KeyTwitter, KeyKeybase, KeyTelegram})
	require.Equal(t, []string{"vnd.github", "vnd.peepeth", "vnd.twitter"}, []string{LegacyKeyGitHub, LegacyKeyPeepeth, LegacyKeyTwitter})
}

func TestIsGlobalKey(t *testing.T) {
	for _, key := range []string{"a", "x-1", "0", "-", "my-key-2"} {
		require.True(t, IsGlobalKey(key), key)
	}
	for _, key := range []string{"", "Avatar", "my_key", "com.github", "café", "a b", "URL"} {
		require.False(t, IsGlobalKey(key), key)
	}
}

func TestIsServiceKey(t *testing.T) {
	for _, key := range []string{"com.example.users", "com.example.groups.public", "eth.ricmoo", "io.x"} {
		require.True(t, IsServiceKey(key), key)
	}
	for _, key := range []string{"", ".", "com", ".com", "com.", "com..github", "avatar"} {
		require.False(t, IsServiceKey(key), key)
	}
}

func TestIsValidDisplay(t *testing.T) {
	require.True(t, IsValidDisplay("ricmoo.eth", "RicMoo.eth"))
	require.True(t, IsValidDisplay("ricmoo.eth", "ricmoo.eth"))
	require.True(t, IsValidDisplay("ξ.eth", "Ξ.ETH"))
	require.False(t, IsValidDisplay("ricmoo.eth", "RicMoo.ETH "))
	require.False(t, IsValidDisplay("ricmoo.eth", "vitalik.eth"))
	require.False(t, IsValidDisplay("ricmoo.eth", ""))
	require.False(t, IsValidDisplay("", ""))
}
