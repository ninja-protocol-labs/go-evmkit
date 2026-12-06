package ethregistrar

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the deployed ETHRegistrar reports through supportsInterface.
var (
	IETHRegistrarID            = [4]byte{0xc1, 0x40, 0x1b, 0x80}
	IETHRenewerID              = [4]byte{0x37, 0xe6, 0xa5, 0x67}
	IRentPriceOracleProviderID = [4]byte{0x7b, 0x39, 0xba, 0x16}
)

var (
	renewDataT = abi.Tuple(abi.String, abi.Uint64, abi.Bytes32)

	commitFn                  = abi.NewFunction("commit", abi.NewTypes(abi.Bytes32), nil)
	registerFn                = abi.NewFunction("register", abi.NewTypes(abi.String, abi.Address, abi.Bytes32, abi.Address, abi.Address, abi.Uint64, abi.Address, abi.Bytes32), abi.NewTypes(abi.Uint256))
	renewFn                   = abi.NewFunction("renew", abi.NewTypes(renewDataT, abi.Address), nil)
	renewBatchFn              = abi.NewFunction("renewBatch", abi.NewTypes(abi.Slice(renewDataT), abi.Address), nil)
	commitmentAtFn            = abi.NewFunction("commitmentAt", abi.NewTypes(abi.Bytes32), abi.NewTypes(abi.Uint64))
	getRegisterPriceFn        = abi.NewFunction("getRegisterPrice", abi.NewTypes(abi.String, abi.Uint64, abi.Address), abi.NewTypes(abi.Uint256, abi.Uint256))
	getRenewPriceFn           = abi.NewFunction("getRenewPrice", abi.NewTypes(abi.String, abi.Uint64, abi.Address), abi.NewTypes(abi.Uint256))
	isAvailableFn             = abi.NewFunction("isAvailable", abi.NewTypes(abi.String), abi.NewTypes(abi.Bool))
	isRenewableFn             = abi.NewFunction("isRenewable", abi.NewTypes(abi.String), abi.NewTypes(abi.Bool))
	getRemainingGracePeriodFn = abi.NewFunction("getRemainingGracePeriod", abi.NewTypes(abi.String), abi.NewTypes(abi.Uint64))
	makeCommitmentFn          = abi.NewFunction("makeCommitment", abi.NewTypes(abi.String, abi.Address, abi.Bytes32, abi.Address, abi.Address, abi.Uint64, abi.Bytes32), abi.NewTypes(abi.Bytes32))
	gracePeriodFn             = abi.NewFunction("GRACE_PERIOD", nil, abi.NewTypes(abi.Uint64))
	minCommitmentAgeFn        = abi.NewFunction("MIN_COMMITMENT_AGE", nil, abi.NewTypes(abi.Uint64))
	maxCommitmentAgeFn        = abi.NewFunction("MAX_COMMITMENT_AGE", nil, abi.NewTypes(abi.Uint64))
	minRegisterDurationFn     = abi.NewFunction("MIN_REGISTER_DURATION", nil, abi.NewTypes(abi.Uint64))
	minRenewDurationFn        = abi.NewFunction("MIN_RENEW_DURATION", nil, abi.NewTypes(abi.Uint64))
	ethRegistryFn             = abi.NewFunction("ETH_REGISTRY", nil, abi.NewTypes(abi.Address))
	beneficiaryFn             = abi.NewFunction("BENEFICIARY", nil, abi.NewTypes(abi.Address))
	rentPriceOracleFn         = abi.NewFunction("rentPriceOracle", nil, abi.NewTypes(abi.Address))
	ownerFn                   = abi.NewFunction("owner", nil, abi.NewTypes(abi.Address))

	errUnexpiredCommitmentExists = abi.NewError("UnexpiredCommitmentExists", abi.NewTypes(abi.Bytes32))
	errCommitmentTooNew          = abi.NewError("CommitmentTooNew", abi.NewTypes(abi.Bytes32, abi.Uint64, abi.Uint64))
	errCommitmentTooOld          = abi.NewError("CommitmentTooOld", abi.NewTypes(abi.Bytes32, abi.Uint64, abi.Uint64))
	errNameNotAvailable          = abi.NewError("NameNotAvailable", abi.NewTypes(abi.String))
	errDurationTooShort          = abi.NewError("DurationTooShort", abi.NewTypes(abi.Uint64, abi.Uint64))
	errNameNotRenewable          = abi.NewError("NameNotRenewable", abi.NewTypes(abi.String))
	errInvalidOwner              = abi.NewError("InvalidOwner", nil)
	errNotValid                  = abi.NewError("NotValid", abi.NewTypes(abi.String))
	errPaymentTokenNotSupported  = abi.NewError("PaymentTokenNotSupported", abi.NewTypes(abi.Address))
	errSafeERC20FailedOperation  = abi.NewError("SafeERC20FailedOperation", abi.NewTypes(abi.Address))
)

