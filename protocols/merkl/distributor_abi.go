package merkl

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

// Function signatures from Distributor that a reward claimer calls.
var (
	treeFn               = abi.NewFunction("tree", nil, abi.NewTypes(abi.Bytes32, abi.Bytes32))
	lastTreeFn           = abi.NewFunction("lastTree", nil, abi.NewTypes(abi.Bytes32, abi.Bytes32))
	getMerkleRootFn      = abi.NewFunction("getMerkleRoot", nil, abi.NewTypes(abi.Bytes32))
	getEpochDurationFn   = abi.NewFunction("getEpochDuration", nil, abi.NewTypes(abi.Uint32))
	endOfDisputePeriodFn = abi.NewFunction("endOfDisputePeriod", nil, abi.NewTypes(abi.Uint48))
	disputePeriodFn      = abi.NewFunction("disputePeriod", nil, abi.NewTypes(abi.Uint48))
	disputerFn           = abi.NewFunction("disputer", nil, abi.NewTypes(abi.Address))
	claimedFn            = abi.NewFunction("claimed", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint208, abi.Uint48, abi.Bytes32))
	operatorsFn          = abi.NewFunction("operators", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	mainOperatorsFn      = abi.NewFunction("mainOperators", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Uint256))
	claimRecipientFn     = abi.NewFunction("claimRecipient", abi.NewTypes(abi.Address, abi.Address), abi.NewTypes(abi.Address))
	claimFn              = abi.NewFunction("claim", abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Slice(abi.Uint256), abi.Slice(abi.Slice(abi.Bytes32))), nil)
	claimWithRecipientFn = abi.NewFunction("claimWithRecipient", abi.NewTypes(abi.Slice(abi.Address), abi.Slice(abi.Address), abi.Slice(abi.Uint256), abi.Slice(abi.Slice(abi.Bytes32)), abi.Slice(abi.Address), abi.Slice(abi.Bytes)), nil)
	toggleOperatorFn     = abi.NewFunction("toggleOperator", abi.NewTypes(abi.Address, abi.Address), nil)
	setClaimRecipientFn  = abi.NewFunction("setClaimRecipient", abi.NewTypes(abi.Address, abi.Address), nil)
)

// Events from Distributor that a reward claimer sees.
var (
	claimedEvent = abi.NewEvent("Claimed", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Uint256},
	}, false)
	claimRecipientUpdatedEvent = abi.NewEvent("ClaimRecipientUpdated", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
	}, false)
	operatorToggledEvent = abi.NewEvent("OperatorToggled", []abi.EventParam{
		{Type: abi.Address, Indexed: true},
		{Type: abi.Address, Indexed: true},
		{Type: abi.Bool},
	}, false)
	treeUpdatedEvent = abi.NewEvent("TreeUpdated", []abi.EventParam{
		{Type: abi.Bytes32},
		{Type: abi.Bytes32},
		{Type: abi.Uint48},
	}, false)
)

// Sentinels for the Errors.sol custom errors Distributor reverts with, and the OpenZeppelin 4.9 revert strings of its claim path.
var (
	ErrInvalidDispute           = errors.New("invalid dispute")
	ErrInvalidLengths           = errors.New("invalid lengths")
	ErrInvalidProof             = errors.New("invalid proof")
	ErrInvalidUninitializedRoot = errors.New("invalid uninitialized root")
	ErrInvalidReturnMessage     = errors.New("invalid return message")
	ErrNoDispute                = errors.New("no dispute")
	ErrNotGovernor              = errors.New("not governor")
	ErrNotGovernorOrGuardian    = errors.New("not governor or guardian")
	ErrNotTrusted               = errors.New("not trusted")
	ErrNotUpgradeable           = errors.New("not upgradeable")
	ErrNotWhitelisted           = errors.New("not whitelisted")
	ErrUnresolvedDispute        = errors.New("unresolved dispute")
	ErrZeroAddress              = errors.New("zero address")
	ErrReentrantCall            = errors.New("reentrant call")
	ErrAmountAboveUint208       = errors.New("amount above uint208")
	ErrTransferFailed           = errors.New("transfer failed")
	ErrUnknown                  = errors.New("unknown revert")
)

// revertErrors maps the Errors.sol selectors that Distributor and UUPSHelper can revert with.
var revertErrors = map[abi.Selector]error{
	abi.NewError("InvalidDispute", nil).Selector():           ErrInvalidDispute,
	abi.NewError("InvalidLengths", nil).Selector():           ErrInvalidLengths,
	abi.NewError("InvalidProof", nil).Selector():             ErrInvalidProof,
	abi.NewError("InvalidUninitializedRoot", nil).Selector(): ErrInvalidUninitializedRoot,
	abi.NewError("InvalidReturnMessage", nil).Selector():     ErrInvalidReturnMessage,
	abi.NewError("NoDispute", nil).Selector():                ErrNoDispute,
	abi.NewError("NotGovernor", nil).Selector():              ErrNotGovernor,
	abi.NewError("NotGovernorOrGuardian", nil).Selector():    ErrNotGovernorOrGuardian,
	abi.NewError("NotTrusted", nil).Selector():               ErrNotTrusted,
	abi.NewError("NotUpgradeable", nil).Selector():           ErrNotUpgradeable,
	abi.NewError("NotWhitelisted", nil).Selector():           ErrNotWhitelisted,
	abi.NewError("UnresolvedDispute", nil).Selector():        ErrUnresolvedDispute,
	abi.NewError("ZeroAddress", nil).Selector():              ErrZeroAddress,
	abi.NewError("ReentrantCall", nil).Selector():            ErrReentrantCall,
}

