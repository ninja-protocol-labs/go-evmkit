package stakehub

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

func TestRequestsValidate(t *testing.T) {
	hub := types.MustNewAddressFromHex("0x0000000000000000000000000000000000002002")
	a := types.MustNewAddressFromHex("0x773760b0708a5Cc369c346993a0c225D8e4043B1")
	b := types.MustNewAddressFromHex("0x696606f04f7597F444265657C8c13039Fd759b14")
	zero := types.ZeroAddress()
	one := big.NewInt(1)
	wide := new(big.Int).Lsh(big.NewInt(1), 256)
	negative := big.NewInt(-1)

	for _, tc := range []struct {
		name string
		req  interface{ Validate() error }
		want string
	}{
		{"hub ok", NewStakeHubRequest(hub), ""},
		{"hub nil", (*StakeHubRequest)(nil), "request is nil"},
		{"hub contract nil", NewStakeHubRequest(nil), "contract is nil"},
		{"hub contract zero", NewStakeHubRequest(zero), "contract is the zero address"},
		{"validator ok", NewValidatorRequest(hub, a), ""},
		{"validator operator nil", NewValidatorRequest(hub, nil), "operator is nil"},
		{"validator operator zero", NewValidatorRequest(hub, zero), "operator is the zero address"},
		{"agent nil", NewAgentRequest(hub, nil), "agent is nil"},
		{"consensus zero", NewConsensusRequest(hub, zero), "consensus is the zero address"},
		{"blacklist nil", NewBlackListRequest(hub, nil), "account is nil"},
		{"vote ok", NewVoteAddressRequest(hub, []byte{0xab}), ""},
		{"vote empty", NewVoteAddressRequest(hub, nil), "voteAddress is empty"},
		{"record ok", NewValidatorRecordRequest(hub, a, one), ""},
		{"record index nil", NewValidatorRecordRequest(hub, a, nil), "index is nil"},
		{"record index wide", NewValidatorRecordRequest(hub, a, wide), "index is out of uint256 range"},
		{"page ok", NewPageRequest(hub, big.NewInt(0), big.NewInt(0)), ""},
		{"page offset negative", NewPageRequest(hub, negative, one), "offset is out of uint256 range"},
		{"page limit nil", NewPageRequest(hub, one, nil), "limit is nil"},
		{"node ids ok", NewNodeIDsRequest(hub, []*types.Address{a, b}), ""},
		{"node ids empty", NewNodeIDsRequest(hub, nil), "operators is empty"},
		{"node ids zero entry", NewNodeIDsRequest(hub, []*types.Address{a, zero}), "operators[1] is nil or the zero address"},
		{"delegate ok", NewDelegateRequest(hub, a, one, true), ""},
		{"delegate zero amount ok", NewDelegateRequest(hub, a, big.NewInt(0), false), ""},
		{"delegate amount nil", NewDelegateRequest(hub, a, nil, false), "amount is nil"},
		{"delegate operator zero", NewDelegateRequest(hub, zero, one, false), "operator is the zero address"},
		{"undelegate zero shares ok", NewUndelegateRequest(hub, a, big.NewInt(0)), ""},
		{"undelegate shares wide", NewUndelegateRequest(hub, a, wide), "shares is out of uint256 range"},
		{"redelegate ok", NewRedelegateRequest(hub, a, b, one, false), ""},
		{"redelegate same ok", NewRedelegateRequest(hub, a, a, one, false), ""},
		{"redelegate destination nil", NewRedelegateRequest(hub, a, nil, one, false), "destination is nil"},
		{"redelegate source zero", NewRedelegateRequest(hub, zero, b, one, false), "source is the zero address"},
		{"claim ok", NewClaimRequest(hub, a, big.NewInt(0)), ""},
		{"claim number nil", NewClaimRequest(hub, a, nil), "requestNumber is nil"},
		{"claim batch ok", NewClaimBatchRequest(hub, []*types.Address{a, b}, []*big.Int{big.NewInt(0), one}), ""},
		{"claim batch empty", NewClaimBatchRequest(hub, nil, nil), "operators is empty"},
		{"claim batch mismatch", NewClaimBatchRequest(hub, []*types.Address{a, b}, []*big.Int{one}), "1 requestNumbers for 2 operators"},
		{"claim batch nil number", NewClaimBatchRequest(hub, []*types.Address{a}, []*big.Int{nil}), "requestNumbers[0] is nil or out of uint256 range"},
		{"credit ok", NewStakeCreditRequest(a), ""},
		{"credit contract nil", NewStakeCreditRequest(nil), "contract is nil"},
		{"delegator zero", NewDelegatorRequest(a, zero), "delegator is the zero address"},
		{"shares negative", NewSharesRequest(a, negative), "shares is out of uint256 range"},
		{"pooled amount nil", NewPooledBNBRequest(a, nil), "amount is nil"},
		{"locked ok", NewLockedBNBsRequest(a, b, big.NewInt(0)), ""},
		{"locked number wide", NewLockedBNBsRequest(a, b, wide), "number is out of uint256 range"},
		{"unbond ok", NewUnbondRequestAtRequest(a, b, big.NewInt(0)), ""},
		{"unbond delegator nil", NewUnbondRequestAtRequest(a, nil, one), "delegator is nil"},
		{"record credit index nil", NewRecordRequest(a, nil), "index is nil"},
	} {
		err := tc.req.Validate()
		if tc.want == "" {
			require.NoError(t, err, tc.name)
			continue
		}
		require.ErrorIs(t, err, bind.ErrInvalidRequest, tc.name)
		require.ErrorContains(t, err, tc.want, tc.name)
	}
}
