package morpho

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Tuples from IMorpho: MarketParams, Market, Authorization and Signature.
var (
	marketParamsTuple  = abi.Tuple(abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint256)
	marketTuple        = abi.Tuple(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128)
	authorizationTuple = abi.Tuple(abi.Address, abi.Address, abi.Bool, abi.Uint256, abi.Uint256)
	signatureTuple     = abi.Tuple(abi.Uint8, abi.Bytes32, abi.Bytes32)
)

// Function signatures from IMorpho, IIrm, IAdaptiveCurveIrm and IOracle.
var (
	blueOwnerFn                   = abi.NewFunction("owner", nil, abi.NewTypes(abi.Address))
	blueFeeRecipientFn            = abi.NewFunction("feeRecipient", nil, abi.NewTypes(abi.Address))
	blueDomainSeparatorFn         = abi.NewFunction("DOMAIN_SEPARATOR", nil, abi.NewTypes(abi.Bytes32))
	blueIsIrmEnabledFn            = abi.NewFunction("isIrmEnabled", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	blueIsLltvEnabledFn           = abi.NewFunction("isLltvEnabled", abi.NewTypes(abi.Uint256), abi.NewTypes(abi.Bool))
	blueIsAuthorizedFn            = abi.NewFunction("isAuthorized", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Bool))
	blueNonceFn                   = abi.NewFunction("nonce", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	blueMarketFn                  = abi.NewFunction("market", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128, abi.Uint128))
	bluePositionFn                = abi.NewFunction("position", abi.NewTypes(abi.Bytes32, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint128, abi.Uint128))
	blueIDToMarketParamsFn        = abi.NewFunction("idToMarketParams", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Address, abi.Address, abi.Address, abi.Address, abi.Uint256))
	blueSupplyFn                  = abi.NewFunction("supply", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, abi.Address, abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	blueWithdrawFn                = abi.NewFunction("withdraw", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	blueBorrowFn                  = abi.NewFunction("borrow", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, abi.Address, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	blueRepayFn                   = abi.NewFunction("repay", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Uint256, abi.Address, abi.Bytes), abi.NewTypes(abi.Uint256, abi.Uint256))
	blueSupplyCollateralFn        = abi.NewFunction("supplyCollateral", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Address, abi.Bytes), nil)
	blueWithdrawCollateralFn      = abi.NewFunction("withdrawCollateral", abi.NewTypes(marketParamsTuple, abi.Uint256, abi.Address, abi.Address), nil)
	blueSetAuthorizationFn        = abi.NewFunction("setAuthorization", abi.NewTypes(abi.Address, abi.Bool), nil)
	blueSetAuthorizationWithSigFn = abi.NewFunction("setAuthorizationWithSig", abi.NewTypes(authorizationTuple, signatureTuple), nil)
	blueAccrueInterestFn          = abi.NewFunction("accrueInterest", abi.NewTypes(marketParamsTuple), nil)
	irmBorrowRateViewFn           = abi.NewFunction("borrowRateView", abi.NewTypes(marketParamsTuple, marketTuple), abi.NewTypes(abi.Uint256))
	irmRateAtTargetFn             = abi.NewFunction("rateAtTarget", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Int256))
	oraclePriceFn                 = abi.NewFunction("price", nil, abi.NewTypes(abi.Uint256))
)

