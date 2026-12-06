package erc4361

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestParsingPositiveVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/parsing_positive.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Message string `json:"message"`
		Fields  struct {
			Scheme         *string  `json:"scheme"`
			Domain         string   `json:"domain"`
			Address        string   `json:"address"`
			Statement      *string  `json:"statement"`
			URI            string   `json:"uri"`
			Version        string   `json:"version"`
			ChainID        uint64   `json:"chainId"`
			Nonce          string   `json:"nonce"`
			IssuedAt       string   `json:"issuedAt"`
			ExpirationTime string   `json:"expirationTime"`
			NotBefore      string   `json:"notBefore"`
			RequestID      *string  `json:"requestId"`
			Resources      []string `json:"resources"`
		} `json:"fields"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 20)

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			m, err := Parse(v.Message)
			require.NoError(t, err)
			scheme := ""
			if v.Fields.Scheme != nil {
				scheme = *v.Fields.Scheme
			}
			require.Equal(t, scheme, m.Scheme)
			require.Equal(t, v.Fields.Domain, m.Domain)
			require.Equal(t, v.Fields.Address, m.Address.String())
			require.Equal(t, v.Fields.Statement, m.Statement)
			require.Equal(t, v.Fields.URI, m.URI)
			require.Equal(t, v.Fields.Version, m.Version)
			require.Equal(t, v.Fields.ChainID, m.ChainID)
			require.Equal(t, v.Fields.Nonce, m.Nonce)
			require.Equal(t, v.Fields.IssuedAt, m.IssuedAt)
			require.Equal(t, v.Fields.ExpirationTime, m.ExpirationTime)
			require.Equal(t, v.Fields.NotBefore, m.NotBefore)
			require.Equal(t, v.Fields.RequestID, m.RequestID)
			require.Equal(t, v.Fields.Resources, m.Resources)
			require.Equal(t, v.Message, m.String(), "a checksummed message renders back byte for byte")
		})
	}
}

func TestParsingNegativeVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/parsing_negative.json")
	require.NoError(t, err)
	var vectors map[string]string
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 37)

	for name, message := range vectors {
		t.Run(name, func(t *testing.T) {
			m, err := Parse(message)
			require.ErrorIs(t, err, ErrInvalidMessage)
			require.Nil(t, m)
		})
	}
}

func TestParsingWarningVectorsParseButRenderChecksummed(t *testing.T) {
	raw, err := os.ReadFile("testdata/parsing_warnings.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Message string `json:"message"`
		Fields  struct {
			Address string `json:"address"`
		} `json:"fields"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 2)

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			m, err := Parse(v.Message)
			require.NoError(t, err)
			require.True(t, strings.EqualFold(v.Fields.Address, m.Address.String()))
			require.NotEqual(t, v.Message, m.String(), "String() checksums the address, so verify the original text")
			require.Equal(t, strings.Replace(v.Message, v.Fields.Address, m.Address.String(), 1), m.String())
		})
	}
}

func TestValidSpecificationVectorsKeepAbsentApartFromEmpty(t *testing.T) {
	raw, err := os.ReadFile("testdata/valid_specification.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Message string `json:"msg"`
		Items   struct {
			Statement *string  `json:"statement"`
			RequestID *string  `json:"requestId"`
			Resources []string `json:"resources"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 9)

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			m, err := Parse(v.Message)
			require.NoError(t, err)
			require.Equal(t, v.Items.Statement, m.Statement)
			require.Equal(t, v.Items.RequestID, m.RequestID)
			require.Equal(t, v.Items.Resources == nil, m.Resources == nil)
			require.Equal(t, len(v.Items.Resources), len(m.Resources))
			require.Equal(t, v.Message, m.String())
		})
	}
}

func TestValidURIVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/valid_uris.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Message string `json:"msg"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 36)

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			m, err := Parse(v.Message)
			require.NoError(t, err)
			require.Equal(t, v.Message, m.String())
		})
	}
}

func TestInvalidURIVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/invalid_uris.json")
	require.NoError(t, err)
	var vectors map[string]string
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 17)

	for name, message := range vectors {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(message)
			require.ErrorIs(t, err, ErrInvalidMessage)
		})
	}
}

func TestValidResourceVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/valid_resources.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Message   string   `json:"msg"`
		Resources []string `json:"resources"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 8)

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			m, err := Parse(v.Message)
			require.NoError(t, err)
			require.Equal(t, v.Resources, m.Resources)
		})
	}
}

func TestInvalidResourceVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/invalid_resources.json")
	require.NoError(t, err)
	var vectors map[string]string
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 16)

	for name, message := range vectors {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(message)
			require.ErrorIs(t, err, ErrInvalidMessage)
		})
	}
}

func TestCharacterRuleVectors(t *testing.T) {
	rules := map[string]func(string) bool{
		"scheme":      validScheme,
		"statement":   validStatement,
		"pct-encoded": func(s string) bool { return scanPctEncoded(s, func(byte) bool { return false }) },
		"userinfo":    validUserinfo,
		"IPvFuture":   validIPvFuture,
		"reg-name":    validRegName,
		"segment-nz":  func(s string) bool { return s != "" && validPchars(s) },
		"fragment":    validQueryOrFragment,
	}

	for _, file := range []string{"testdata/valid_chars.json", "testdata/invalid_chars.json"} {
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		var vectors map[string]struct {
			Rule   string `json:"rule"`
			Input  string `json:"input"`
			Answer bool   `json:"answer"`
		}
		require.NoError(t, json.Unmarshal(raw, &vectors))
		require.NotEmpty(t, vectors)

		for name, v := range vectors {
			t.Run(file+"/"+name, func(t *testing.T) {
				rule, ok := rules[v.Rule]
				require.True(t, ok, "rule %q", v.Rule)
				require.Equal(t, v.Answer, rule(v.Input), "%q", v.Input)
			})
		}
	}
}

func TestMessageObjectVectors(t *testing.T) {
	for _, file := range []string{"testdata/message_objects.json", "testdata/parsing_negative_objects.json"} {
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		var vectors map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(raw, &vectors))
		require.NotEmpty(t, vectors)

		for name, rawVector := range vectors {
			t.Run(file+"/"+name, func(t *testing.T) {
				var wrapped struct {
					Msg   map[string]any `json:"msg"`
					Error string         `json:"error"`
				}
				require.NoError(t, json.Unmarshal(rawVector, &wrapped))
				fields, wantValid := wrapped.Msg, wrapped.Error == "none"
				if fields == nil {
					require.NoError(t, json.Unmarshal(rawVector, &fields))
					wantValid = false
				}

				m := &Message{}
				var buildErr error
				m.Domain, _ = fields["domain"].(string)
				if address, ok := fields["address"].(string); ok {
					m.Address, buildErr = parseAddress(address)
				}
				if statement, ok := fields["statement"].(string); ok {
					m.Statement = &statement
				}
				m.URI, _ = fields["uri"].(string)
				m.Version, _ = fields["version"].(string)
				switch chainID := fields["chainId"].(type) {
				case float64:
					m.ChainID = uint64(chainID)
				case nil:
				default:
					buildErr = ErrInvalidMessage
				}
				m.Nonce, _ = fields["nonce"].(string)
				m.IssuedAt, _ = fields["issuedAt"].(string)
				m.ExpirationTime, _ = fields["expirationTime"].(string)
				m.NotBefore, _ = fields["notBefore"].(string)
				if requestID, ok := fields["requestId"].(string); ok {
					m.RequestID = &requestID
				}
				if resources, ok := fields["resources"].([]any); ok {
					m.Resources = []string{}
					for _, resource := range resources {
						m.Resources = append(m.Resources, resource.(string))
					}
				}

				err := buildErr
				if err == nil {
					err = m.Validate()
				}
				if wantValid {
					require.NoError(t, err)
					parsed, err := Parse(m.String())
					require.NoError(t, err)
					require.Equal(t, m.String(), parsed.String())
					return
				}
				require.ErrorIs(t, err, ErrInvalidMessage)
			})
		}
	}
}

func TestVerificationPositiveVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/verification_positive.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Domain         string  `json:"domain"`
		Address        string  `json:"address"`
		Statement      *string `json:"statement"`
		URI            string  `json:"uri"`
		Version        string  `json:"version"`
		ChainID        uint64  `json:"chainId"`
		Nonce          string  `json:"nonce"`
		IssuedAt       string  `json:"issuedAt"`
		ExpirationTime string  `json:"expirationTime"`
		NotBefore      string  `json:"notBefore"`
		Time           string  `json:"time"`
		Signature      string  `json:"signature"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 4)

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			address, err := parseAddress(v.Address)
			require.NoError(t, err)
			m := &Message{Domain: v.Domain, Address: address, Statement: v.Statement, URI: v.URI, Version: v.Version, ChainID: v.ChainID, Nonce: v.Nonce, IssuedAt: v.IssuedAt, ExpirationTime: v.ExpirationTime, NotBefore: v.NotBefore}
			signature, err := encoding.Hex.Decode(v.Signature)
			require.NoError(t, err)
			opts := NewCheckOptions()
			if v.Time != "" {
				at, err := time.Parse(time.RFC3339Nano, v.Time)
				require.NoError(t, err)
				opts.WithTime(at)
			}

			verified, err := VerifyEOA(m.String(), signature, opts)
			require.NoError(t, err)
			require.True(t, verified.Address.Equal(address))
		})
	}
}

func TestVerificationNegativeVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/verification_negative.json")
	require.NoError(t, err)
	var vectors map[string]struct {
		Domain         string  `json:"domain"`
		Address        string  `json:"address"`
		Statement      *string `json:"statement"`
		URI            string  `json:"uri"`
		Version        string  `json:"version"`
		ChainID        uint64  `json:"chainId"`
		Nonce          string  `json:"nonce"`
		IssuedAt       string  `json:"issuedAt"`
		ExpirationTime string  `json:"expirationTime"`
		NotBefore      string  `json:"notBefore"`
		Time           string  `json:"time"`
		DomainBinding  string  `json:"domainBinding"`
		MatchNonce     string  `json:"matchNonce"`
		Signature      string  `json:"signature"`
	}
	require.NoError(t, json.Unmarshal(raw, &vectors))
	require.Len(t, vectors, 10)
	want := map[string]error{
		"expired message":        ErrExpired,
		"domain binding":         ErrDomainMismatch,
		"custom time":            ErrExpired,
		"custom nonce":           ErrNonceMismatch,
		"malformed signature":    ErrInvalidSignature,
		"wrong signature":        ErrInvalidSignature,
		"not yet valid":          ErrNotYetValid,
		"invalid issuedAt":       ErrInvalidMessage,
		"invalid notBefore":      ErrInvalidMessage,
		"invalid expirationTime": ErrInvalidMessage,
	}

	for name, v := range vectors {
		t.Run(name, func(t *testing.T) {
			address, err := parseAddress(v.Address)
			require.NoError(t, err)
			m := &Message{Domain: v.Domain, Address: address, Statement: v.Statement, URI: v.URI, Version: v.Version, ChainID: v.ChainID, Nonce: v.Nonce, IssuedAt: v.IssuedAt, ExpirationTime: v.ExpirationTime, NotBefore: v.NotBefore}
			signature, err := encoding.Hex.Decode(v.Signature)
			if name == "malformed signature" {
				require.Error(t, err)
				signature, err = encoding.Hex.Decode(v.Signature[:len(v.Signature)-1])
			}
			require.NoError(t, err)
			opts := NewCheckOptions().WithDomain(v.DomainBinding).WithNonce(v.MatchNonce)
			if v.Time != "" {
				at, err := time.Parse(time.RFC3339Nano, v.Time)
				require.NoError(t, err)
				opts.WithTime(at)
			}

			verified, err := VerifyEOA(m.String(), signature, opts)
			require.ErrorIs(t, err, want[name])
			require.Nil(t, verified)
		})
	}
}
