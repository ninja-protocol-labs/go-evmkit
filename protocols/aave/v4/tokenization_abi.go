package v4

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// Function signatures from ITokenizationSpoke beyond ERC-4626 and ERC-2612.
var (
	tokenizationHubFn          = abi.NewFunction("hub", nil, abi.NewTypes(abi.Address))
	tokenizationAssetIDFn      = abi.NewFunction("assetId", nil, abi.NewTypes(abi.Uint256))
	permitNonceNamespaceFn     = abi.NewFunction("PERMIT_NONCE_NAMESPACE", nil, abi.NewTypes(abi.Uint192))
	permitTypehashFn           = abi.NewFunction("PERMIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	depositTypehashFn          = abi.NewFunction("DEPOSIT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	mintTypehashFn             = abi.NewFunction("MINT_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	redeemTypehashFn           = abi.NewFunction("REDEEM_TYPEHASH", nil, abi.NewTypes(abi.Bytes32))
	usePermitNonceFn           = abi.NewFunction("usePermitNonce", nil, abi.NewTypes(abi.Uint256))
	renounceAllowanceFn        = abi.NewFunction("renounceAllowance", abi.NewTypes(abi.Address), nil)
	depositWithPermitFn        = abi.NewFunction("depositWithPermit", abi.NewTypes(abi.Uint256, abi.Address, abi.Uint256, abi.Uint8, abi.Bytes32, abi.Bytes32), abi.NewTypes(abi.Uint256))
	tokenizedDepositWithSigFn  = abi.NewFunction("depositWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256))
	tokenizedMintWithSigFn     = abi.NewFunction("mintWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256))
	tokenizedWithdrawWithSigFn = abi.NewFunction("withdrawWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256))
	tokenizedRedeemWithSigFn   = abi.NewFunction("redeemWithSig", abi.NewTypes(abi.Tuple(abi.Address, abi.Uint256, abi.Address, abi.Uint256, abi.Uint256), abi.Bytes), abi.NewTypes(abi.Uint256))
)

// Events from ITokenizationSpoke beyond ERC-4626 and ERC-20.
var (
	setTokenizationSpokeImmutablesEvent = abi.NewEvent("SetTokenizationSpokeImmutables", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256, Indexed: true},
	}, false)
)

// EncodeTokenizationHub returns the calldata for hub().
func EncodeTokenizationHub() []byte {
	return tokenizationHubFn.SelectorBytes()
}

// DecodeTokenizationHub decodes the Hub address hub returns.
func DecodeTokenizationHub(data []byte) (*types.Address, error) {
	out, err := tokenizationHubFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTokenizationHub: %w", err)
	}
	return out, nil
}

// EncodeTokenizationAssetID returns the calldata for assetId().
func EncodeTokenizationAssetID() []byte {
	return tokenizationAssetIDFn.SelectorBytes()
}

// DecodeTokenizationAssetID decodes the Hub asset id assetId returns.
func DecodeTokenizationAssetID(data []byte) (*big.Int, error) {
	out, err := tokenizationAssetIDFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTokenizationAssetID: %w", err)
	}
	return out, nil
}

// EncodePermitNonceNamespace returns the calldata for PERMIT_NONCE_NAMESPACE().
func EncodePermitNonceNamespace() []byte {
	return permitNonceNamespaceFn.SelectorBytes()
}

// DecodePermitNonceNamespace decodes the nonce key PERMIT_NONCE_NAMESPACE returns.
func DecodePermitNonceNamespace(data []byte) (*big.Int, error) {
	out, err := permitNonceNamespaceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodePermitNonceNamespace: %w", err)
	}
	return out, nil
}

// EncodePermitTypehash returns the calldata for PERMIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodePermitTypehash() []byte {
	return permitTypehashFn.SelectorBytes()
}

// EncodeDepositTypehash returns the calldata for DEPOSIT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeDepositTypehash() []byte {
	return depositTypehashFn.SelectorBytes()
}

// EncodeMintTypehash returns the calldata for MINT_TYPEHASH(), decoded by DecodeTypehash.
func EncodeMintTypehash() []byte {
	return mintTypehashFn.SelectorBytes()
}

// EncodeRedeemTypehash returns the calldata for REDEEM_TYPEHASH(), decoded by DecodeTypehash.
func EncodeRedeemTypehash() []byte {
	return redeemTypehashFn.SelectorBytes()
}

