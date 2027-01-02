package kinetiq

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
)

// Function signatures of the Kinetiq StakingAccountant views.
var (
	hypeToKHYPEFn            = abi.NewFunction("HYPEToKHYPE", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	kHYPEToHYPEFn            = abi.NewFunction("kHYPEToHYPE", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Uint256))
	accountantTotalStakedFn  = abi.NewFunction("totalStaked", nil, abi.NewTypes(abi.Uint256))
	accountantTotalClaimedFn = abi.NewFunction("totalClaimed", nil, abi.NewTypes(abi.Uint256))
	totalRewardsFn           = abi.NewFunction("totalRewards", nil, abi.NewTypes(abi.Uint256))
	totalSlashingFn          = abi.NewFunction("totalSlashing", nil, abi.NewTypes(abi.Uint256))
)

// EncodeHYPEToKHYPE returns the calldata for HYPEToKHYPE(amount).
func EncodeHYPEToKHYPE(amount *big.Int) ([]byte, error) {
	data, err := hypeToKHYPEFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeHYPEToKHYPE: %w", err)
	}
	return data, nil
}

// DecodeHYPEToKHYPE decodes the return data of HYPEToKHYPE, the kHYPE that Amount HYPE mints at the current rate.
func DecodeHYPEToKHYPE(data []byte) (*big.Int, error) {
	out, err := hypeToKHYPEFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeHYPEToKHYPE: %w", err)
	}
	return out, nil
}

// EncodeKHYPEToHYPE returns the calldata for kHYPEToHYPE(amount).
func EncodeKHYPEToHYPE(amount *big.Int) ([]byte, error) {
	data, err := kHYPEToHYPEFn.EncodeCall(amount)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: encodeKHYPEToHYPE: %w", err)
	}
	return data, nil
}

// DecodeKHYPEToHYPE decodes the return data of kHYPEToHYPE, the HYPE that Amount kHYPE is worth at the current rate.
func DecodeKHYPEToHYPE(data []byte) (*big.Int, error) {
	out, err := kHYPEToHYPEFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeKHYPEToHYPE: %w", err)
	}
	return out, nil
}

// EncodeAccountantTotalStaked returns the calldata for totalStaked().
func EncodeAccountantTotalStaked() []byte {
	return accountantTotalStakedFn.SelectorBytes()
}

// DecodeAccountantTotalStaked decodes the return data of totalStaked, the HYPE staked across the authorized managers.
func DecodeAccountantTotalStaked(data []byte) (*big.Int, error) {
	out, err := accountantTotalStakedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeAccountantTotalStaked: %w", err)
	}
	return out, nil
}

// EncodeAccountantTotalClaimed returns the calldata for totalClaimed().
func EncodeAccountantTotalClaimed() []byte {
	return accountantTotalClaimedFn.SelectorBytes()
}

// DecodeAccountantTotalClaimed decodes the return data of totalClaimed, the HYPE claimed across the authorized managers.
func DecodeAccountantTotalClaimed(data []byte) (*big.Int, error) {
	out, err := accountantTotalClaimedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeAccountantTotalClaimed: %w", err)
	}
	return out, nil
}

// EncodeTotalRewards returns the calldata for totalRewards().
func EncodeTotalRewards() []byte {
	return totalRewardsFn.SelectorBytes()
}

// DecodeTotalRewards decodes the return data of totalRewards, the validator rewards credited to stakers.
func DecodeTotalRewards(data []byte) (*big.Int, error) {
	out, err := totalRewardsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeTotalRewards: %w", err)
	}
	return out, nil
}

// EncodeTotalSlashing returns the calldata for totalSlashing().
func EncodeTotalSlashing() []byte {
	return totalSlashingFn.SelectorBytes()
}

// DecodeTotalSlashing decodes the return data of totalSlashing, the slashing debited from stakers.
func DecodeTotalSlashing(data []byte) (*big.Int, error) {
	out, err := totalSlashingFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kinetiq: decodeTotalSlashing: %w", err)
	}
	return out, nil
}