var (
	ErrUnexpiredCommitmentExists = errors.New("unexpired commitment exists")
	ErrCommitmentTooNew          = errors.New("commitment too new")
	ErrCommitmentTooOld          = errors.New("commitment too old")
	ErrNameNotAvailable          = errors.New("name not available")
	ErrDurationTooShort          = errors.New("duration too short")
	ErrNameNotRenewable          = errors.New("name not renewable")
	ErrInvalidOwner              = errors.New("invalid owner")
	ErrNotValid                  = errors.New("label not valid")
	ErrPaymentTokenNotSupported  = errors.New("payment token not supported")
	ErrSafeERC20FailedOperation  = errors.New("payment token transfer failed")
	ErrUnknown                   = errors.New("unknown revert")
)

// NewSecret returns a random commitment secret.
func NewSecret() ([32]byte, error) {
	var secret [32]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return [32]byte{}, fmt.Errorf("ethregistrar: newSecret: %w", err)
	}
	return secret, nil
}

// ComputeCommitment computes makeCommitment offline: keccak256(abi.encode(label, owner, secret, subregistry, resolver, duration, referrer)).
func ComputeCommitment(r *Registration) (*types.Hash, error) {
	if err := r.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: computeCommitment: %w", err)
	}

	encoded, err := abi.Pack(makeCommitmentFn.Inputs, r.Label, r.Owner, r.Secret[:], r.Subregistry, r.Resolver, r.Duration, r.Referrer[:])
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: computeCommitment: %w", err)
	}

	return core.Keccak256(encoded), nil
}

// EncodeCommit returns the calldata for commit(commitment).
func EncodeCommit(commitment [32]byte) ([]byte, error) {
	calldata, err := commitFn.EncodeCall(commitment[:])
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeCommit: %w", err)
	}
	return calldata, nil
}

// EncodeRegister returns the calldata for register(label, owner, secret, subregistry, resolver, duration, paymentToken, referrer).
func EncodeRegister(r *Registration, paymentToken *types.Address) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeRegister: %w", err)
	}

	calldata, err := registerFn.EncodeCall(r.Label, r.Owner, r.Secret[:], r.Subregistry, r.Resolver, r.Duration, paymentToken, r.Referrer[:])
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeRegister: %w", err)
	}
	return calldata, nil
}

// DecodeRegister decodes register's token id.
func DecodeRegister(data []byte) (*big.Int, error) {
	v, err := registerFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: decodeRegister: %w", err)
	}
	return v, nil
}

// EncodeRenew returns the calldata for renew((label, duration, referrer), paymentToken).
func EncodeRenew(rd *RenewData, paymentToken *types.Address) ([]byte, error) {
	if rd == nil {
		return nil, errors.New("ethregistrar: encodeRenew: renew data is nil")
	}

	calldata, err := renewFn.EncodeCall([]any{rd.Label, rd.Duration, rd.Referrer[:]}, paymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeRenew: %w", err)
	}
	return calldata, nil
}

// EncodeRenewBatch returns the calldata for renewBatch(rds, paymentToken).
func EncodeRenewBatch(rds []*RenewData, paymentToken *types.Address) ([]byte, error) {
	items := make([]any, len(rds))
	for i, rd := range rds {
		if rd == nil {
			return nil, fmt.Errorf("ethregistrar: encodeRenewBatch: rds[%d] is nil", i)
		}
		items[i] = []any{rd.Label, rd.Duration, rd.Referrer[:]}
	}

	calldata, err := renewBatchFn.EncodeCall(items, paymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeRenewBatch: %w", err)
	}
	return calldata, nil
}

