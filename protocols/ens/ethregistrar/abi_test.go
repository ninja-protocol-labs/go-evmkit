package ethregistrar

import (
	"encoding/binary"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math/big"
	"testing"

	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestInterfaceIDs(t *testing.T) {
	tests := []struct {
		name string
		id   erc165.InterfaceID
		fns  [][]byte
		want string
	}{
		{"IETHRegistrar", IETHRegistrarID, [][]byte{commitFn.SelectorBytes(), registerFn.SelectorBytes(), commitmentAtFn.SelectorBytes(), getRegisterPriceFn.SelectorBytes(), isAvailableFn.SelectorBytes(), makeCommitmentFn.SelectorBytes()}, "0xc1401b80"},
		{"IETHRenewer", IETHRenewerID, [][]byte{renewFn.SelectorBytes(), renewBatchFn.SelectorBytes(), getRenewPriceFn.SelectorBytes(), isRenewableFn.SelectorBytes(), getRemainingGracePeriodFn.SelectorBytes(), gracePeriodFn.SelectorBytes()}, "0x37e6a567"},
		{"IRentPriceOracleProvider", IRentPriceOracleProviderID, [][]byte{rentPriceOracleFn.SelectorBytes()}, "0x7b39ba16"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var xor uint32
			for _, fn := range tc.fns {
				xor ^= binary.BigEndian.Uint32(fn)
			}
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.id[:]))
			require.Equal(t, binary.BigEndian.Uint32(tc.id[:]), xor)
		})
	}
}

func TestSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  []byte
		want string
	}{
		{"GRACE_PERIOD", EncodeGracePeriod(), "0xc1a287e2"},
		{"MIN_COMMITMENT_AGE", EncodeMinCommitmentAge(), "0x2e4f692a"},
		{"MAX_COMMITMENT_AGE", EncodeMaxCommitmentAge(), "0x8ccb9ea6"},
		{"MIN_REGISTER_DURATION", EncodeMinRegisterDuration(), "0xa40938bd"},
		{"MIN_RENEW_DURATION", EncodeMinRenewDuration(), "0x307a64a5"},
		{"ETH_REGISTRY", EncodeETHRegistry(), "0x47500708"},
		{"BENEFICIARY", EncodeBeneficiary(), "0x2f99c6cc"},
		{"rentPriceOracle", EncodeRentPriceOracle(), "0x7b39ba16"},
		{"owner", EncodeOwner(), "0x8da5cb5b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got))
		})
	}
}

func TestErrorSelectors(t *testing.T) {
	tests := []struct {
		name string
		got  [4]byte
		want string
	}{
		{"UnexpiredCommitmentExists", errUnexpiredCommitmentExists.Selector(), "0x0a059d71"},
		{"CommitmentTooNew", errCommitmentTooNew.Selector(), "0x6be614e3"},
		{"CommitmentTooOld", errCommitmentTooOld.Selector(), "0x0cb9df3f"},
		{"NameNotAvailable", errNameNotAvailable.Selector(), "0x477707e8"},
		{"DurationTooShort", errDurationTooShort.Selector(), "0xa096b844"},
		{"NameNotRenewable", errNameNotRenewable.Selector(), "0x1caefaa0"},
		{"InvalidOwner", errInvalidOwner.Selector(), "0x49e27cff"},
		{"NotValid", errNotValid.Selector(), "0xdbfa2886"},
		{"PaymentTokenNotSupported", errPaymentTokenNotSupported.Selector(), "0x02e2ae9e"},
		{"SafeERC20FailedOperation", errSafeERC20FailedOperation.Selector(), "0x5274afe7"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(tc.got[:]))
		})
	}
}

