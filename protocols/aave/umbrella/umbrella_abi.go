package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

var slashingConfigTuple = abi.Tuple(abi.Address, abi.Address, abi.Uint256)

// Function signatures from IUmbrella's views, slashing, coverage and admin calls left out.
var (
	poolFn                     = abi.NewFunction("POOL", nil, abi.NewTypes(abi.Address))
	poolAddressesProviderFn    = abi.NewFunction("POOL_ADDRESSES_PROVIDER", nil, abi.NewTypes(abi.Address))
	slashedFundsRecipientFn    = abi.NewFunction("SLASHED_FUNDS_RECIPIENT", nil, abi.NewTypes(abi.Address))
	umbrellaStakeTokenImplFn   = abi.NewFunction("UMBRELLA_STAKE_TOKEN_IMPL", nil, abi.NewTypes(abi.Address))
	getStkTokensFn             = abi.NewFunction("getStkTokens", nil, abi.NewTypes(abi.Slice(abi.Address)))
	isUmbrellaStkTokenFn       = abi.NewFunction("isUmbrellaStkToken", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	getStakeTokenDataFn        = abi.NewFunction("getStakeTokenData", abi.NewTypes(abi.Address), abi.NewTypes(abi.Tuple(abi.Address, abi.Address)))
	latestUnderlyingAnswerFn   = abi.NewFunction("latestUnderlyingAnswer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Int256))
	getReserveSlashingConfigFn = abi.NewFunction("getReserveSlashingConfig", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(slashingConfigTuple))
	getReserveSlashingCfgsFn   = abi.NewFunction("getReserveSlashingConfigs", abi.NewTypes(abi.Address), abi.NewTypes(abi.Slice(slashingConfigTuple)))
	isReserveSlashableFn       = abi.NewFunction("isReserveSlashable", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool, abi.Uint256))
	getDeficitOffsetFn         = abi.NewFunction("getDeficitOffset", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	getPendingDeficitFn        = abi.NewFunction("getPendingDeficit", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	tokenForDeficitCoverageFn  = abi.NewFunction("tokenForDeficitCoverage", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
)

// EncodePool returns the calldata for POOL().
func EncodePool() []byte {
	return poolFn.SelectorBytes()
}

// DecodePool decodes the return data of POOL, the Aave V3 pool Umbrella covers.
func DecodePool(data []byte) (*types.Address, error) {
	out, err := poolFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodePool: %w", err)
	}
	return out, nil
}

// EncodePoolAddressesProvider returns the calldata for POOL_ADDRESSES_PROVIDER().
func EncodePoolAddressesProvider() []byte {
	return poolAddressesProviderFn.SelectorBytes()
}

// DecodePoolAddressesProvider decodes the return data of POOL_ADDRESSES_PROVIDER.
func DecodePoolAddressesProvider(data []byte) (*types.Address, error) {
	out, err := poolAddressesProviderFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodePoolAddressesProvider: %w", err)
	}
	return out, nil
}

// EncodeSlashedFundsRecipient returns the calldata for SLASHED_FUNDS_RECIPIENT().
func EncodeSlashedFundsRecipient() []byte {
	return slashedFundsRecipientFn.SelectorBytes()
}

// DecodeSlashedFundsRecipient decodes the return data of SLASHED_FUNDS_RECIPIENT, where slashed assets go.
func DecodeSlashedFundsRecipient(data []byte) (*types.Address, error) {
	out, err := slashedFundsRecipientFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeSlashedFundsRecipient: %w", err)
	}
	return out, nil
}

// EncodeUmbrellaStakeTokenImpl returns the calldata for UMBRELLA_STAKE_TOKEN_IMPL().
func EncodeUmbrellaStakeTokenImpl() []byte {
	return umbrellaStakeTokenImplFn.SelectorBytes()
}

// DecodeUmbrellaStakeTokenImpl decodes the return data of UMBRELLA_STAKE_TOKEN_IMPL, the implementation behind every stake token proxy.
func DecodeUmbrellaStakeTokenImpl(data []byte) (*types.Address, error) {
	out, err := umbrellaStakeTokenImplFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeUmbrellaStakeTokenImpl: %w", err)
	}
	return out, nil
}

// EncodeGetStkTokens returns the calldata for getStkTokens().
func EncodeGetStkTokens() []byte {
	return getStkTokensFn.SelectorBytes()
}