// revertReasons maps the SafeCast and SafeERC20 require strings of the claim path.
var revertReasons = map[string]error{
	"SafeCast: value doesn't fit in 208 bits":    ErrAmountAboveUint208,
	"SafeERC20: ERC20 operation did not succeed": ErrTransferFailed,
}

// EncodeTree returns the calldata for tree().
func EncodeTree() []byte {
	return treeFn.SelectorBytes()
}

// EncodeLastTree returns the calldata for lastTree().
func EncodeLastTree() []byte {
	return lastTreeFn.SelectorBytes()
}

// DecodeTree decodes the MerkleTree returned by tree and lastTree.
func DecodeTree(data []byte) (*MerkleTree, error) {
	vals, err := treeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: decodeTree: %w", err)
	}
	merkleRoot, ok := vals[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("merkl: decodeTree: unexpected decoded type for merkleRoot: %T", vals[0])
	}
	ipfsHash, ok := vals[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("merkl: decodeTree: unexpected decoded type for ipfsHash: %T", vals[1])
	}
	return NewMerkleTree(types.NewHashFromBytes(merkleRoot), types.NewHashFromBytes(ipfsHash)), nil
}

// EncodeGetMerkleRoot returns the calldata for getMerkleRoot().
func EncodeGetMerkleRoot() []byte {
	return getMerkleRootFn.SelectorBytes()
}

// DecodeGetMerkleRoot decodes the root that claims are verified against.
func DecodeGetMerkleRoot(data []byte) (*types.Hash, error) {
	out, err := getMerkleRootFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("merkl: decodeGetMerkleRoot: %w", err)
	}
	return types.NewHashFromBytes(out), nil
}

// EncodeGetEpochDuration returns the calldata for getEpochDuration().
func EncodeGetEpochDuration() []byte {
	return getEpochDurationFn.SelectorBytes()
}

// DecodeGetEpochDuration decodes the epoch length in seconds.
func DecodeGetEpochDuration(data []byte) (uint32, error) {
	out, err := getEpochDurationFn.DecodeSingleReturn[uint32](data)
	if err != nil {
		return 0, fmt.Errorf("merkl: decodeGetEpochDuration: %w", err)
	}
	return out, nil
}

// EncodeEndOfDisputePeriod returns the calldata for endOfDisputePeriod().
func EncodeEndOfDisputePeriod() []byte {
	return endOfDisputePeriodFn.SelectorBytes()
}

// EncodeDisputePeriod returns the calldata for disputePeriod().
func EncodeDisputePeriod() []byte {
	return disputePeriodFn.SelectorBytes()
}

// DecodeUint48 decodes the uint48 returned by endOfDisputePeriod and disputePeriod.
func DecodeUint48(data []byte) (uint64, error) {
	out, err := endOfDisputePeriodFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return 0, fmt.Errorf("merkl: decodeUint48: %w", err)
	}
	return out.Uint64(), nil
}

// EncodeDisputer returns the calldata for disputer().
func EncodeDisputer() []byte {
	return disputerFn.SelectorBytes()
}

// EncodeClaimRecipient returns the calldata for claimRecipient(user, token).
func EncodeClaimRecipient(user, token *types.Address) ([]byte, error) {
	data, err := claimRecipientFn.EncodeCall(user, token)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeClaimRecipient: %w", err)
	}
	return data, nil
}

// DecodeAddress decodes the address returned by disputer and claimRecipient.
func DecodeAddress(data []byte) (*types.Address, error) {
	out, err := disputerFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("merkl: decodeAddress: %w", err)
	}
	return out, nil
}

// EncodeClaimed returns the calldata for claimed(user, token).
func EncodeClaimed(user, token *types.Address) ([]byte, error) {
	data, err := claimedFn.EncodeCall(user, token)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeClaimed: %w", err)
	}
	return data, nil
}

// DecodeClaimed decodes the Claim stored for a user and token.
func DecodeClaimed(data []byte) (*Claim, error) {
	vals, err := claimedFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("merkl: decodeClaimed: %w", err)
	}
	amount, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("merkl: decodeClaimed: unexpected decoded type for amount: %T", vals[0])
	}
	timestamp, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("merkl: decodeClaimed: unexpected decoded type for timestamp: %T", vals[1])
	}
	merkleRoot, ok := vals[2].([]byte)
	if !ok {
		return nil, fmt.Errorf("merkl: decodeClaimed: unexpected decoded type for merkleRoot: %T", vals[2])
	}
	return NewClaim(amount, timestamp.Uint64(), types.NewHashFromBytes(merkleRoot)), nil
}