func TestEventTopics(t *testing.T) {
	tests := []struct {
		name   string
		event  *abi.Event
		want   string
		topics int
	}{
		{"CommitmentMade", commitmentMadeEvent, "0x561eb038a114723afa3c72b445add7b8602de546264da1e7e826af628316dbcb", 1},
		{"NameRegistered", nameRegisteredEvent, "0xebd3982eafd13b820e3edb2a4abd57a82ce3b8802e0cd45637a5de51383f9fac", 3},
		{"NameRenewed", nameRenewedEvent, "0xbd0c01e5bf66003280556423db4a8bf79043c146ac57f657c30049dd43316649", 3},
		{"RentPriceOracleUpdated", rentPriceOracleUpdatedEvent, "0x1c7fc0b502196498c71ac9519a0d4b981ad9332bb9f67a3688f7beda68fb7ac9", 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			topic0, ok := tc.event.Topic0()
			require.True(t, ok)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(topic0[:]))
			require.Equal(t, tc.topics, tc.event.TopicCount())
		})
	}
}

func TestEncodeCalls(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	subregistry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")
	secret := [32]byte(types.MustNewHashFromHex("0x65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b").Bytes())
	referrer := [32]byte(types.MustNewHashFromHex("0x9b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e").Bytes())
	registration := NewRegistration("evmkit", owner, secret, subregistry, resolver, 31536000, referrer)

	tests := []struct {
		name string
		got  func() ([]byte, error)
		want string
	}{
		{"commit", func() ([]byte, error) { return EncodeCommit(secret) }, "0xf14fcbc865462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b"},
		{"register", func() ([]byte, error) { return EncodeRegister(registration, token) }, "0xcff3e7c20000000000000000000000000000000000000000000000000000000000000100000000000000000000000000111111111111111111111111111111111111111165462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b000000000000000000000000222222222222222222222222222222222222222200000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000001e13380000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa9b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"renew", func() ([]byte, error) { return EncodeRenew(NewRenewData("evmkit", 31536000, referrer), token) }, "0x2d06649b0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000001e133809b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"renewBatch", func() ([]byte, error) {
			return EncodeRenewBatch([]RenewData{*NewRenewData("evmkit", 31536000, referrer), *NewRenewData("nick", 1, [32]byte{})}, token)
		}, "0x959d530d0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000e000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000001e133809b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e000000000000000000000000000000000000000000000000000000000000000665766d6b6974000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000000000001000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000046e69636b00000000000000000000000000000000000000000000000000000000"},
		{"renewBatch empty", func() ([]byte, error) { return EncodeRenewBatch([]RenewData{}, token) }, "0x959d530d0000000000000000000000000000000000000000000000000000000000000040000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa0000000000000000000000000000000000000000000000000000000000000000"},
		{"commitmentAt", func() ([]byte, error) { return EncodeCommitmentAt(secret) }, "0x16a9253565462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b"},
		{"getRegisterPrice", func() ([]byte, error) { return EncodeGetRegisterPrice("evmkit", 31536000, token) }, "0x61907b1200000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000001e13380000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"getRenewPrice", func() ([]byte, error) { return EncodeGetRenewPrice("evmkit", 31536000, token) }, "0xddf0effc00000000000000000000000000000000000000000000000000000000000000600000000000000000000000000000000000000000000000000000000001e13380000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"isAvailable", func() ([]byte, error) { return EncodeIsAvailable("evmkit") }, "0x965306aa0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"isRenewable", func() ([]byte, error) { return EncodeIsRenewable("evmkit") }, "0x130d6f000000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"getRemainingGracePeriod", func() ([]byte, error) { return EncodeGetRemainingGracePeriod("evmkit") }, "0x802295ef0000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
		{"makeCommitment", func() ([]byte, error) { return EncodeMakeCommitment(registration) }, "0x1e966f0700000000000000000000000000000000000000000000000000000000000000e0000000000000000000000000111111111111111111111111111111111111111165462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b000000000000000000000000222222222222222222222222222222222222222200000000000000000000000033333333333333333333333333333333333333330000000000000000000000000000000000000000000000000000000001e133809b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.got()
			require.NoError(t, err)
			require.Equal(t, tc.want, encoding.Hex.EncodePrefixed(got))
		})
	}
}

