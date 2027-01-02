package kelp

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures of the Kelp LRTWithdrawalManager withdrawal calls and views, without the operator, Aave and admin ones.
var (
	withdrawalDelayBlocksFn      = abi.NewFunction("withdrawalDelayBlocks", nil, abi.NewTypes(abi.Uint256))
	minRSETHAmountToWithdrawFn   = abi.NewFunction("minRsEthAmountToWithdraw", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	nextUnusedNonceFn            = abi.NewFunction("nextUnusedNonce", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	nextLockedNonceFn            = abi.NewFunction("nextLockedNonce", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	unlockedWithdrawalsCountFn   = abi.NewFunction("unlockedWithdrawalsCount", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	assetsCommittedFn            = abi.NewFunction("assetsCommitted", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	availableAssetAmountFn       = abi.NewFunction("getAvailableAssetAmount", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	expectedAssetAmountFn        = abi.NewFunction("getExpectedAssetAmount", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256))
	isInstantWithdrawalEnabledFn = abi.NewFunction("isInstantWithdrawalEnabled", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	instantWithdrawalFeeFn       = abi.NewFunction("instantWithdrawalFee", nil, abi.NewTypes(abi.Uint256))
	hasUnlockedWithdrawalsFn     = abi.NewFunction("hasUnlockedWithdrawals", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	userAssociatedNoncesFn       = abi.NewFunction("userAssociatedNonces", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint128, abi.Uint128))
	userWithdrawalFn             = abi.NewFunction("getUserWithdrawalRequest", abi.NewTypes(abi.Address, abi.Address, abi.Uint256), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256, abi.Uint256))
	withdrawalFn                 = abi.NewFunction("withdrawalRequests", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint256, abi.Uint256, abi.Uint256))
	initiateWithdrawalFn         = abi.NewFunction("initiateWithdrawal", abi.NewTypes(abi.Address, abi.Uint256, abi.String), nil)
	completeWithdrawalFn         = abi.NewFunction("completeWithdrawal", abi.NewTypes(abi.Address, abi.String), nil)
	instantWithdrawalFn          = abi.NewFunction("instantWithdrawal", abi.NewTypes(abi.Address, abi.Uint256, abi.String), nil)
)

// EncodeWithdrawalDelayBlocks returns the calldata for withdrawalDelayBlocks().
func EncodeWithdrawalDelayBlocks() []byte {
	return withdrawalDelayBlocksFn.SelectorBytes()
}

// DecodeWithdrawalDelayBlocks decodes the return data of withdrawalDelayBlocks, the blocks a withdrawal waits after it is unlocked, on top of the operator unlocking the queue.
func DecodeWithdrawalDelayBlocks(data []byte) (*big.Int, error) {
	out, err := withdrawalDelayBlocksFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeWithdrawalDelayBlocks: %w", err)
	}
	return out, nil
}

// EncodeMinRSETHAmountToWithdraw returns the calldata for minRsEthAmountToWithdraw(asset).
func EncodeMinRSETHAmountToWithdraw(asset *types.Address) ([]byte, error) {
	data, err := minRSETHAmountToWithdrawFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeMinRSETHAmountToWithdraw: %w", err)
	}
	return data, nil
}

// DecodeMinRSETHAmountToWithdraw decodes the return data of minRsEthAmountToWithdraw, the smallest rsETH amount a withdrawal to Asset takes.
func DecodeMinRSETHAmountToWithdraw(data []byte) (*big.Int, error) {
	out, err := minRSETHAmountToWithdrawFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeMinRSETHAmountToWithdraw: %w", err)
	}
	return out, nil
}

// EncodeNextUnusedNonce returns the calldata for nextUnusedNonce(asset).
func EncodeNextUnusedNonce(asset *types.Address) ([]byte, error) {
	data, err := nextUnusedNonceFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeNextUnusedNonce: %w", err)
	}
	return data, nil
}

// DecodeNextUnusedNonce decodes the return data of nextUnusedNonce, the nonce the next withdrawal of Asset gets.
func DecodeNextUnusedNonce(data []byte) (*big.Int, error) {
	out, err := nextUnusedNonceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeNextUnusedNonce: %w", err)
	}
	return out, nil
}

// EncodeNextLockedNonce returns the calldata for nextLockedNonce(asset).
func EncodeNextLockedNonce(asset *types.Address) ([]byte, error) {
	data, err := nextLockedNonceFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeNextLockedNonce: %w", err)
	}
	return data, nil
}

// DecodeNextLockedNonce decodes the return data of nextLockedNonce, the first nonce of Asset the operator has not unlocked, so lower nonces are claimable.
func DecodeNextLockedNonce(data []byte) (*big.Int, error) {
	out, err := nextLockedNonceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeNextLockedNonce: %w", err)
	}
	return out, nil
}

