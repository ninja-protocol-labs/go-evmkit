package nodeinterface

import (
	"encoding/json/v2"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

func TestConstructors(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	data := []byte{0x01}
	baseFee := big.NewInt(1)
	l1 := big.NewInt(2)
	auths := []core.Authorization{{Nonce: 1}}

	components := NewGasEstimateComponents(3, 4, baseFee, l1)
	require.Equal(t, uint64(3), components.GasEstimate)
	require.Equal(t, uint64(4), components.GasEstimateForL1)
	require.Same(t, baseFee, components.BaseFee)
	require.Same(t, l1, components.L1BaseFeeEstimate)

	l1Component := NewGasEstimateL1Component(5, baseFee, l1)
	require.Equal(t, uint64(5), l1Component.GasEstimateForL1)
	require.Same(t, baseFee, l1Component.BaseFee)
	require.Same(t, l1, l1Component.L1BaseFeeEstimate)

	componentsReq := NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress, to, true, data)
	require.Same(t, DefaultNodeInterfaceAddress, componentsReq.Contract)
	require.Same(t, to, componentsReq.To)
	require.True(t, componentsReq.ContractCreation)
	require.Equal(t, data, componentsReq.Data)

	l1Req := NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress, to, false, data)
	require.Same(t, DefaultNodeInterfaceAddress, l1Req.Contract)
	require.Same(t, to, l1Req.To)
	require.False(t, l1Req.ContractCreation)
	require.Equal(t, data, l1Req.Data)

	posterReq := NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress, to, data, auths)
	require.Same(t, DefaultNodeInterfaceAddress, posterReq.Contract)
	require.Same(t, to, posterReq.To)
	require.Equal(t, data, posterReq.Data)
	require.Equal(t, core.AuthorizationList(auths), posterReq.AuthorizationList)
}