func TestEncodeCallsRejectInvalidInputs(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	token := types.MustNewAddressFromHex("0x240b0316Df57887DBBE58b586508b19e633a14aa")

	_, err := EncodeRegister(&Registration{}, token)
	require.EqualError(t, err, "ethregistrar: encodeRegister: invalid request: label is empty")
	_, err = EncodeRegister(NewRegistration("evmkit", owner, [32]byte{}, owner, owner, 1, [32]byte{}), nil)
	require.ErrorContains(t, err, "ethregistrar: encodeRegister: ")
	_, err = EncodeMakeCommitment(NewRegistration("evmkit", owner, [32]byte{}, nil, owner, 1, [32]byte{}))
	require.EqualError(t, err, "ethregistrar: encodeMakeCommitment: invalid request: subregistry is nil")
	_, err = EncodeRenew(NewRenewData("evmkit", 1, [32]byte{}), nil)
	require.ErrorContains(t, err, "ethregistrar: encodeRenew: ")
	_, err = EncodeRenewBatch([]RenewData{*NewRenewData("evmkit", 1, [32]byte{}), {}}, nil)
	require.ErrorContains(t, err, "ethregistrar: encodeRenewBatch: ")
	_, err = EncodeGetRegisterPrice("evmkit", 1, nil)
	require.ErrorContains(t, err, "ethregistrar: encodeGetRegisterPrice: ")
	_, err = EncodeGetRenewPrice("evmkit", 1, nil)
	require.ErrorContains(t, err, "ethregistrar: encodeGetRenewPrice: ")
}

func TestComputeCommitment(t *testing.T) {
	owner := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	subregistry := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")
	resolver := types.MustNewAddressFromHex("0x3333333333333333333333333333333333333333")
	other := types.MustNewAddressFromHex("0x4444444444444444444444444444444444444444")
	secret := [32]byte(types.MustNewHashFromHex("0x65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b").Bytes())
	referrer := [32]byte(types.MustNewHashFromHex("0x9b6738edc3ab9b4f910c49b09c405b7ddfa1f5578bca3bd1864689c1c557e59e").Bytes())

	got, err := ComputeCommitment(NewRegistration("evmkit", owner, secret, subregistry, resolver, 31536000, referrer))
	require.NoError(t, err)
	require.Equal(t, "0x7a8816ba8c7a54591f763ca94895dc39e0f2536dd05e4c2b47359fca9e165206", got.String())

	makeCommitmentReturn, err := encoding.Hex.Decode("0x7a8816ba8c7a54591f763ca94895dc39e0f2536dd05e4c2b47359fca9e165206")
	require.NoError(t, err)
	onchain, err := DecodeMakeCommitment(makeCommitmentReturn)
	require.NoError(t, err)
	require.True(t, got.Equal(onchain))

	variants := []*Registration{
		NewRegistration("evmkit2", owner, secret, subregistry, resolver, 31536000, referrer),
		NewRegistration("evmkit", other, secret, subregistry, resolver, 31536000, referrer),
		NewRegistration("evmkit", owner, [32]byte{1}, subregistry, resolver, 31536000, referrer),
		NewRegistration("evmkit", owner, secret, other, resolver, 31536000, referrer),
		NewRegistration("evmkit", owner, secret, subregistry, other, 31536000, referrer),
		NewRegistration("evmkit", owner, secret, subregistry, resolver, 31536001, referrer),
		NewRegistration("evmkit", owner, secret, subregistry, resolver, 31536000, [32]byte{}),
	}
	seen := map[string]int{got.String(): -1}
	for i, v := range variants {
		h, err := ComputeCommitment(v)
		require.NoError(t, err)
		prev, dup := seen[h.String()]
		require.False(t, dup, "variant %d collides with %d", i, prev)
		seen[h.String()] = i
	}

	_, err = ComputeCommitment(NewRegistration("evmkit", nil, secret, subregistry, resolver, 1, referrer))
	require.EqualError(t, err, "ethregistrar: computeCommitment: invalid request: owner is nil or zero")
	_, err = ComputeCommitment(NewRegistration("evmkit", types.ZeroAddress(), secret, subregistry, resolver, 1, referrer))
	require.EqualError(t, err, "ethregistrar: computeCommitment: invalid request: owner is nil or zero")
	_, err = ComputeCommitment(NewRegistration("", owner, secret, subregistry, resolver, 1, referrer))
	require.EqualError(t, err, "ethregistrar: computeCommitment: invalid request: label is empty")
}

