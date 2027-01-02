package stakehub

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// StakeHubRequest targets a StakeHub view that takes no arguments.
type StakeHubRequest struct {
	Contract *types.Address
}

func NewStakeHubRequest(contract *types.Address) *StakeHubRequest {
	return &StakeHubRequest{
		Contract: contract,
	}
}

func (r *StakeHubRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidatorRequest targets a StakeHub view keyed by a validator operator address.
type ValidatorRequest struct {
	Contract *types.Address
	Operator *types.Address
}

func NewValidatorRequest(contract, operator *types.Address) *ValidatorRequest {
	return &ValidatorRequest{
		Contract: contract,
		Operator: operator,
	}
}

func (r *ValidatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	if r.Operator.IsZero() {
		return fmt.Errorf("%w: operator is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// AgentRequest looks up the operator an agent address acts for.
type AgentRequest struct {
	Contract *types.Address
	Agent    *types.Address
}

func NewAgentRequest(contract, agent *types.Address) *AgentRequest {
	return &AgentRequest{
		Contract: contract,
		Agent:    agent,
	}
}

func (r *AgentRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Agent == nil {
		return fmt.Errorf("%w: agent is nil", bind.ErrInvalidRequest)
	}

	if r.Agent.IsZero() {
		return fmt.Errorf("%w: agent is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// ConsensusRequest targets a StakeHub view keyed by a consensus address.
type ConsensusRequest struct {
	Contract  *types.Address
	Consensus *types.Address
}

func NewConsensusRequest(contract, consensus *types.Address) *ConsensusRequest {
	return &ConsensusRequest{
		Contract:  contract,
		Consensus: consensus,
	}
}

func (r *ConsensusRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Consensus == nil {
		return fmt.Errorf("%w: consensus is nil", bind.ErrInvalidRequest)
	}

	if r.Consensus.IsZero() {
		return fmt.Errorf("%w: consensus is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// BlackListRequest checks whether Account is blacklisted from staking calls.
type BlackListRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewBlackListRequest(contract, account *types.Address) *BlackListRequest {
	return &BlackListRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *BlackListRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	if r.Account.IsZero() {
		return fmt.Errorf("%w: account is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// VoteAddressRequest targets a StakeHub view keyed by a BLS vote address.
type VoteAddressRequest struct {
	Contract    *types.Address
	VoteAddress []byte
}

func NewVoteAddressRequest(contract *types.Address, voteAddress []byte) *VoteAddressRequest {
	return &VoteAddressRequest{
		Contract:    contract,
		VoteAddress: voteAddress,
	}
}

func (r *VoteAddressRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.VoteAddress) == 0 {
		return fmt.Errorf("%w: voteAddress is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ValidatorRecordRequest reads a validator record at Index, the day number block.timestamp / BREATHE_BLOCK_INTERVAL.
type ValidatorRecordRequest struct {
	Contract *types.Address
	Operator *types.Address
	Index    *big.Int
}

func NewValidatorRecordRequest(contract, operator *types.Address, index *big.Int) *ValidatorRecordRequest {
	return &ValidatorRecordRequest{
		Contract: contract,
		Operator: operator,
		Index:    index,
	}
}

func (r *ValidatorRecordRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	if r.Operator.IsZero() {
		return fmt.Errorf("%w: operator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Index == nil {
		return fmt.Errorf("%w: index is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Index, 256) {
		return fmt.Errorf("%w: index is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// PageRequest pages the validator set from Offset, where a zero Limit means all remaining validators.
type PageRequest struct {
	Contract *types.Address
	Offset   *big.Int
	Limit    *big.Int
}

func NewPageRequest(contract *types.Address, offset, limit *big.Int) *PageRequest {
	return &PageRequest{
		Contract: contract,
		Offset:   offset,
		Limit:    limit,
	}
}

func (r *PageRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Offset == nil {
		return fmt.Errorf("%w: offset is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Offset, 256) {
		return fmt.Errorf("%w: offset is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Limit == nil {
		return fmt.Errorf("%w: limit is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Limit, 256) {
		return fmt.Errorf("%w: limit is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// NodeIDsRequest reads the consensus address and node IDs of each operator in Operators.
type NodeIDsRequest struct {
	Contract  *types.Address
	Operators []*types.Address
}

func NewNodeIDsRequest(contract *types.Address, operators []*types.Address) *NodeIDsRequest {
	return &NodeIDsRequest{
		Contract:  contract,
		Operators: operators,
	}
}

func (r *NodeIDsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Operators) == 0 {
		return fmt.Errorf("%w: operators is empty", bind.ErrInvalidRequest)
	}

	for i, a := range r.Operators {
		if a == nil || a.IsZero() {
			return fmt.Errorf("%w: operators[%d] is nil or the zero address", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// DelegateRequest is delegate(operator, delegateVotePower)'s input, sending Amount as msg.value.
type DelegateRequest struct {
	Contract          *types.Address
	Operator          *types.Address
	Amount            *big.Int
	DelegateVotePower bool
}

func NewDelegateRequest(contract, operator *types.Address, amount *big.Int, delegateVotePower bool) *DelegateRequest {
	return &DelegateRequest{
		Contract:          contract,
		Operator:          operator,
		Amount:            amount,
		DelegateVotePower: delegateVotePower,
	}
}

func (r *DelegateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	if r.Operator.IsZero() {
		return fmt.Errorf("%w: operator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// UndelegateRequest is undelegate(operator, shares)'s input, queueing Shares for an unbond after unbondPeriod.
type UndelegateRequest struct {
	Contract *types.Address
	Operator *types.Address
	Shares   *big.Int
}

func NewUndelegateRequest(contract, operator *types.Address, shares *big.Int) *UndelegateRequest {
	return &UndelegateRequest{
		Contract: contract,
		Operator: operator,
		Shares:   shares,
	}
}

func (r *UndelegateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	if r.Operator.IsZero() {
		return fmt.Errorf("%w: operator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// RedelegateRequest is redelegate(src, dst, shares, delegateVotePower)'s input, moving Shares of Source to Destination minus the redelegate fee.
type RedelegateRequest struct {
	Contract          *types.Address
	Source            *types.Address
	Destination       *types.Address
	Shares            *big.Int
	DelegateVotePower bool
}

func NewRedelegateRequest(contract, source, destination *types.Address, shares *big.Int, delegateVotePower bool) *RedelegateRequest {
	return &RedelegateRequest{
		Contract:          contract,
		Source:            source,
		Destination:       destination,
		Shares:            shares,
		DelegateVotePower: delegateVotePower,
	}
}

func (r *RedelegateRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Source == nil {
		return fmt.Errorf("%w: source is nil", bind.ErrInvalidRequest)
	}

	if r.Source.IsZero() {
		return fmt.Errorf("%w: source is the zero address", bind.ErrInvalidRequest)
	}

	if r.Destination == nil {
		return fmt.Errorf("%w: destination is nil", bind.ErrInvalidRequest)
	}

	if r.Destination.IsZero() {
		return fmt.Errorf("%w: destination is the zero address", bind.ErrInvalidRequest)
	}

	if r.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimRequest is claim(operator, requestNumber)'s input, where a zero RequestNumber claims every unlocked request.
type ClaimRequest struct {
	Contract      *types.Address
	Operator      *types.Address
	RequestNumber *big.Int
}

func NewClaimRequest(contract, operator *types.Address, requestNumber *big.Int) *ClaimRequest {
	return &ClaimRequest{
		Contract:      contract,
		Operator:      operator,
		RequestNumber: requestNumber,
	}
}

func (r *ClaimRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	if r.Operator.IsZero() {
		return fmt.Errorf("%w: operator is the zero address", bind.ErrInvalidRequest)
	}

	if r.RequestNumber == nil {
		return fmt.Errorf("%w: requestNumber is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RequestNumber, 256) {
		return fmt.Errorf("%w: requestNumber is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimBatchRequest is claimBatch(operators, requestNumbers)'s input, pairing each operator with its request number.
type ClaimBatchRequest struct {
	Contract       *types.Address
	Operators      []*types.Address
	RequestNumbers []*big.Int
}

func NewClaimBatchRequest(contract *types.Address, operators []*types.Address, requestNumbers []*big.Int) *ClaimBatchRequest {
	return &ClaimBatchRequest{
		Contract:       contract,
		Operators:      operators,
		RequestNumbers: requestNumbers,
	}
}

func (r *ClaimBatchRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Operators) == 0 {
		return fmt.Errorf("%w: operators is empty", bind.ErrInvalidRequest)
	}

	for i, a := range r.Operators {
		if a == nil || a.IsZero() {
			return fmt.Errorf("%w: operators[%d] is nil or the zero address", bind.ErrInvalidRequest, i)
		}
	}

	if len(r.RequestNumbers) != len(r.Operators) {
		return fmt.Errorf("%w: %d requestNumbers for %d operators", bind.ErrInvalidRequest, len(r.RequestNumbers), len(r.Operators))
	}

	for i, v := range r.RequestNumbers {
		if v == nil || !ops.IsUint(v, 256) {
			return fmt.Errorf("%w: requestNumbers[%d] is nil or out of uint256 range", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// ValidatorBasicInfo is getValidatorBasicInfo's result, where JailUntil is when a jailed validator may unjail.
type ValidatorBasicInfo struct {
	CreatedTime *big.Int
	Jailed      bool
	JailUntil   *big.Int
}

func NewValidatorBasicInfo(createdTime *big.Int, jailed bool, jailUntil *big.Int) *ValidatorBasicInfo {
	return &ValidatorBasicInfo{
		CreatedTime: createdTime,
		Jailed:      jailed,
		JailUntil:   jailUntil,
	}
}

// Commission mirrors StakeHub.Commission in basis points of 10000, where MaxChangeRate caps one day's rate increase.
type Commission struct {
	Rate          uint64
	MaxRate       uint64
	MaxChangeRate uint64
}

func NewCommission(rate, maxRate, maxChangeRate uint64) *Commission {
	return &Commission{
		Rate:          rate,
		MaxRate:       maxRate,
		MaxChangeRate: maxChangeRate,
	}
}

// Description mirrors StakeHub.Description, the validator's public profile.
type Description struct {
	Moniker  string
	Identity string
	Website  string
	Details  string
}

func NewDescription(moniker, identity, website, details string) *Description {
	return &Description{
		Moniker:  moniker,
		Identity: identity,
		Website:  website,
		Details:  details,
	}
}

// Validators is a getValidators page: Credits[i] is the StakeCredit of Operators[i], and Total counts every validator.
type Validators struct {
	Operators []types.Address
	Credits   []types.Address
	Total     *big.Int
}

func NewValidators(operators, credits []types.Address, total *big.Int) *Validators {
	return &Validators{
		Operators: operators,
		Credits:   credits,
		Total:     total,
	}
}

// ElectionInfo is a getValidatorElectionInfo page, index-aligned with the same Validators page.
type ElectionInfo struct {
	ConsensusAddresses []types.Address
	VotingPowers       []*big.Int
	VoteAddresses      [][]byte
	Total              *big.Int
}

func NewElectionInfo(consensusAddresses []types.Address, votingPowers []*big.Int, voteAddresses [][]byte, total *big.Int) *ElectionInfo {
	return &ElectionInfo{
		ConsensusAddresses: consensusAddresses,
		VotingPowers:       votingPowers,
		VoteAddresses:      voteAddresses,
		Total:              total,
	}
}

// NodeIDs is getNodeIDs' result, index-aligned with the requested operators.
type NodeIDs struct {
	ConsensusAddresses []types.Address
	NodeIDs            [][]types.Hash
}

func NewNodeIDs(consensusAddresses []types.Address, nodeIDs [][]types.Hash) *NodeIDs {
	return &NodeIDs{
		ConsensusAddresses: consensusAddresses,
		NodeIDs:            nodeIDs,
	}
}