func TestRequestsValidate(t *testing.T) {
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	auths := []core.Authorization{{Nonce: 1}}

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"components nil", (*GasEstimateComponentsRequest)(nil), "invalid request: request is nil"},
		{"components nil contract", NewGasEstimateComponentsRequest(nil, to, false, nil), "invalid request: contract is nil"},
		{"components nil to", NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress, nil, false, nil), "invalid request: to is nil"},
		{"components creation without to", NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress, nil, true, []byte{0x60}), ""},
		{"components on the node interface", NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress, DefaultNodeInterfaceAddress, false, nil), "invalid request: to is the NodeInterface itself"},
		{"components custom node interface", NewGasEstimateComponentsRequest(to, DefaultNodeInterfaceAddress, false, nil), ""},
		{"components valid", NewGasEstimateComponentsRequest(DefaultNodeInterfaceAddress, to, false, nil), ""},
		{"l1 nil", (*GasEstimateL1ComponentRequest)(nil), "invalid request: request is nil"},
		{"l1 nil contract", NewGasEstimateL1ComponentRequest(nil, to, false, nil), "invalid request: contract is nil"},
		{"l1 nil to", NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress, nil, false, nil), "invalid request: to is nil"},
		{"l1 creation without to", NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress, nil, true, nil), ""},
		{"l1 valid", NewGasEstimateL1ComponentRequest(DefaultNodeInterfaceAddress, to, false, []byte{0x01}), ""},
		{"poster nil", (*AuthorizationPosterGasRequest)(nil), "invalid request: request is nil"},
		{"poster nil contract", NewAuthorizationPosterGasRequest(nil, to, nil, auths), "invalid request: contract is nil"},
		{"poster nil to", NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress, nil, nil, auths), "invalid request: to is nil"},
		{"poster empty list", NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress, to, nil, nil), "invalid request: authorizationList is empty"},
		{"poster valid", NewAuthorizationPosterGasRequest(DefaultNodeInterfaceAddress, to, nil, auths), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestGasEstimateL1ComponentUnmarshalJSON(t *testing.T) {
	word, err := abi.Pack(gasEstimateL1ComponentFn.Outputs(), uint64(36_000), big.NewInt(10_000_000), big.NewInt(251_409_610))
	require.NoError(t, err)

	got := NewGasEstimateL1Component(1, big.NewInt(1), big.NewInt(1))
	require.NoError(t, json.Unmarshal([]byte(`"`+encoding.Hex.EncodePrefixed(word)+`"`), got))
	require.Equal(t, uint64(36_000), got.GasEstimateForL1)
	require.Equal(t, "10000000", got.BaseFee.String())
	require.Equal(t, "251409610", got.L1BaseFeeEstimate.String())

	for _, data := range []string{`null`, `5`, `"0xzz"`, `"0x"`, `"0x01"`} {
		require.Error(t, json.Unmarshal([]byte(data), got), data)
	}
}

func TestRestOfNodeInterfaceRequestsValidate(t *testing.T) {
	a := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	hash := types.MustNewHashFromHex("0x0102030405060708091011121314151617181920212223242526272829303132")
	one := big.NewInt(1)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"retryable nil", (*EstimateRetryableTicketRequest)(nil), "invalid request: request is nil"},
		{"retryable nil contract", NewEstimateRetryableTicketRequest(nil, a, one, a, one, a, a, nil), "invalid request: contract is nil"},
		{"retryable nil sender", NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, nil, one, a, one, a, a, nil), "invalid request: sender is nil"},
		{"retryable nil deposit", NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, a, nil, a, one, a, a, nil), "invalid request: deposit is nil"},
		{"retryable nil l2CallValue", NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, a, one, a, nil, a, a, nil), "invalid request: l2CallValue is nil"},
		{"retryable nil excess refund", NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, a, one, a, one, nil, a, nil), "invalid request: excessFeeRefundAddress is nil"},
		{"retryable nil call value refund", NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, a, one, a, one, a, nil, nil), "invalid request: callValueRefundAddress is nil"},
		{"retryable creation", NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, a, one, nil, one, a, a, []byte{0x60}), ""},
		{"outbox nil", (*ConstructOutboxProofRequest)(nil), "invalid request: request is nil"},
		{"outbox nil contract", NewConstructOutboxProofRequest(nil, 2, 1), "invalid request: contract is nil"},
		{"outbox leaf at size", NewConstructOutboxProofRequest(DefaultNodeInterfaceAddress, 2, 2), "invalid request: leaf 2 is not below size 2"},
		{"outbox empty accumulator", NewConstructOutboxProofRequest(DefaultNodeInterfaceAddress, 0, 0), "invalid request: leaf 0 is not below size 0"},
		{"outbox valid", NewConstructOutboxProofRequest(DefaultNodeInterfaceAddress, 2, 1), ""},
		{"batch nil", (*FindBatchContainingBlockRequest)(nil), "invalid request: request is nil"},
		{"batch nil contract", NewFindBatchContainingBlockRequest(nil, 1), "invalid request: contract is nil"},
		{"batch valid", NewFindBatchContainingBlockRequest(DefaultNodeInterfaceAddress, 0), ""},
		{"confirmations nil", (*GetL1ConfirmationsRequest)(nil), "invalid request: request is nil"},
		{"confirmations nil contract", NewGetL1ConfirmationsRequest(nil, hash), "invalid request: contract is nil"},
		{"confirmations nil hash", NewGetL1ConfirmationsRequest(DefaultNodeInterfaceAddress, nil), "invalid request: blockHash is nil"},
		{"confirmations valid", NewGetL1ConfirmationsRequest(DefaultNodeInterfaceAddress, hash), ""},
		{"legacy nil", (*LegacyLookupMessageBatchProofRequest)(nil), "invalid request: request is nil"},
		{"legacy nil contract", NewLegacyLookupMessageBatchProofRequest(nil, one, 0), "invalid request: contract is nil"},
		{"legacy nil batch", NewLegacyLookupMessageBatchProofRequest(DefaultNodeInterfaceAddress, nil, 0), "invalid request: batchNum is nil"},
		{"legacy valid", NewLegacyLookupMessageBatchProofRequest(DefaultNodeInterfaceAddress, one, 0), ""},
		{"genesis nil", (*NitroGenesisBlockRequest)(nil), "invalid request: request is nil"},
		{"genesis nil contract", NewNitroGenesisBlockRequest(nil), "invalid request: contract is nil"},
		{"genesis valid", NewNitroGenesisBlockRequest(DefaultNodeInterfaceAddress), ""},
		{"l1 num nil", (*BlockL1NumRequest)(nil), "invalid request: request is nil"},
		{"l1 num nil contract", NewBlockL1NumRequest(nil, 1), "invalid request: contract is nil"},
		{"l1 num valid", NewBlockL1NumRequest(DefaultNodeInterfaceAddress, 1), ""},
		{"range nil", (*L2BlockRangeForL1Request)(nil), "invalid request: request is nil"},
		{"range nil contract", NewL2BlockRangeForL1Request(nil, 1), "invalid request: contract is nil"},
		{"range valid", NewL2BlockRangeForL1Request(DefaultNodeInterfaceAddress, 1), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, bind.ErrInvalidRequest)
			require.EqualError(t, err, tc.want)
		})
	}
}