// EncodeOperators returns the calldata for operators(user, operator).
func EncodeOperators(user, operator *types.Address) ([]byte, error) {
	data, err := operatorsFn.EncodeCall(user, operator)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeOperators: %w", err)
	}
	return data, nil
}

// EncodeMainOperators returns the calldata for mainOperators(operator, token).
func EncodeMainOperators(operator, token *types.Address) ([]byte, error) {
	data, err := mainOperatorsFn.EncodeCall(operator, token)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeMainOperators: %w", err)
	}
	return data, nil
}

// DecodeFlag decodes the uint256 flag returned by operators and mainOperators, true for any non-zero value.
func DecodeFlag(data []byte) (bool, error) {
	out, err := operatorsFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return false, fmt.Errorf("merkl: decodeFlag: %w", err)
	}
	return out.Sign() != 0, nil
}

// EncodeClaim returns the calldata for claim(users, tokens, amounts, proofs) with one entry per leaf.
func EncodeClaim(leaves []ClaimLeaf) ([]byte, error) {
	users := make([]*types.Address, len(leaves))
	tokens := make([]*types.Address, len(leaves))
	amounts := make([]*big.Int, len(leaves))
	proofs := make([][][]byte, len(leaves))
	for i := range leaves {
		users[i] = (&leaves[i]).User
		tokens[i] = (&leaves[i]).Token
		amounts[i] = (&leaves[i]).Amount
		proofs[i] = make([][]byte, len((&leaves[i]).Proof))
		for j := range (&leaves[i]).Proof {
			proofs[i][j] = (&(&leaves[i]).Proof[j]).Bytes()
		}
	}
	data, err := claimFn.EncodeCall(users, tokens, amounts, proofs)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeClaim: %w", err)
	}
	return data, nil
}

// EncodeClaimWithRecipient returns the calldata for claimWithRecipient(users, tokens, amounts, proofs, recipients, datas) with one entry per leaf.
func EncodeClaimWithRecipient(leaves []RecipientClaimLeaf) ([]byte, error) {
	users := make([]*types.Address, len(leaves))
	tokens := make([]*types.Address, len(leaves))
	amounts := make([]*big.Int, len(leaves))
	proofs := make([][][]byte, len(leaves))
	recipients := make([]*types.Address, len(leaves))
	datas := make([][]byte, len(leaves))
	for i := range leaves {
		users[i] = (&leaves[i]).User
		tokens[i] = (&leaves[i]).Token
		amounts[i] = (&leaves[i]).Amount
		proofs[i] = make([][]byte, len((&leaves[i]).Proof))
		for j := range (&leaves[i]).Proof {
			proofs[i][j] = (&(&leaves[i]).Proof[j]).Bytes()
		}
		recipients[i] = (&leaves[i]).Recipient
		datas[i] = (&leaves[i]).Data
	}
	data, err := claimWithRecipientFn.EncodeCall(users, tokens, amounts, proofs, recipients, datas)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeClaimWithRecipient: %w", err)
	}
	return data, nil
}

// EncodeToggleOperator returns the calldata for toggleOperator(user, operator).
func EncodeToggleOperator(user, operator *types.Address) ([]byte, error) {
	data, err := toggleOperatorFn.EncodeCall(user, operator)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeToggleOperator: %w", err)
	}
	return data, nil
}

// EncodeSetClaimRecipient returns the calldata for setClaimRecipient(recipient, token).
func EncodeSetClaimRecipient(recipient, token *types.Address) ([]byte, error) {
	data, err := setClaimRecipientFn.EncodeCall(recipient, token)
	if err != nil {
		return nil, fmt.Errorf("merkl: encodeSetClaimRecipient: %w", err)
	}
	return data, nil
}

// DecodeError maps a Distributor custom error or claim-path revert string to its sentinel, else ErrUnknown with the reason or raw data.
func DecodeError(data []byte) error {
	if len(data) >= 4 {
		if err, ok := revertErrors[abi.Selector(data[:4])]; ok {
			return err
		}
	}
	reason, err := abi.DecodeRevert(data)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertData(data))
	}
	if sentinel, ok := revertReasons[reason]; ok {
		return sentinel
	}
	return fmt.Errorf("%w: %s", ErrUnknown, abi.TruncateRevertReason(reason))
}

// MapRevertError wraps a revert in err with DecodeError's result, or the ERC-20 mapping of the reward token when Merkl does not know it, and returns other errors unchanged.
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

	mapped := DecodeError(data)
	if errors.Is(mapped, ErrUnknown) {
		if fallback := erc20.MapRevertError(err); !errors.Is(fallback, erc20.ErrUnknown) {
			return fallback
		}
	}

	return fmt.Errorf("%w: %w", mapped, err)
}