// Events from Morpho Blue's EventsLib that a supplier or borrower sees.
var (
	blueSupplyEvent = abi.NewEvent("Supply", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	blueWithdrawEvent = abi.NewEvent("Withdraw", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	blueBorrowEvent = abi.NewEvent("Borrow", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	blueRepayEvent = abi.NewEvent("Repay", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	blueSupplyCollateralEvent = abi.NewEvent("SupplyCollateral", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	blueWithdrawCollateralEvent = abi.NewEvent("WithdrawCollateral", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	blueLiquidateEvent = abi.NewEvent("Liquidate", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
	blueSetAuthorizationEvent = abi.NewEvent("SetAuthorization", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	blueAccrueInterestEvent = abi.NewEvent("AccrueInterest", []abi.EventParam{
		{Type: abi.Bytes32, Indexed: true},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
		{Type: abi.Uint256},
	}, false)
)

// Sentinels for the Morpho Blue require reasons in ErrorsLib that Vault V2 does not share, matched with errors.Is after MapRevertError.
var (
	ErrNotOwner               = errors.New("not owner")
	ErrMaxLltvExceeded        = errors.New("max lltv exceeded")
	ErrMaxFeeExceeded         = errors.New("max fee exceeded")
	ErrAlreadySet             = errors.New("already set")
	ErrIrmNotEnabled          = errors.New("irm not enabled")
	ErrLltvNotEnabled         = errors.New("lltv not enabled")
	ErrMarketAlreadyCreated   = errors.New("market already created")
	ErrMarketNotCreated       = errors.New("market not created")
	ErrInconsistentInput      = errors.New("inconsistent input")
	ErrZeroAssets             = errors.New("zero assets")
	ErrInsufficientCollateral = errors.New("insufficient collateral")
	ErrInsufficientLiquidity  = errors.New("insufficient liquidity")
	ErrHealthyPosition        = errors.New("position is healthy")
	ErrInvalidSignature       = errors.New("invalid signature")
	ErrSignatureExpired       = errors.New("signature expired")
	ErrInvalidNonce           = errors.New("invalid nonce")
	ErrMaxUint128Exceeded     = errors.New("max uint128 exceeded")
)

// blueRevertReasons maps the Error(string) reasons of Morpho Blue's ErrorsLib to sentinels.
var blueRevertReasons = map[string]error{
	"not owner":                   ErrNotOwner,
	"max LLTV exceeded":           ErrMaxLltvExceeded,
	"max fee exceeded":            ErrMaxFeeExceeded,
	"already set":                 ErrAlreadySet,
	"IRM not enabled":             ErrIrmNotEnabled,
	"LLTV not enabled":            ErrLltvNotEnabled,
	"market already created":      ErrMarketAlreadyCreated,
	"no code":                     ErrNoCode,
	"market not created":          ErrMarketNotCreated,
	"inconsistent input":          ErrInconsistentInput,
	"zero assets":                 ErrZeroAssets,
	"zero address":                ErrZeroAddress,
	"unauthorized":                ErrUnauthorized,
	"insufficient collateral":     ErrInsufficientCollateral,
	"insufficient liquidity":      ErrInsufficientLiquidity,
	"position is healthy":         ErrHealthyPosition,
	"invalid signature":           ErrInvalidSignature,
	"signature expired":           ErrSignatureExpired,
	"invalid nonce":               ErrInvalidNonce,
	"transfer reverted":           ErrTransferReverted,
	"transfer returned false":     ErrTransferReturnedFalse,
	"transferFrom reverted":       ErrTransferFromReverted,
	"transferFrom returned false": ErrTransferFromReturnedFalse,
	"max uint128 exceeded":        ErrMaxUint128Exceeded,
}

// EncodeBlueOwner returns the calldata for owner().
func EncodeBlueOwner() []byte {
	return blueOwnerFn.SelectorBytes()
}

// DecodeBlueOwner decodes the return data of owner.
func DecodeBlueOwner(data []byte) (*types.Address, error) {
	out, err := blueOwnerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueOwner: %w", err)
	}
	return out, nil
}

// EncodeBlueFeeRecipient returns the calldata for feeRecipient().
func EncodeBlueFeeRecipient() []byte {
	return blueFeeRecipientFn.SelectorBytes()
}

// DecodeBlueFeeRecipient decodes the return data of feeRecipient.
func DecodeBlueFeeRecipient(data []byte) (*types.Address, error) {
	out, err := blueFeeRecipientFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueFeeRecipient: %w", err)
	}
	return out, nil
}

// EncodeBlueDomainSeparator returns the calldata for DOMAIN_SEPARATOR().
func EncodeBlueDomainSeparator() []byte {
	return blueDomainSeparatorFn.SelectorBytes()
}

// DecodeBlueDomainSeparator decodes the return data of DOMAIN_SEPARATOR.
func DecodeBlueDomainSeparator(data []byte) (*types.Hash, error) {
	out, err := blueDomainSeparatorFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueDomainSeparator: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeBlueIsIrmEnabled returns the calldata for isIrmEnabled(irm).
func EncodeBlueIsIrmEnabled(irm *types.Address) ([]byte, error) {
	data, err := blueIsIrmEnabledFn.EncodeCall(irm)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueIsIrmEnabled: %w", err)
	}
	return data, nil
}

// DecodeBlueIsIrmEnabled decodes the return data of isIrmEnabled.
func DecodeBlueIsIrmEnabled(data []byte) (bool, error) {
	out, err := blueIsIrmEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeBlueIsIrmEnabled: %w", err)
	}
	return out, nil
}

// EncodeBlueIsLltvEnabled returns the calldata for isLltvEnabled(lltv).
func EncodeBlueIsLltvEnabled(lltv *big.Int) ([]byte, error) {
	data, err := blueIsLltvEnabledFn.EncodeCall(lltv)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueIsLltvEnabled: %w", err)
	}
	return data, nil
}

// DecodeBlueIsLltvEnabled decodes the return data of isLltvEnabled.
func DecodeBlueIsLltvEnabled(data []byte) (bool, error) {
	out, err := blueIsLltvEnabledFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeBlueIsLltvEnabled: %w", err)
	}
	return out, nil
}

// EncodeBlueIsAuthorized returns the calldata for isAuthorized(authorizer, authorized).
func EncodeBlueIsAuthorized(authorizer, authorized *types.Address) ([]byte, error) {
	data, err := blueIsAuthorizedFn.EncodeCall(authorizer, authorized)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueIsAuthorized: %w", err)
	}
	return data, nil
}

// DecodeBlueIsAuthorized decodes the return data of isAuthorized.
func DecodeBlueIsAuthorized(data []byte) (bool, error) {
	out, err := blueIsAuthorizedFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("morpho: decodeBlueIsAuthorized: %w", err)
	}
	return out, nil
}

// EncodeBlueNonce returns the calldata for nonce(authorizer).
func EncodeBlueNonce(authorizer *types.Address) ([]byte, error) {
	data, err := blueNonceFn.EncodeCall(authorizer)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueNonce: %w", err)
	}
	return data, nil
}