// DecodeGetStkTokens decodes the return data of getStkTokens, every stake token Umbrella created.
func DecodeGetStkTokens(data []byte) ([]types.Address, error) {
	elems, err := getStkTokensFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetStkTokens: %w", err)
	}
	out, err := decodeAddresses(elems)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetStkTokens: %w", err)
	}
	return out, nil
}

// EncodeIsUmbrellaStkToken returns the calldata for isUmbrellaStkToken(stakeToken).
func EncodeIsUmbrellaStkToken(stakeToken *types.Address) ([]byte, error) {
	data, err := isUmbrellaStkTokenFn.EncodeCall(stakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeIsUmbrellaStkToken: %w", err)
	}
	return data, nil
}

// DecodeIsUmbrellaStkToken decodes the return data of isUmbrellaStkToken.
func DecodeIsUmbrellaStkToken(data []byte) (bool, error) {
	out, err := isUmbrellaStkTokenFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("umbrella: decodeIsUmbrellaStkToken: %w", err)
	}
	return out, nil
}

// EncodeGetStakeTokenData returns the calldata for getStakeTokenData(stakeToken).
func EncodeGetStakeTokenData(stakeToken *types.Address) ([]byte, error) {
	data, err := getStakeTokenDataFn.EncodeCall(stakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetStakeTokenData: %w", err)
	}
	return data, nil
}

// DecodeGetStakeTokenData decodes the return data of getStakeTokenData into a StakeTokenData.
func DecodeGetStakeTokenData(data []byte) (*StakeTokenData, error) {
	vals, err := getStakeTokenDataFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetStakeTokenData: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("umbrella: decodeGetStakeTokenData: %d fields, not 2", len(vals))
	}
	underlyingOracle, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetStakeTokenData: unexpected decoded type for underlyingOracle: %T", vals[0])
	}
	reserve, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeGetStakeTokenData: unexpected decoded type for reserve: %T", vals[1])
	}
	return NewStakeTokenData(underlyingOracle, reserve), nil
}

// EncodeLatestUnderlyingAnswer returns the calldata for latestUnderlyingAnswer(stakeToken).
func EncodeLatestUnderlyingAnswer(stakeToken *types.Address) ([]byte, error) {
	data, err := latestUnderlyingAnswerFn.EncodeCall(stakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeLatestUnderlyingAnswer: %w", err)
	}
	return data, nil
}

// DecodeLatestUnderlyingAnswer decodes the return data of latestUnderlyingAnswer, the stake token asset's USD price with 8 decimals.
func DecodeLatestUnderlyingAnswer(data []byte) (*big.Int, error) {
	out, err := latestUnderlyingAnswerFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeLatestUnderlyingAnswer: %w", err)
	}
	return out, nil
}

// EncodeGetReserveSlashingConfig returns the calldata for getReserveSlashingConfig(reserve, stakeToken).
func EncodeGetReserveSlashingConfig(reserve, stakeToken *types.Address) ([]byte, error) {
	data, err := getReserveSlashingConfigFn.EncodeCall(reserve, stakeToken)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetReserveSlashingConfig: %w", err)
	}
	return data, nil
}

// DecodeGetReserveSlashingConfig decodes the return data of getReserveSlashingConfig into a SlashingConfig.
func DecodeGetReserveSlashingConfig(data []byte) (*SlashingConfig, error) {
	vals, err := getReserveSlashingConfigFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetReserveSlashingConfig: %w", err)
	}
	out, err := decodeSlashingConfig(vals)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetReserveSlashingConfig: %w", err)
	}
	return out, nil
}

// EncodeGetReserveSlashingConfigs returns the calldata for getReserveSlashingConfigs(reserve).
func EncodeGetReserveSlashingConfigs(reserve *types.Address) ([]byte, error) {
	data, err := getReserveSlashingCfgsFn.EncodeCall(reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetReserveSlashingConfigs: %w", err)
	}
	return data, nil
}

