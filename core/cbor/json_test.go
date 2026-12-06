package cbor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestToJSONFollowsRFC8949Section61(t *testing.T) {
	for _, v := range []struct {
		hex  string
		want string
	}{
		{"00", "0"},
		{"1bffffffffffffffff", "18446744073709551615"},
		{"3bffffffffffffffff", "-18446744073709551616"},
		{"3903e7", "-1000"},
		{"c249010000000000000000", `"AQAAAAAAAAAA"`},
		{"c349010000000000000000", `"~AQAAAAAAAAAA"`},
		{"f93e00", "1.5"},
		{"fb3ff199999999999a", "1.1"},
		{"f98000", "-0"},
		{"fb7e37e43c8800759c", "1e+300"},
		{"f97e00", "null"},
		{"f97c00", "null"},
		{"fbfff0000000000000", "null"},
		{"f4", "false"},
		{"f5", "true"},
		{"f6", "null"},
		{"f7", "null"},
		{"f0", "null"},
		{"f8ff", "null"},
		{"40", `""`},
		{"4401020304", `"AQIDBA"`},
		{"43fbefff", `"--__"`},
		{"60", `""`},
		{"6c3c3e2622220a5c0001e6b0b4", `"<>&\"\"\n\\\u0000\u0001水"`},
		{"64f0908591", `"𐅑"`},
		{"80", "[]"},
		{"8301820203820405", "[1,[2,3],[4,5]]"},
		{"a0", "{}"},
		{"a26162016161820203", `{"a":[2,3],"b":1}`},
		{"bf6346756ef563416d7421ff", `{"Amt":-2,"Fun":true}`},
		{"5f42010243030405ff", `"AQIDBAU"`},
		{"7f657374726561646d696e67ff", `"streaming"`},
		{"c074323031332d30332d32315432303a30343a30305a", `"2013-03-21T20:04:00Z"`},
		{"c11a514b67b0", "1363896240"},
		{"d82076687474703a2f2f7777772e6578616d706c652e636f6d", `"http://www.example.com"`},
		{"d5824201024103", `["AQI","Aw"]`},
		{"d6824201024103", `["AQI=","Aw=="]`},
		{"d74401020304", `"01020304"`},
		{"d7d5824201024103", `["AQI","Aw"]`},
		{"d6c2420102", `"AQI"`},
		{"d9d9f7a1616101", `{"a":1}`},
	} {
		data, err := encoding.Hex.Decode(v.hex)
		require.NoError(t, err)
		json, err := ToJSON(data)
		require.NoError(t, err, v.hex)
		require.Equal(t, v.want, string(json), v.hex)
	}
}

func TestToJSONRejectsNonTextKeys(t *testing.T) {
	for _, hex := range []string{"a201020304", "a14161f5", "a1f4f5"} {
		data, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		json, err := ToJSON(data)
		require.ErrorContains(t, err, "cbor: toJSON: map: ", hex)
		require.Nil(t, json)
	}
}

func TestToJSONRejectsWhatDecodeRejects(t *testing.T) {
	for _, hex := range []string{"c3c34130", "c2a0", "c26161", "c201", "c030", "c06161", "c16161", "a2616101616102"} {
		data, err := encoding.Hex.Decode(hex)
		require.NoError(t, err)
		json, err := ToJSON(data)
		require.ErrorContains(t, err, "cbor: toJSON: ", hex)
		require.Nil(t, json)
	}
}