// EncodeUnlockedWithdrawalsCount returns the calldata for unlockedWithdrawalsCount(asset).
func EncodeUnlockedWithdrawalsCount(asset *types.Address) ([]byte, error) {
	data, err := unlockedWithdrawalsCountFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeUnlockedWithdrawalsCount: %w", err)
	}
	return data, nil
}

// DecodeUnlockedWithdrawalsCount decodes the return data of unlockedWithdrawalsCount, the unlocked withdrawals of Asset not yet claimed.
func DecodeUnlockedWithdrawalsCount(data []byte) (*big.Int, error) {
	out, err := unlockedWithdrawalsCountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeUnlockedWithdrawalsCount: %w", err)
	}
	return out, nil
}

// EncodeAssetsCommitted returns the calldata for assetsCommitted(asset).
func EncodeAssetsCommitted(asset *types.Address) ([]byte, error) {
	data, err := assetsCommittedFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAssetsCommitted: %w", err)
	}
	return data, nil
}

// DecodeAssetsCommitted decodes the return data of assetsCommitted, the Asset promised to open withdrawals.
func DecodeAssetsCommitted(data []byte) (*big.Int, error) {
	out, err := assetsCommittedFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAssetsCommitted: %w", err)
	}
	return out, nil
}

// EncodeAvailableAssetAmount returns the calldata for getAvailableAssetAmount(asset).
func EncodeAvailableAssetAmount(asset *types.Address) ([]byte, error) {
	data, err := availableAssetAmountFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeAvailableAssetAmount: %w", err)
	}
	return data, nil
}

// DecodeAvailableAssetAmount decodes the return data of getAvailableAssetAmount, the Asset a new withdrawal can still claim, deposits less commitments.
func DecodeAvailableAssetAmount(data []byte) (*big.Int, error) {
	out, err := availableAssetAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeAvailableAssetAmount: %w", err)
	}
	return out, nil
}

// EncodeExpectedAssetAmount returns the calldata for getExpectedAssetAmount(asset, amount).
func EncodeExpectedAssetAmount(asset *types.Address, amount *big.Int) ([]byte, error) {
	data, err := expectedAssetAmountFn.EncodeCall(asset, amount)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeExpectedAssetAmount: %w", err)
	}
	return data, nil
}

// DecodeExpectedAssetAmount decodes the return data of getExpectedAssetAmount, the Asset that Amount rsETH is worth at the oracle prices.
func DecodeExpectedAssetAmount(data []byte) (*big.Int, error) {
	out, err := expectedAssetAmountFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeExpectedAssetAmount: %w", err)
	}
	return out, nil
}

// EncodeIsInstantWithdrawalEnabled returns the calldata for isInstantWithdrawalEnabled(asset).
func EncodeIsInstantWithdrawalEnabled(asset *types.Address) ([]byte, error) {
	data, err := isInstantWithdrawalEnabledFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeIsInstantWithdrawalEnabled: %w", err)
	}
	return data, nil
}

// DecodeIsInstantWithdrawalEnabled decodes the return data of isInstantWithdrawalEnabled, whether instant withdrawal to Asset is on.
func DecodeIsInstantWithdrawalEnabled(data []byte) (bool, error) {
	out, err := isInstantWithdrawalEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kelp: decodeIsInstantWithdrawalEnabled: %w", err)
	}
	return out, nil
}

// EncodeInstantWithdrawalFee returns the calldata for instantWithdrawalFee().
func EncodeInstantWithdrawalFee() []byte {
	return instantWithdrawalFeeFn.SelectorBytes()
}

// DecodeInstantWithdrawalFee decodes the return data of instantWithdrawalFee, the instant withdrawal fee in basis points of the asset paid.
func DecodeInstantWithdrawalFee(data []byte) (*big.Int, error) {
	out, err := instantWithdrawalFeeFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeInstantWithdrawalFee: %w", err)
	}
	return out, nil
}

// EncodeHasUnlockedWithdrawals returns the calldata for hasUnlockedWithdrawals(asset).
func EncodeHasUnlockedWithdrawals(asset *types.Address) ([]byte, error) {
	data, err := hasUnlockedWithdrawalsFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeHasUnlockedWithdrawals: %w", err)
	}
	return data, nil
}

// DecodeHasUnlockedWithdrawals decodes the return data of hasUnlockedWithdrawals, whether any unlocked withdrawal of Asset awaits its claim.
func DecodeHasUnlockedWithdrawals(data []byte) (bool, error) {
	out, err := hasUnlockedWithdrawalsFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("kelp: decodeHasUnlockedWithdrawals: %w", err)
	}
	return out, nil
}

// EncodeUserAssociatedNonces returns the calldata for userAssociatedNonces(asset, user).
func EncodeUserAssociatedNonces(asset, user *types.Address) ([]byte, error) {
	data, err := userAssociatedNoncesFn.EncodeCall(asset, user)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeUserAssociatedNonces: %w", err)
	}
	return data, nil
}