func TestNewSecret(t *testing.T) {
	a, err := NewSecret()
	require.NoError(t, err)
	b, err := NewSecret()
	require.NoError(t, err)
	require.NotEqual(t, [32]byte{}, a)
	require.NotEqual(t, a, b)
}

func TestDecodeReturns(t *testing.T) {
	registerReturn, err := encoding.Hex.Decode("0x3ab909183ce5dbec00bfe031c131ebe211dacb2b275c99d96167415d00000000")
	require.NoError(t, err)
	tokenID, err := DecodeRegister(registerReturn)
	require.NoError(t, err)
	require.Equal(t, "26561074693982588790181303877980380616157242561779433561062362624844986580992", tokenID.String())

	priceReturn, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000007a121500000000000000000000000000000000000000000000000000000000000004d2")
	require.NoError(t, err)
	price, err := DecodeGetRegisterPrice(priceReturn)
	require.NoError(t, err)
	require.Equal(t, int64(8000021), price.Base.Int64())
	require.Equal(t, int64(1234), price.Premium.Int64())
	require.Equal(t, int64(8001255), price.Total().Int64())

	amountReturn, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000007a1215")
	require.NoError(t, err)
	amount, err := DecodeUint256(amountReturn)
	require.NoError(t, err)
	require.Equal(t, int64(8000021), amount.Int64())

	boolReturn, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	ok, err := DecodeBool(boolReturn)
	require.NoError(t, err)
	require.True(t, ok)

	uint64Return, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000000000000024ea00")
	require.NoError(t, err)
	seconds, err := DecodeUint64(uint64Return)
	require.NoError(t, err)
	require.Equal(t, uint64(2419200), seconds)
	maxUint64Return, err := encoding.Hex.Decode("0x000000000000000000000000000000000000000000000000ffffffffffffffff")
	require.NoError(t, err)
	seconds, err = DecodeUint64(maxUint64Return)
	require.NoError(t, err)
	require.Equal(t, uint64(18446744073709551615), seconds)

	addressReturn, err := encoding.Hex.Decode("0x0000000000000000000000008196665d4ca7488b6474a9ec8e7d2719fb42263a")
	require.NoError(t, err)
	addr, err := DecodeAddress(addressReturn)
	require.NoError(t, err)
	require.True(t, addr.Equal(types.MustNewAddressFromHex("0x8196665D4ca7488B6474a9EC8E7d2719FB42263A")))
}

func TestDecodeReturnsRejectMalformedData(t *testing.T) {
	word, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000001")
	require.NoError(t, err)
	short := word[:31]
	dirtyUint64, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000010000000000000000")
	require.NoError(t, err)
	dirtyBool, err := encoding.Hex.Decode("0x0000000000000000000000000000000000000000000000000000000000000002")
	require.NoError(t, err)
	dirtyAddress, err := encoding.Hex.Decode("0x0000000000000000000000018196665d4ca7488b6474a9ec8e7d2719fb42263a")
	require.NoError(t, err)
	baseOnly, err := encoding.Hex.Decode("0x00000000000000000000000000000000000000000000000000000000007a1215")
	require.NoError(t, err)

	_, err = DecodeRegister(short)
	require.ErrorContains(t, err, "ethregistrar: decodeRegister: ")
	_, err = DecodeGetRegisterPrice(baseOnly)
	require.ErrorContains(t, err, "ethregistrar: decodeGetRegisterPrice: ")
	_, err = DecodeUint256(short)
	require.ErrorContains(t, err, "ethregistrar: decodeUint256: ")
	_, err = DecodeBool(dirtyBool)
	require.ErrorContains(t, err, "ethregistrar: decodeBool: ")
	_, err = DecodeUint64(dirtyUint64)
	require.ErrorContains(t, err, "ethregistrar: decodeUint64: ")
	_, err = DecodeAddress(dirtyAddress)
	require.ErrorContains(t, err, "ethregistrar: decodeAddress: ")
	_, err = DecodeMakeCommitment(short)
	require.ErrorContains(t, err, "ethregistrar: decodeMakeCommitment: ")
}

