package staking

import (
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

// Sentinels for the staking precompile reverts, matched with errors.Is after MapRevertError.
var (
	ErrInternal               = errors.New("staking precompile internal error")
	ErrMethodNotSupported     = errors.New("method not supported")
	ErrInvalidInput           = errors.New("invalid input")
	ErrValidatorExists        = errors.New("validator already exists")
	ErrUnknownValidator       = errors.New("unknown validator")
	ErrUnknownDelegator       = errors.New("unknown delegator")
	ErrWithdrawalIDExists     = errors.New("withdrawal ID already in use")
	ErrUnknownWithdrawalID    = errors.New("unknown withdrawal ID")
	ErrWithdrawalNotReady     = errors.New("withdrawal epoch has not passed")
	ErrInsufficientStake      = errors.New("insufficient stake")
	ErrInvalidSecpPubkey      = errors.New("invalid secp256k1 public key")
	ErrInvalidBlsPubkey       = errors.New("invalid BLS public key")
	ErrInvalidSecpSignature   = errors.New("invalid secp256k1 signature")
	ErrInvalidBlsSignature    = errors.New("invalid BLS signature")
	ErrSecpVerificationFailed = errors.New("secp256k1 signature verification failed")
	ErrBlsVerificationFailed  = errors.New("BLS signature verification failed")
	ErrNotInValidatorSet      = errors.New("not in the validator set")
	ErrSolvency               = errors.New("staking precompile solvency error")
	ErrSnapshotInBoundary     = errors.New("snapshot called in the epoch boundary")
	ErrInvalidEpochChange     = errors.New("invalid epoch change")
	ErrRequiresAuthAddress    = errors.New("caller is not the validator auth address")
	ErrCommissionTooHigh      = errors.New("commission too high")
	ErrValueNonZero           = errors.New("value sent to a nonpayable method")
	ErrDelegationTooSmall     = errors.New("delegation below the dust threshold")
	ErrExternalRewardTooSmall = errors.New("external reward too small")
	ErrExternalRewardTooLarge = errors.New("external reward too large")
	ErrUnknown                = errors.New("unknown revert")
)

// revertReasons maps the precompile's revert data, a bare ASCII message rather than Error(string), to its sentinel.
var revertReasons = map[string]error{
	"internal error":                     ErrInternal,
	"method not supported":               ErrMethodNotSupported,
	"invalid input":                      ErrInvalidInput,
	"validator exists":                   ErrValidatorExists,
	"unknown validator":                  ErrUnknownValidator,
	"unknown delegator":                  ErrUnknownDelegator,
	"withdrawal id exists":               ErrWithdrawalIDExists,
	"unknown withdrawal id":              ErrUnknownWithdrawalID,
	"withdrawal not ready":               ErrWithdrawalNotReady,
	"insufficient stake":                 ErrInsufficientStake,
	"invalid secp pubkey":                ErrInvalidSecpPubkey,
	"invalid bls pubkey":                 ErrInvalidBlsPubkey,
	"invalid secp signature":             ErrInvalidSecpSignature,
	"invalid bls signature":              ErrInvalidBlsSignature,
	"secp signature verification failed": ErrSecpVerificationFailed,
	"bls signature verification failed":  ErrBlsVerificationFailed,
	"not in validator set":               ErrNotInValidatorSet,
	"solvency error":                     ErrSolvency,
	"called snapshot while in boundary":  ErrSnapshotInBoundary,
	"invalid epoch change":               ErrInvalidEpochChange,
	"requires auth address":              ErrRequiresAuthAddress,
	"commission too high":                ErrCommissionTooHigh,
	"value is nonzero":                   ErrValueNonZero,
	"delegation is too small":            ErrDelegationTooSmall,
	"external reward too small":          ErrExternalRewardTooSmall,
	"external reward too large":          ErrExternalRewardTooLarge,
}

// DecodeError maps the precompile's ASCII revert data to its sentinel, or wraps ErrUnknown with the truncated data.
func DecodeError(data []byte) error {
	if sentinel, ok := revertReasons[string(data)]; ok {
		return sentinel
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
}

// MapRevertError maps the revert data in an *rpc.ResponseError to its sentinel with DecodeError, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok {
		return err
	}

	data, hasData := rpcErr.RevertData()
	if !hasData {
		return err
	}

	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
