package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// BatchHelperRequest is a no-argument read on the batch helper at Contract: REWARDS_CONTROLLER() or paused().
type BatchHelperRequest struct {
	Contract *types.Address
}

func NewBatchHelperRequest(contract *types.Address) *BatchHelperRequest {
	return &BatchHelperRequest{
		Contract: contract,
	}
}

func (r *BatchHelperRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// InitializePathRequest is initializePath(stakeTokens)'s input on Contract, caching each stake token's token, aToken and StataToken routes.
type InitializePathRequest struct {
	Contract    *types.Address
	StakeTokens []types.Address
}

func NewInitializePathRequest(contract *types.Address, stakeTokens []types.Address) *InitializePathRequest {
	return &InitializePathRequest{
		Contract:    contract,
		StakeTokens: stakeTokens,
	}
}

func (r *InitializePathRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.StakeTokens) == 0 {
		return fmt.Errorf("%w: stakeTokens is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownPermitRequest is cooldownPermit's input on Contract, where Signature is the sender's CooldownWithPermit on StakeToken naming the helper as caller.
type CooldownPermitRequest struct {
	Contract   *types.Address
	StakeToken *types.Address
	Deadline   *big.Int
	Signature  *types.Signature
}

func NewCooldownPermitRequest(contract, stakeToken *types.Address, deadline *big.Int, signature *types.Signature) *CooldownPermitRequest {
	return &CooldownPermitRequest{
		Contract:   contract,
		StakeToken: stakeToken,
		Deadline:   deadline,
		Signature:  signature,
	}
}

func (r *CooldownPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.StakeToken == nil {
		return fmt.Errorf("%w: stakeToken is nil", bind.ErrInvalidRequest)
	}

	if r.StakeToken.IsZero() {
		return fmt.Errorf("%w: stakeToken is the zero address", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimRewardsPermitRequest is claimRewardsPermit's input on Contract, where Signature is the sender's ClaimSelectedRewardsPermit naming the helper as caller, and as receiver when Restake is set.
type ClaimRewardsPermitRequest struct {
	Contract   *types.Address
	StakeToken *types.Address
	Rewards    []types.Address
	Deadline   *big.Int
	Signature  *types.Signature
	Restake    bool
}

func NewClaimRewardsPermitRequest(contract, stakeToken *types.Address, rewards []types.Address, deadline *big.Int, signature *types.Signature, restake bool) *ClaimRewardsPermitRequest {
	return &ClaimRewardsPermitRequest{
		Contract:   contract,
		StakeToken: stakeToken,
		Rewards:    rewards,
		Deadline:   deadline,
		Signature:  signature,
		Restake:    restake,
	}
}

func (r *ClaimRewardsPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.StakeToken == nil {
		return fmt.Errorf("%w: stakeToken is nil", bind.ErrInvalidRequest)
	}

	if r.StakeToken.IsZero() {
		return fmt.Errorf("%w: stakeToken is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Rewards) == 0 {
		return fmt.Errorf("%w: rewards is empty", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// BatchPermitRequest is the helper's permit input on Contract, where Signature is the sender's ERC-2612 permit of Value on Token to the helper.
type BatchPermitRequest struct {
	Contract  *types.Address
	Token     *types.Address
	Value     *big.Int
	Deadline  *big.Int
	Signature *types.Signature
}

func NewBatchPermitRequest(contract, token *types.Address, value, deadline *big.Int, signature *types.Signature) *BatchPermitRequest {
	return &BatchPermitRequest{
		Contract:  contract,
		Token:     token,
		Value:     value,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *BatchPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	if r.Token.IsZero() {
		return fmt.Errorf("%w: token is the zero address", bind.ErrInvalidRequest)
	}

	if r.Value == nil {
		return fmt.Errorf("%w: value is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// BatchDepositRequest is the helper's deposit input on Contract: Value of EdgeToken, the stake token's asset, its aToken or its underlying token, is pulled from the sender and staked.
type BatchDepositRequest struct {
	Contract   *types.Address
	StakeToken *types.Address
	EdgeToken  *types.Address
	Value      *big.Int
}

func NewBatchDepositRequest(contract, stakeToken, edgeToken *types.Address, value *big.Int) *BatchDepositRequest {
	return &BatchDepositRequest{
		Contract:   contract,
		StakeToken: stakeToken,
		EdgeToken:  edgeToken,
		Value:      value,
	}
}

func (r *BatchDepositRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.StakeToken == nil {
		return fmt.Errorf("%w: stakeToken is nil", bind.ErrInvalidRequest)
	}

	if r.StakeToken.IsZero() {
		return fmt.Errorf("%w: stakeToken is the zero address", bind.ErrInvalidRequest)
	}

	if r.EdgeToken == nil {
		return fmt.Errorf("%w: edgeToken is nil", bind.ErrInvalidRequest)
	}

	if r.EdgeToken.IsZero() {
		return fmt.Errorf("%w: edgeToken is the zero address", bind.ErrInvalidRequest)
	}

	if r.Value == nil {
		return fmt.Errorf("%w: value is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// BatchRedeemRequest is the helper's redeem input on Contract: Value shares of StakeToken are redeemed from the sender and paid out as EdgeToken.
type BatchRedeemRequest struct {
	Contract   *types.Address
	StakeToken *types.Address
	EdgeToken  *types.Address
	Value      *big.Int
}

func NewBatchRedeemRequest(contract, stakeToken, edgeToken *types.Address, value *big.Int) *BatchRedeemRequest {
	return &BatchRedeemRequest{
		Contract:   contract,
		StakeToken: stakeToken,
		EdgeToken:  edgeToken,
		Value:      value,
	}
}

func (r *BatchRedeemRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.StakeToken == nil {
		return fmt.Errorf("%w: stakeToken is nil", bind.ErrInvalidRequest)
	}

	if r.StakeToken.IsZero() {
		return fmt.Errorf("%w: stakeToken is the zero address", bind.ErrInvalidRequest)
	}

	if r.EdgeToken == nil {
		return fmt.Errorf("%w: edgeToken is nil", bind.ErrInvalidRequest)
	}

	if r.EdgeToken.IsZero() {
		return fmt.Errorf("%w: edgeToken is the zero address", bind.ErrInvalidRequest)
	}

	if r.Value == nil {
		return fmt.Errorf("%w: value is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Value, 256) {
		return fmt.Errorf("%w: value is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// MulticallRequest is multicall(data)'s input on Contract, each of Calls being calldata for one helper call run as the sender.
type MulticallRequest struct {
	Contract *types.Address
	Calls    [][]byte
}

func NewMulticallRequest(contract *types.Address, calls [][]byte) *MulticallRequest {
	return &MulticallRequest{
		Contract: contract,
		Calls:    calls,
	}
}

func (r *MulticallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Calls) == 0 {
		return fmt.Errorf("%w: calls is empty", bind.ErrInvalidRequest)
	}

	return nil
}