func TestDecodeError(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
		msg  string
	}{
		{"UnexpiredCommitmentExists", "0x0a059d7165462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b", ErrUnexpiredCommitmentExists, "unexpired commitment exists"},
		{"CommitmentTooNew", "0x6be614e365462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b000000000000000000000000000000000000000000000000000000006b1539cf000000000000000000000000000000000000000000000000000000006b153993", ErrCommitmentTooNew, "commitment too new: 0x65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b valid from 1796553167, block time 1796553107"},
		{"CommitmentTooOld", "0x0cb9df3f65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b0000000000000000000000000000000000000000000000000000000000015180000000000000000000000000000000000000000000000000000000006b153993", ErrCommitmentTooOld, "commitment too old: 0x65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b valid to 86400, block time 1796553107"},
		{"NameNotAvailable", "0x477707e800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000007766974616c696b00000000000000000000000000000000000000000000000000", ErrNameNotAvailable, "name not available"},
		{"DurationTooShort", "0xa096b844000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000024ea00", ErrDurationTooShort, "duration too short: 10 < 2419200"},
		{"NameNotRenewable", "0x1caefaa00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000000665766d6b69740000000000000000000000000000000000000000000000000000", ErrNameNotRenewable, "name not renewable"},
		{"InvalidOwner", "0x49e27cff", ErrInvalidOwner, "invalid owner"},
		{"NotValid", "0xdbfa2886000000000000000000000000000000000000000000000000000000000000002000000000000000000000000000000000000000000000000000000000000000026162000000000000000000000000000000000000000000000000000000000000", ErrNotValid, "label not valid"},
		{"PaymentTokenNotSupported", "0x02e2ae9e000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa", ErrPaymentTokenNotSupported, "payment token not supported"},
		{"SafeERC20FailedOperation", "0x5274afe7000000000000000000000000240b0316df57887dbbe58b586508b19e633a14aa", ErrSafeERC20FailedOperation, "payment token transfer failed"},
		{"Error(string)", "0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000002845524332303a207472616e7366657220616d6f756e74206578636565647320616c6c6f77616e6365000000000000000000000000000000000000000000000000", ErrUnknown, "unknown revert: ERC20: transfer amount exceeds allowance"},
		{"unknown selector", "0xdeadbeef", ErrUnknown, "unknown revert: 0xdeadbeef"},
		{"too short", "0x0a05", ErrUnknown, "unknown revert: 0x0a05"},
		{"truncated CommitmentTooNew", "0x6be614e365462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b", ErrCommitmentTooNew, "commitment too new"},
		{"truncated CommitmentTooOld", "0x0cb9df3f65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b", ErrCommitmentTooOld, "commitment too old"},
		{"truncated DurationTooShort", "0xa096b844000000000000000000000000000000000000000000000000000000000000000a", ErrDurationTooShort, "duration too short"},
		{"dirty DurationTooShort", "0xa096b8440000000000000000000000000000000000000000000000010000000000000000000000000000000000000000000000000000000000000000000000000024ea00", ErrDurationTooShort, "duration too short"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := encoding.Hex.Decode(tc.data)
			require.NoError(t, err)
			err = DecodeError(data)
			require.ErrorIs(t, err, tc.want)
			require.EqualError(t, err, tc.msg)
		})
	}
}