func TestRestOfNodeInterfaceConstructors(t *testing.T) {
	send := types.NewHashFromBytes([]byte{0x01})
	root := types.NewHashFromBytes([]byte{0x02})
	proof := []types.Hash{*send}
	path := big.NewInt(1)
	sender := types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	dest := types.MustNewAddressFromHex("0x2222222222222222222222222222222222222222")

	outbox := NewOutboxProof(send, root, proof)
	require.Same(t, send, outbox.Send)
	require.Same(t, root, outbox.Root)
	require.Equal(t, proof, outbox.Proof)

	legacy := NewLegacyMessageBatchProof(proof, path, sender, dest, big.NewInt(2), big.NewInt(3), big.NewInt(4), big.NewInt(5), []byte{0x06})
	require.Same(t, path, legacy.Path)
	require.Same(t, sender, legacy.L2Sender)
	require.Same(t, dest, legacy.L1Dest)
	require.Equal(t, "2 3 4 5", legacy.L2Block.String()+" "+legacy.L1Block.String()+" "+legacy.Timestamp.String()+" "+legacy.Amount.String())
	require.Equal(t, []byte{0x06}, legacy.CalldataForL1)

	r := NewL2BlockRange(7, 9)
	require.Equal(t, uint64(7), r.FirstBlock)
	require.Equal(t, uint64(9), r.LastBlock)

	retryable := NewEstimateRetryableTicketRequest(DefaultNodeInterfaceAddress, sender, big.NewInt(1), dest, big.NewInt(2), sender, dest, []byte{0x01})
	require.Same(t, DefaultNodeInterfaceAddress, retryable.Contract)
	require.Same(t, sender, retryable.Sender)
	require.Same(t, dest, retryable.To)
	require.Same(t, sender, retryable.ExcessFeeRefundAddress)
	require.Same(t, dest, retryable.CallValueRefundAddress)
	require.Equal(t, []byte{0x01}, retryable.Data)

	outboxReq := NewConstructOutboxProofRequest(DefaultNodeInterfaceAddress, 5, 4)
	require.Equal(t, uint64(5), outboxReq.Size)
	require.Equal(t, uint64(4), outboxReq.Leaf)
	require.Equal(t, uint64(8), NewFindBatchContainingBlockRequest(DefaultNodeInterfaceAddress, 8).BlockNum)
	require.Same(t, send, NewGetL1ConfirmationsRequest(DefaultNodeInterfaceAddress, send).BlockHash)
	legacyReq := NewLegacyLookupMessageBatchProofRequest(DefaultNodeInterfaceAddress, path, 3)
	require.Same(t, path, legacyReq.BatchNum)
	require.Equal(t, uint64(3), legacyReq.Index)
	require.Same(t, DefaultNodeInterfaceAddress, NewNitroGenesisBlockRequest(DefaultNodeInterfaceAddress).Contract)
	require.Equal(t, uint64(11), NewBlockL1NumRequest(DefaultNodeInterfaceAddress, 11).L2BlockNum)
	require.Equal(t, uint64(12), NewL2BlockRangeForL1Request(DefaultNodeInterfaceAddress, 12).BlockNum)
}