// EncodeUsePermitNonce returns the calldata for usePermitNonce().
func EncodeUsePermitNonce() []byte {
	return usePermitNonceFn.SelectorBytes()
}

// EncodeRenounceAllowance returns the calldata for renounceAllowance(owner).
func EncodeRenounceAllowance(owner *types.Address) ([]byte, error) {
	data, err := renounceAllowanceFn.EncodeCall(owner)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeRenounceAllowance: %w", err)
	}
	return data, nil
}

// EncodeDepositWithPermit returns the calldata for depositWithPermit(assets, receiver, deadline, v, r, s) from the asset permit signature sig.
func EncodeDepositWithPermit(assets *big.Int, receiver *types.Address, deadline *big.Int, sig *types.Signature) ([]byte, error) {
	if sig == nil || sig.IsZero() {
		return nil, fmt.Errorf("aavev4: encodeDepositWithPermit: signature is nil or empty")
	}

	r, s := sig.RBytes(), sig.SBytes()
	data, err := depositWithPermitFn.EncodeCall(assets, receiver, deadline, sig.LegacyVByte(), r[:], s[:])
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeDepositWithPermit: %w", err)
	}
	return data, nil
}

// DecodeDepositWithPermit decodes the shares depositWithPermit mints.
func DecodeDepositWithPermit(data []byte) (*big.Int, error) {
	out, err := depositWithPermitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeDepositWithPermit: %w", err)
	}
	return out, nil
}

// EncodeTokenizedDepositWithSig returns the calldata for depositWithSig(params, signature).
func EncodeTokenizedDepositWithSig(params *TokenizedDepositIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedDepositWithSig: params are nil")
	}

	data, err := tokenizedDepositWithSigFn.EncodeCall([]any{params.Depositor, params.Assets, params.Receiver, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedDepositWithSig: %w", err)
	}
	return data, nil
}

// DecodeTokenizedDepositWithSig decodes the shares depositWithSig mints.
func DecodeTokenizedDepositWithSig(data []byte) (*big.Int, error) {
	out, err := tokenizedDepositWithSigFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTokenizedDepositWithSig: %w", err)
	}
	return out, nil
}

// EncodeTokenizedMintWithSig returns the calldata for mintWithSig(params, signature).
func EncodeTokenizedMintWithSig(params *TokenizedMintIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedMintWithSig: params are nil")
	}

	data, err := tokenizedMintWithSigFn.EncodeCall([]any{params.Depositor, params.Shares, params.Receiver, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedMintWithSig: %w", err)
	}
	return data, nil
}

// DecodeTokenizedMintWithSig decodes the assets mintWithSig pulls.
func DecodeTokenizedMintWithSig(data []byte) (*big.Int, error) {
	out, err := tokenizedMintWithSigFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTokenizedMintWithSig: %w", err)
	}
	return out, nil
}

// EncodeTokenizedWithdrawWithSig returns the calldata for withdrawWithSig(params, signature) on a TokenizationSpoke.
func EncodeTokenizedWithdrawWithSig(params *TokenizedWithdrawIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedWithdrawWithSig: params are nil")
	}

	data, err := tokenizedWithdrawWithSigFn.EncodeCall([]any{params.Owner, params.Assets, params.Receiver, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedWithdrawWithSig: %w", err)
	}
	return data, nil
}

// DecodeTokenizedWithdrawWithSig decodes the shares withdrawWithSig burns.
func DecodeTokenizedWithdrawWithSig(data []byte) (*big.Int, error) {
	out, err := tokenizedWithdrawWithSigFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTokenizedWithdrawWithSig: %w", err)
	}
	return out, nil
}

// EncodeTokenizedRedeemWithSig returns the calldata for redeemWithSig(params, signature).
func EncodeTokenizedRedeemWithSig(params *TokenizedRedeemIntent, signature []byte) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedRedeemWithSig: params are nil")
	}

	data, err := tokenizedRedeemWithSigFn.EncodeCall([]any{params.Owner, params.Shares, params.Receiver, params.Nonce, params.Deadline}, signature)
	if err != nil {
		return nil, fmt.Errorf("aavev4: encodeTokenizedRedeemWithSig: %w", err)
	}
	return data, nil
}

// DecodeTokenizedRedeemWithSig decodes the assets redeemWithSig pays out.
func DecodeTokenizedRedeemWithSig(data []byte) (*big.Int, error) {
	out, err := tokenizedRedeemWithSigFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("aavev4: decodeTokenizedRedeemWithSig: %w", err)
	}
	return out, nil
}