func TestDecodeErrorTypedFields(t *testing.T) {
	commitment := [32]byte(types.MustNewHashFromHex("0x65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b").Bytes())

	tooNewData, err := encoding.Hex.Decode("0x6be614e365462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b000000000000000000000000000000000000000000000000000000006b1539cf000000000000000000000000000000000000000000000000000000006b153993")
	require.NoError(t, err)
	tooNew, ok := errors.AsType[*CommitmentTooNewError](DecodeError(tooNewData))
	require.True(t, ok)
	require.Equal(t, NewCommitmentTooNewError(commitment, 1796553167, 1796553107), tooNew)

	tooOldData, err := encoding.Hex.Decode("0x0cb9df3f65462b0520ef7d3df61b9992ed3bea0c56ead753be7c8b3614e0ce01e4cac41b0000000000000000000000000000000000000000000000000000000000015180000000000000000000000000000000000000000000000000000000006b153993")
	require.NoError(t, err)
	tooOld, ok := errors.AsType[*CommitmentTooOldError](DecodeError(tooOldData))
	require.True(t, ok)
	require.Equal(t, NewCommitmentTooOldError(commitment, 86400, 1796553107), tooOld)

	durationData, err := encoding.Hex.Decode("0xa096b844000000000000000000000000000000000000000000000000000000000000000a000000000000000000000000000000000000000000000000000000000024ea00")
	require.NoError(t, err)
	short, ok := errors.AsType[*DurationTooShortError](DecodeError(durationData))
	require.True(t, ok)
	require.Equal(t, NewDurationTooShortError(10, 2419200), short)

	tooNewSelectorOnly, err := encoding.Hex.Decode("0x6be614e3")
	require.NoError(t, err)
	_, ok = errors.AsType[*CommitmentTooNewError](DecodeError(tooNewSelectorOnly))
	require.False(t, ok)
	require.NotErrorIs(t, DecodeError(tooNewSelectorOnly), ErrCommitmentTooOld)
	tooOldSelectorOnly, err := encoding.Hex.Decode("0x0cb9df3f")
	require.NoError(t, err)
	require.NotErrorIs(t, DecodeError(tooOldSelectorOnly), ErrCommitmentTooNew)
}

func TestMapRevertError(t *testing.T) {
	require.NoError(t, MapRevertError(nil))
	var success *rpc.ResponseError
	require.NoError(t, MapRevertError(success))

	plain := errors.New("dial tcp: connection refused")
	require.Equal(t, plain, MapRevertError(plain))

	for _, data := range []string{``, `"0x"`, `"0xzz"`, `"0x0a05"`, `{"x":1}`} {
		rpcErr := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(data)}
		require.Equal(t, rpcErr, MapRevertError(rpcErr), data)
	}

	notAvailable := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x477707e800000000000000000000000000000000000000000000000000000000000000200000000000000000000000000000000000000000000000000000000000000007766974616c696b00000000000000000000000000000000000000000000000000"`)}
	mapped := MapRevertError(fmt.Errorf("rpc: eth_call: %w", notAvailable))
	require.ErrorIs(t, mapped, ErrNameNotAvailable)
	var rpcErr *rpc.ResponseError
	require.ErrorAs(t, mapped, &rpcErr)
	require.ErrorContains(t, mapped, "name not available: rpc: eth_call: ")

	allowance := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xfb8f41b2000000000000000000000000f633e7fc17e2bbe0d0965d18ec1821dcb754a3d3000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000007a1215"`)}
	mapped = MapRevertError(allowance)
	require.ErrorIs(t, mapped, erc20.ErrInsufficientAllowance)
	require.NotErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, erc20.ErrUnknown)
	require.ErrorAs(t, mapped, &rpcErr)

	reason := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0x08c379a00000000000000000000000000000000000000000000000000000000000000020000000000000000000000000000000000000000000000000000000000000002845524332303a207472616e7366657220616d6f756e74206578636565647320616c6c6f77616e6365000000000000000000000000000000000000000000000000"`)}
	mapped = MapRevertError(reason)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.NotErrorIs(t, mapped, erc20.ErrUnknown)
	require.ErrorContains(t, mapped, "unknown revert: ERC20: transfer amount exceeds allowance: ")

	unknown := &rpc.ResponseError{Code: 3, Message: "execution reverted", Data: jsontext.Value(`"0xdeadbeef"`)}
	mapped = MapRevertError(unknown)
	require.ErrorIs(t, mapped, ErrUnknown)
	require.EqualError(t, mapped, "unknown revert: 0xdeadbeef: "+unknown.Error())
}

func TestRegisterPriceTotalDoesNotAlias(t *testing.T) {
	price := NewRegisterPrice(big.NewInt(5), big.NewInt(7))
	total := price.Total()
	total.SetInt64(0)
	require.Equal(t, int64(5), price.Base.Int64())
	require.Equal(t, int64(7), price.Premium.Int64())
	require.Equal(t, int64(12), price.Total().Int64())
}