func TestDecodeReceiptFields(t *testing.T) {
	base := `"transactionHash":"0x5f2a2f8a52c0e6c2d1bdb3f1b4c55d1b6b7a5e6b9f7b5c2a1d0e9f8a7b6c5d4e","transactionIndex":"0x1","blockHash":"0x8a1c7b2f3e4d5c6b7a8f9e0d1c2b3a4f5e6d7c8b9a0f1e2d3c4b5a6f7e8d9c0b","blockNumber":"0xa1b2c3","from":"0x6667c8dc9fbfec411e7c1ee2b24de960149f930f","to":"0x000000000000000000000000000000000000dead","status":"0x1","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","effectiveGasPrice":"0x989680","type":"0x2","logs":[],"logsBloom":"0x"`
	for _, tc := range []struct {
		name   string
		extra  string
		gasL1  string
		l1     string
		boost  bool
		errMsg string
	}{
		{"all fields", `,"gasUsedForL1":"0x1f4","l1BlockNumber":"0x8b0c1e","timeboosted":true`, "500", "9112606", true, ""},
		{"not timeboosted", `,"gasUsedForL1":"0x0","l1BlockNumber":"0x8b0c1e","timeboosted":false`, "0", "9112606", false, ""},
		{"non-arbitrum receipt", ``, "", "", false, ""},
		{"bad gasUsedForL1", `,"gasUsedForL1":"0xzz"`, "", "", false, "nodeinterface: decodeReceiptFields: gasUsedForL1: "},
		{"bad l1BlockNumber", `,"l1BlockNumber":"0xgg"`, "", "", false, "nodeinterface: decodeReceiptFields: l1BlockNumber: "},
	} {
		var receipt core.Receipt
		require.NoError(t, json.Unmarshal([]byte(`{`+base+tc.extra+`}`), &receipt), tc.name)
		fields, err := DecodeReceiptFields(&receipt)
		if tc.errMsg != "" {
			require.ErrorContains(t, err, tc.errMsg, tc.name)
			require.Nil(t, fields, tc.name)
			continue
		}
		require.NoError(t, err, tc.name)
		require.Equal(t, tc.boost, fields.Timeboosted, tc.name)
		if tc.gasL1 == "" {
			require.Nil(t, fields.GasUsedForL1, tc.name)
			require.Nil(t, fields.L1BlockNumber, tc.name)
			continue
		}
		require.Equal(t, tc.gasL1, fields.GasUsedForL1.String(), tc.name)
		require.Equal(t, tc.l1, fields.L1BlockNumber.String(), tc.name)
	}

	_, err := DecodeReceiptFields(nil)
	require.EqualError(t, err, "nodeinterface: decodeReceiptFields: receipt is nil")
}

func TestRequestsRejectOutOfRangeValues(t *testing.T) {
	contract := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C8")
	to := types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")
	one := big.NewInt(1)
	top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	over := new(big.Int).Lsh(big.NewInt(1), 256)

	for _, v := range []*big.Int{big.NewInt(-1), over} {
		for _, tc := range []struct {
			r   interface{ Validate() error }
			msg string
		}{
			{NewEstimateRetryableTicketRequest(contract, to, v, to, one, to, to, nil), "deposit"},
			{NewEstimateRetryableTicketRequest(contract, to, one, to, v, to, to, nil), "l2CallValue"},
			{NewLegacyLookupMessageBatchProofRequest(contract, v, 0), "batchNum"},
		} {
			err := tc.r.Validate()
			require.ErrorIs(t, err, bind.ErrInvalidRequest, "%T %s", tc.r, v)
			require.EqualError(t, err, "invalid request: "+tc.msg+" is out of uint256 range", "%T %s", tc.r, v)
		}
	}
	for _, r := range []interface{ Validate() error }{
		NewEstimateRetryableTicketRequest(contract, to, top, to, top, to, to, nil),
		NewLegacyLookupMessageBatchProofRequest(contract, top, 0),
	} {
		require.NoError(t, r.Validate(), "%T", r)
	}
}