// DecodeGetReserveSlashingConfigs decodes the return data of getReserveSlashingConfigs, one SlashingConfig per stake token covering the reserve.
func DecodeGetReserveSlashingConfigs(data []byte) ([]SlashingConfig, error) {
	elems, err := getReserveSlashingCfgsFn.DecodeSingleReturn[[]any](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetReserveSlashingConfigs: %w", err)
	}
	out := make([]SlashingConfig, len(elems))
	for i, e := range elems {
		f, ok := e.([]any)
		if !ok {
			return nil, fmt.Errorf("umbrella: decodeGetReserveSlashingConfigs: configs[%d]: unexpected decoded type: %T", i, e)
		}
		cfg, err := decodeSlashingConfig(f)
		if err != nil {
			return nil, fmt.Errorf("umbrella: decodeGetReserveSlashingConfigs: configs[%d]: %w", i, err)
		}
		out[i] = *cfg
	}
	return out, nil
}

// EncodeIsReserveSlashable returns the calldata for isReserveSlashable(reserve).
func EncodeIsReserveSlashable(reserve *types.Address) ([]byte, error) {
	data, err := isReserveSlashableFn.EncodeCall(reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeIsReserveSlashable: %w", err)
	}
	return data, nil
}

// DecodeIsReserveSlashable decodes the return data of isReserveSlashable into a ReserveSlashable.
func DecodeIsReserveSlashable(data []byte) (*ReserveSlashable, error) {
	vals, err := isReserveSlashableFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeIsReserveSlashable: %w", err)
	}
	if len(vals) != 2 {
		return nil, fmt.Errorf("umbrella: decodeIsReserveSlashable: %d return values, not 2", len(vals))
	}
	flag, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeIsReserveSlashable: unexpected decoded type for flag: %T", vals[0])
	}
	amount, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("umbrella: decodeIsReserveSlashable: unexpected decoded type for amount: %T", vals[1])
	}
	return NewReserveSlashable(flag, amount), nil
}

// EncodeGetDeficitOffset returns the calldata for getDeficitOffset(reserve).
func EncodeGetDeficitOffset(reserve *types.Address) ([]byte, error) {
	data, err := getDeficitOffsetFn.EncodeCall(reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetDeficitOffset: %w", err)
	}
	return data, nil
}

// DecodeGetDeficitOffset decodes the return data of getDeficitOffset, the reserve deficit stake tokens never cover.
func DecodeGetDeficitOffset(data []byte) (*big.Int, error) {
	out, err := getDeficitOffsetFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetDeficitOffset: %w", err)
	}
	return out, nil
}

// EncodeGetPendingDeficit returns the calldata for getPendingDeficit(reserve).
func EncodeGetPendingDeficit(reserve *types.Address) ([]byte, error) {
	data, err := getPendingDeficitFn.EncodeCall(reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeGetPendingDeficit: %w", err)
	}
	return data, nil
}

// DecodeGetPendingDeficit decodes the return data of getPendingDeficit, slashed funds not yet used to cover the deficit.
func DecodeGetPendingDeficit(data []byte) (*big.Int, error) {
	out, err := getPendingDeficitFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeGetPendingDeficit: %w", err)
	}
	return out, nil
}

// EncodeTokenForDeficitCoverage returns the calldata for tokenForDeficitCoverage(reserve).
func EncodeTokenForDeficitCoverage(reserve *types.Address) ([]byte, error) {
	data, err := tokenForDeficitCoverageFn.EncodeCall(reserve)
	if err != nil {
		return nil, fmt.Errorf("umbrella: encodeTokenForDeficitCoverage: %w", err)
	}
	return data, nil
}

// DecodeTokenForDeficitCoverage decodes the return data of tokenForDeficitCoverage, the token that covers the reserve's deficit.
func DecodeTokenForDeficitCoverage(data []byte) (*types.Address, error) {
	out, err := tokenForDeficitCoverageFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("umbrella: decodeTokenForDeficitCoverage: %w", err)
	}
	return out, nil
}

func decodeSlashingConfig(vals []any) (*SlashingConfig, error) {
	if len(vals) != 3 {
		return nil, fmt.Errorf("%d fields, not 3", len(vals))
	}
	stakeToken, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for umbrellaStake: %T", vals[0])
	}
	oracle, ok := vals[1].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for umbrellaStakeUnderlyingOracle: %T", vals[1])
	}
	liquidationFee, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("unexpected decoded type for liquidationFee: %T", vals[2])
	}
	return NewSlashingConfig(stakeToken, oracle, liquidationFee), nil
}