// EncodeCommitmentAt returns the calldata for commitmentAt(commitment).
func EncodeCommitmentAt(commitment [32]byte) ([]byte, error) {
	calldata, err := commitmentAtFn.EncodeCall(commitment[:])
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeCommitmentAt: %w", err)
	}
	return calldata, nil
}

// EncodeGetRegisterPrice returns the calldata for getRegisterPrice(label, duration, paymentToken).
func EncodeGetRegisterPrice(label string, duration uint64, paymentToken *types.Address) ([]byte, error) {
	calldata, err := getRegisterPriceFn.EncodeCall(label, duration, paymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeGetRegisterPrice: %w", err)
	}
	return calldata, nil
}

// DecodeGetRegisterPrice decodes getRegisterPrice's (base, premium).
func DecodeGetRegisterPrice(data []byte) (*RegisterPrice, error) {
	vals, err := getRegisterPriceFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: decodeGetRegisterPrice: %w", err)
	}
	base, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ethregistrar: decodeGetRegisterPrice: unexpected decoded type for base: %T", vals[0])
	}
	premium, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("ethregistrar: decodeGetRegisterPrice: unexpected decoded type for premium: %T", vals[1])
	}
	return NewRegisterPrice(base, premium), nil
}

// EncodeGetRenewPrice returns the calldata for getRenewPrice(label, duration, paymentToken).
func EncodeGetRenewPrice(label string, duration uint64, paymentToken *types.Address) ([]byte, error) {
	calldata, err := getRenewPriceFn.EncodeCall(label, duration, paymentToken)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeGetRenewPrice: %w", err)
	}
	return calldata, nil
}

// DecodeUint256 decodes the single uint256 getRenewPrice returns.
func DecodeUint256(data []byte) (*big.Int, error) {
	v, err := getRenewPriceFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: decodeUint256: %w", err)
	}
	return v, nil
}

// EncodeIsAvailable returns the calldata for isAvailable(label).
func EncodeIsAvailable(label string) ([]byte, error) {
	calldata, err := isAvailableFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeIsAvailable: %w", err)
	}
	return calldata, nil
}

// EncodeIsRenewable returns the calldata for isRenewable(label).
func EncodeIsRenewable(label string) ([]byte, error) {
	calldata, err := isRenewableFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeIsRenewable: %w", err)
	}
	return calldata, nil
}

// DecodeBool decodes the single bool isAvailable and isRenewable return.
func DecodeBool(data []byte) (bool, error) {
	v, err := isAvailableFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("ethregistrar: decodeBool: %w", err)
	}
	return v, nil
}

// EncodeGetRemainingGracePeriod returns the calldata for getRemainingGracePeriod(label).
func EncodeGetRemainingGracePeriod(label string) ([]byte, error) {
	calldata, err := getRemainingGracePeriodFn.EncodeCall(label)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeGetRemainingGracePeriod: %w", err)
	}
	return calldata, nil
}

// EncodeMakeCommitment returns the calldata for makeCommitment(label, owner, secret, subregistry, resolver, duration, referrer).
func EncodeMakeCommitment(r *Registration) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeMakeCommitment: %w", err)
	}

	calldata, err := makeCommitmentFn.EncodeCall(r.Label, r.Owner, r.Secret[:], r.Subregistry, r.Resolver, r.Duration, r.Referrer[:])
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: encodeMakeCommitment: %w", err)
	}
	return calldata, nil
}

// DecodeMakeCommitment decodes makeCommitment's bytes32.
func DecodeMakeCommitment(data []byte) (*types.Hash, error) {
	v, err := makeCommitmentFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: decodeMakeCommitment: %w", err)
	}
	return types.NewHashFromBytes(v), nil
}

// EncodeGracePeriod returns the calldata for GRACE_PERIOD().
func EncodeGracePeriod() []byte {
	return gracePeriodFn.SelectorBytes()
}

// EncodeMinCommitmentAge returns the calldata for MIN_COMMITMENT_AGE().
func EncodeMinCommitmentAge() []byte {
	return minCommitmentAgeFn.SelectorBytes()
}

// EncodeMaxCommitmentAge returns the calldata for MAX_COMMITMENT_AGE().
func EncodeMaxCommitmentAge() []byte {
	return maxCommitmentAgeFn.SelectorBytes()
}

// EncodeMinRegisterDuration returns the calldata for MIN_REGISTER_DURATION().
func EncodeMinRegisterDuration() []byte {
	return minRegisterDurationFn.SelectorBytes()
}