// DecodeBlueNonce decodes the return data of nonce.
func DecodeBlueNonce(data []byte) (*big.Int, error) {
	out, err := blueNonceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueNonce: %w", err)
	}
	return out, nil
}

// EncodeBlueMarket returns the calldata for market(id).
func EncodeBlueMarket(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeBlueMarket: id is nil")
	}
	data, err := blueMarketFn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueMarket: %w", err)
	}
	return data, nil
}

// DecodeBlueMarket decodes the return data of market into a Market.
func DecodeBlueMarket(data []byte) (*Market, error) {
	vals, err := blueMarketFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: %w", err)
	}
	totalSupplyAssets, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: unexpected decoded type for totalSupplyAssets: %T", vals[0])
	}
	totalSupplyShares, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: unexpected decoded type for totalSupplyShares: %T", vals[1])
	}
	totalBorrowAssets, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: unexpected decoded type for totalBorrowAssets: %T", vals[2])
	}
	totalBorrowShares, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: unexpected decoded type for totalBorrowShares: %T", vals[3])
	}
	lastUpdate, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: unexpected decoded type for lastUpdate: %T", vals[4])
	}
	fee, ok := vals[5].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueMarket: unexpected decoded type for fee: %T", vals[5])
	}
	return NewMarket(totalSupplyAssets, totalSupplyShares, totalBorrowAssets, totalBorrowShares, lastUpdate, fee), nil
}

// EncodeBluePosition returns the calldata for position(id, user).
func EncodeBluePosition(id *types.Hash, user *types.Address) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeBluePosition: id is nil")
	}
	data, err := bluePositionFn.EncodeCall(id.Bytes(), user)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBluePosition: %w", err)
	}
	return data, nil
}

// DecodeBluePosition decodes the return data of position into a Position.
func DecodeBluePosition(data []byte) (*Position, error) {
	vals, err := bluePositionFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBluePosition: %w", err)
	}
	fields := make([]*big.Int, 3)
	for i := range fields {
		v, ok := vals[i].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("morpho: decodeBluePosition: unexpected decoded type for position field %d: %T", i, vals[i])
		}
		fields[i] = v
	}
	return NewPosition(fields[0], fields[1], fields[2]), nil
}