// DecodeUserAssociatedNonces decodes the return data of userAssociatedNonces, the bounds of the User's withdrawal queue for Asset.
func DecodeUserAssociatedNonces(data []byte) (*NonceRange, error) {
	vals, err := userAssociatedNoncesFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeUserAssociatedNonces: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("kelp: decodeUserAssociatedNonces: %d values, not 2", len(vals))
	}
	begin, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeUserAssociatedNonces: unexpected decoded type for begin: %T", vals[0])
	}
	end, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeUserAssociatedNonces: unexpected decoded type for end: %T", vals[1])
	}
	return NewNonceRange(begin, end), nil
}

// EncodeUserWithdrawal returns the calldata for getUserWithdrawalRequest(asset, user, index).
func EncodeUserWithdrawal(asset, user *types.Address, index *big.Int) ([]byte, error) {
	data, err := userWithdrawalFn.EncodeCall(asset, user, index)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeUserWithdrawal: %w", err)
	}
	return data, nil
}

// DecodeUserWithdrawal decodes the return data of getUserWithdrawalRequest, the User's Index-th open withdrawal of Asset.
func DecodeUserWithdrawal(data []byte) (*UserWithdrawal, error) {
	vals, err := userWithdrawalFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeUserWithdrawal: %w", err)
	}
	if len(vals) != 4 {
		return nil, fmt.Errorf("kelp: decodeUserWithdrawal: %d values, not 4", len(vals))
	}
	rsETHAmount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeUserWithdrawal: unexpected decoded type for rsETHAmount: %T", vals[0])
	}
	expectedAssetAmount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeUserWithdrawal: unexpected decoded type for expectedAssetAmount: %T", vals[1])
	}
	withdrawalStartBlock, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeUserWithdrawal: unexpected decoded type for withdrawalStartBlock: %T", vals[2])
	}
	userNonce, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeUserWithdrawal: unexpected decoded type for userNonce: %T", vals[3])
	}
	return NewUserWithdrawal(rsETHAmount, expectedAssetAmount, withdrawalStartBlock, userNonce), nil
}

// EncodeWithdrawal returns the calldata for withdrawalRequests(requestID).
func EncodeWithdrawal(requestID *types.Hash) ([]byte, error) {
	if requestID == nil {
		return nil, fmt.Errorf("kelp: encodeWithdrawal: requestID is nil")
	}
	data, err := withdrawalFn.EncodeCall(requestID.Bytes())
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeWithdrawal: %w", err)
	}
	return data, nil
}

// DecodeWithdrawal decodes the return data of withdrawalRequests, the withdrawal stored under RequestID.
func DecodeWithdrawal(data []byte) (*Withdrawal, error) {
	vals, err := withdrawalFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("kelp: decodeWithdrawal: %w", err)
	}
	if len(vals) != 3 {
		return nil, fmt.Errorf("kelp: decodeWithdrawal: %d values, not 3", len(vals))
	}
	rsETHUnstaked, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeWithdrawal: unexpected decoded type for rsETHUnstaked: %T", vals[0])
	}
	expectedAssetAmount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeWithdrawal: unexpected decoded type for expectedAssetAmount: %T", vals[1])
	}
	withdrawalStartBlock, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("kelp: decodeWithdrawal: unexpected decoded type for withdrawalStartBlock: %T", vals[2])
	}
	return NewWithdrawal(rsETHUnstaked, expectedAssetAmount, withdrawalStartBlock), nil
}

// EncodeInitiateWithdrawal returns the calldata for initiateWithdrawal(asset, rsETHAmount, referralID).
func EncodeInitiateWithdrawal(asset *types.Address, rsETHAmount *big.Int, referralID string) ([]byte, error) {
	data, err := initiateWithdrawalFn.EncodeCall(asset, rsETHAmount, referralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeInitiateWithdrawal: %w", err)
	}
	return data, nil
}

// EncodeCompleteWithdrawal returns the calldata for completeWithdrawal(asset, referralID).
func EncodeCompleteWithdrawal(asset *types.Address, referralID string) ([]byte, error) {
	data, err := completeWithdrawalFn.EncodeCall(asset, referralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeCompleteWithdrawal: %w", err)
	}
	return data, nil
}

// EncodeInstantWithdrawal returns the calldata for instantWithdrawal(asset, rsETHAmount, referralID).
func EncodeInstantWithdrawal(asset *types.Address, rsETHAmount *big.Int, referralID string) ([]byte, error) {
	data, err := instantWithdrawalFn.EncodeCall(asset, rsETHAmount, referralID)
	if err != nil {
		return nil, fmt.Errorf("kelp: encodeInstantWithdrawal: %w", err)
	}
	return data, nil
}