// EncodeMinRenewDuration returns the calldata for MIN_RENEW_DURATION().
func EncodeMinRenewDuration() []byte {
	return minRenewDurationFn.SelectorBytes()
}

// DecodeUint64 decodes the single uint64 of commitmentAt, getRemainingGracePeriod and the duration constants.
func DecodeUint64(data []byte) (uint64, error) {
	v, err := gracePeriodFn.DecodeSingleReturn[uint64](data)
	if err != nil {
		return 0, fmt.Errorf("ethregistrar: decodeUint64: %w", err)
	}
	return v, nil
}

// EncodeETHRegistry returns the calldata for ETH_REGISTRY().
func EncodeETHRegistry() []byte {
	return ethRegistryFn.SelectorBytes()
}

// EncodeBeneficiary returns the calldata for BENEFICIARY().
func EncodeBeneficiary() []byte {
	return beneficiaryFn.SelectorBytes()
}

// EncodeRentPriceOracle returns the calldata for rentPriceOracle().
func EncodeRentPriceOracle() []byte {
	return rentPriceOracleFn.SelectorBytes()
}

// EncodeOwner returns the calldata for owner().
func EncodeOwner() []byte {
	return ownerFn.SelectorBytes()
}

// DecodeAddress decodes the single address ETH_REGISTRY, BENEFICIARY, rentPriceOracle and owner return.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := ownerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("ethregistrar: decodeAddress: %w", err)
	}
	return v, nil
}

// DecodeError maps ETHRegistrar and rent price oracle revert data to its sentinel or typed error; Error(string) keeps its reason.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errUnexpiredCommitmentExists.Selector():
		return ErrUnexpiredCommitmentExists
	case errNameNotAvailable.Selector():
		return ErrNameNotAvailable
	case errNameNotRenewable.Selector():
		return ErrNameNotRenewable
	case errInvalidOwner.Selector():
		return ErrInvalidOwner
	case errNotValid.Selector():
		return ErrNotValid
	case errPaymentTokenNotSupported.Selector():
		return ErrPaymentTokenNotSupported
	case errSafeERC20FailedOperation.Selector():
		return ErrSafeERC20FailedOperation
	case errCommitmentTooNew.Selector():
		vals, err := errCommitmentTooNew.Decode(data)
		if err != nil {
			return ErrCommitmentTooNew
		}
		commitment, ok := vals[0].([]byte)
		if !ok || len(commitment) != 32 {
			return ErrCommitmentTooNew
		}
		validFrom, ok := vals[1].(uint64)
		if !ok {
			return ErrCommitmentTooNew
		}
		blockTimestamp, ok := vals[2].(uint64)
		if !ok {
			return ErrCommitmentTooNew
		}
		return NewCommitmentTooNewError([32]byte(commitment), validFrom, blockTimestamp)
	case errCommitmentTooOld.Selector():
		vals, err := errCommitmentTooOld.Decode(data)
		if err != nil {
			return ErrCommitmentTooOld
		}
		commitment, ok := vals[0].([]byte)
		if !ok || len(commitment) != 32 {
			return ErrCommitmentTooOld
		}
		validTo, ok := vals[1].(uint64)
		if !ok {
			return ErrCommitmentTooOld
		}
		blockTimestamp, ok := vals[2].(uint64)
		if !ok {
			return ErrCommitmentTooOld
		}
		return NewCommitmentTooOldError([32]byte(commitment), validTo, blockTimestamp)
	case errDurationTooShort.Selector():
		vals, err := errDurationTooShort.Decode(data)
		if err != nil {
			return ErrDurationTooShort
		}
		duration, ok := vals[0].(uint64)
		if !ok {
			return ErrDurationTooShort
		}
		minDuration, ok := vals[1].(uint64)
		if !ok {
			return ErrDurationTooShort
		}
		return NewDurationTooShortError(duration, minDuration)
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
	}
	return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
}

// MapRevertError maps a revert in err to DecodeError's result, or to erc20's sentinel when the payment token reverted, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}

	decoded := DecodeError(data)
	if errors.Is(decoded, ErrUnknown) {
		if mapped := erc20.MapRevertError(err); !errors.Is(mapped, erc20.ErrUnknown) {
			return mapped
		}
	}
	return fmt.Errorf("%w: %w", decoded, err)
}