// EncodeBlueIDToMarketParams returns the calldata for idToMarketParams(id).
func EncodeBlueIDToMarketParams(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeBlueIDToMarketParams: id is nil")
	}
	data, err := blueIDToMarketParamsFn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueIDToMarketParams: %w", err)
	}
	return data, nil
}

// DecodeBlueIDToMarketParams decodes the return data of idToMarketParams, all zero for a market that was never created.
func DecodeBlueIDToMarketParams(data []byte) (*MarketParams, error) {
	vals, err := blueIDToMarketParamsFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueIDToMarketParams: %w", err)
	}
	addrs := make([]*types.Address, 4)
	for i := range addrs {
		v, ok := vals[i].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("morpho: decodeBlueIDToMarketParams: unexpected decoded type for field %d: %T", i, vals[i])
		}
		addrs[i] = v
	}
	lltv, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueIDToMarketParams: unexpected decoded type for lltv: %T", vals[4])
	}
	return NewMarketParams(addrs[0], addrs[1], addrs[2], addrs[3], lltv), nil
}

// EncodeBlueSupply returns the calldata for supply(marketParams, assets, shares, onBehalf, "") without a callback.
func EncodeBlueSupply(params *MarketParams, assets, shares *big.Int, onBehalf *types.Address) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueSupply: %w", err)
	}
	data, err := blueSupplyFn.EncodeCall(mp, assets, shares, onBehalf, []byte{})
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueSupply: %w", err)
	}
	return data, nil
}

// EncodeBlueWithdraw returns the calldata for withdraw(marketParams, assets, shares, onBehalf, receiver).
func EncodeBlueWithdraw(params *MarketParams, assets, shares *big.Int, onBehalf, receiver *types.Address) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueWithdraw: %w", err)
	}
	data, err := blueWithdrawFn.EncodeCall(mp, assets, shares, onBehalf, receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueWithdraw: %w", err)
	}
	return data, nil
}

// EncodeBlueBorrow returns the calldata for borrow(marketParams, assets, shares, onBehalf, receiver).
func EncodeBlueBorrow(params *MarketParams, assets, shares *big.Int, onBehalf, receiver *types.Address) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBorrow: %w", err)
	}
	data, err := blueBorrowFn.EncodeCall(mp, assets, shares, onBehalf, receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueBorrow: %w", err)
	}
	return data, nil
}

// EncodeBlueRepay returns the calldata for repay(marketParams, assets, shares, onBehalf, "") without a callback.
func EncodeBlueRepay(params *MarketParams, assets, shares *big.Int, onBehalf *types.Address) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueRepay: %w", err)
	}
	data, err := blueRepayFn.EncodeCall(mp, assets, shares, onBehalf, []byte{})
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueRepay: %w", err)
	}
	return data, nil
}

// DecodeBlueAssetsShares decodes the (assets, shares) return data of supply, withdraw, borrow and repay.
func DecodeBlueAssetsShares(data []byte) (*AssetsShares, error) {
	vals, err := blueSupplyFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeBlueAssetsShares: %w", err)
	}
	assets, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueAssetsShares: unexpected decoded type for assets: %T", vals[0])
	}
	shares, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("morpho: decodeBlueAssetsShares: unexpected decoded type for shares: %T", vals[1])
	}
	return NewAssetsShares(assets, shares), nil
}

// EncodeBlueSupplyCollateral returns the calldata for supplyCollateral(marketParams, assets, onBehalf, "") without a callback.
func EncodeBlueSupplyCollateral(params *MarketParams, assets *big.Int, onBehalf *types.Address) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueSupplyCollateral: %w", err)
	}
	data, err := blueSupplyCollateralFn.EncodeCall(mp, assets, onBehalf, []byte{})
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueSupplyCollateral: %w", err)
	}
	return data, nil
}

// EncodeBlueWithdrawCollateral returns the calldata for withdrawCollateral(marketParams, assets, onBehalf, receiver).
func EncodeBlueWithdrawCollateral(params *MarketParams, assets *big.Int, onBehalf, receiver *types.Address) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueWithdrawCollateral: %w", err)
	}
	data, err := blueWithdrawCollateralFn.EncodeCall(mp, assets, onBehalf, receiver)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueWithdrawCollateral: %w", err)
	}
	return data, nil
}

