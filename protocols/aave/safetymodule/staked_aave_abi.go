package safetymodule

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from StakedAaveV3.
var (
	claimRewardsAndStakeFn = abi.NewFunction("claimRewardsAndStake", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
)

// EncodeClaimRewardsAndStake returns the calldata for claimRewardsAndStake(to, amount).
func EncodeClaimRewardsAndStake(to *types.Address, amount *big.Int) ([]byte, error) {
	data, err := claimRewardsAndStakeFn.EncodeCall(to, amount)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: encodeClaimRewardsAndStake: %w", err)
	}
	return data, nil
}

// DecodeClaimRewardsAndStake decodes the return data of claimRewardsAndStake, the rewards claimed and restaked.
func DecodeClaimRewardsAndStake(data []byte) (*big.Int, error) {
	out, err := claimRewardsAndStakeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("safetymodule: decodeClaimRewardsAndStake: %w", err)
	}
	return out, nil
}