// EncodeBlueSetAuthorization returns the calldata for setAuthorization(authorized, newIsAuthorized).
func EncodeBlueSetAuthorization(authorized *types.Address, newIsAuthorized bool) ([]byte, error) {
	data, err := blueSetAuthorizationFn.EncodeCall(authorized, newIsAuthorized)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueSetAuthorization: %w", err)
	}
	return data, nil
}

// EncodeBlueSetAuthorizationWithSig returns the calldata for setAuthorizationWithSig(authorization, signature), with v as 27 or 28.
func EncodeBlueSetAuthorizationWithSig(authorization *Authorization, sig *types.Signature) ([]byte, error) {
	if authorization == nil {
		return nil, errors.New("morpho: encodeBlueSetAuthorizationWithSig: authorization is nil")
	}
	if sig == nil || sig.IsZero() {
		return nil, errors.New("morpho: encodeBlueSetAuthorizationWithSig: signature is nil or empty")
	}
	r, s := sig.RBytes(), sig.SBytes()
	data, err := blueSetAuthorizationWithSigFn.EncodeCall(
		[]any{authorization.Authorizer, authorization.Authorized, authorization.IsAuthorized, authorization.Nonce, authorization.Deadline},
		[]any{sig.LegacyVByte(), r[:], s[:]},
	)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueSetAuthorizationWithSig: %w", err)
	}
	return data, nil
}

// EncodeBlueAccrueInterest returns the calldata for accrueInterest(marketParams).
func EncodeBlueAccrueInterest(params *MarketParams) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueAccrueInterest: %w", err)
	}
	data, err := blueAccrueInterestFn.EncodeCall(mp)
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeBlueAccrueInterest: %w", err)
	}
	return data, nil
}

// EncodeIrmBorrowRateView returns the calldata for an IRM's borrowRateView(marketParams, market).
func EncodeIrmBorrowRateView(params *MarketParams, market *Market) ([]byte, error) {
	mp, err := params.Value()
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeIrmBorrowRateView: %w", err)
	}
	if market == nil {
		return nil, errors.New("morpho: encodeIrmBorrowRateView: market is nil")
	}
	data, err := irmBorrowRateViewFn.EncodeCall(mp, []any{market.TotalSupplyAssets, market.TotalSupplyShares, market.TotalBorrowAssets, market.TotalBorrowShares, market.LastUpdate, market.Fee})
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeIrmBorrowRateView: %w", err)
	}
	return data, nil
}

// DecodeIrmBorrowRateView decodes the return data of borrowRateView: the borrow rate per second, in WAD.
func DecodeIrmBorrowRateView(data []byte) (*big.Int, error) {
	out, err := irmBorrowRateViewFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeIrmBorrowRateView: %w", err)
	}
	return out, nil
}

// EncodeIrmRateAtTarget returns the calldata for AdaptiveCurveIrm's rateAtTarget(id).
func EncodeIrmRateAtTarget(id *types.Hash) ([]byte, error) {
	if id == nil {
		return nil, errors.New("morpho: encodeIrmRateAtTarget: id is nil")
	}
	data, err := irmRateAtTargetFn.EncodeCall(id.Bytes())
	if err != nil {
		return nil, fmt.Errorf("morpho: encodeIrmRateAtTarget: %w", err)
	}
	return data, nil
}

// DecodeIrmRateAtTarget decodes the return data of rateAtTarget: the rate per second at target utilization, in WAD.
func DecodeIrmRateAtTarget(data []byte) (*big.Int, error) {
	out, err := irmRateAtTargetFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeIrmRateAtTarget: %w", err)
	}
	return out, nil
}

// EncodeOraclePrice returns the calldata for an oracle's price().
func EncodeOraclePrice() []byte {
	return oraclePriceFn.SelectorBytes()
}

// DecodeOraclePrice decodes the return data of price: one collateral unit in loan units, scaled by 1e36.
func DecodeOraclePrice(data []byte) (*big.Int, error) {
	out, err := oraclePriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("morpho: decodeOraclePrice: %w", err)
	}
	return out, nil
}
