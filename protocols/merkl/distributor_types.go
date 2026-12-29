package merkl

import (
	"bytes"
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// leafTypes is the abi.encode(user, token, amount) layout of a Distributor Merkle leaf.
var leafTypes = abi.NewTypes(abi.Address, abi.Address, abi.Uint256)

// MerkleTree is the Distributor's tree or lastTree, whose IPFSHash is deprecated and left zero.
type MerkleTree struct {
	MerkleRoot *types.Hash
	IPFSHash   *types.Hash
}

func NewMerkleTree(merkleRoot, ipfsHash *types.Hash) *MerkleTree {
	return &MerkleTree{
		MerkleRoot: merkleRoot,
		IPFSHash:   ipfsHash,
	}
}

// Claim is claimed(user, token): the cumulative Amount paid out, the last claim's Timestamp and the MerkleRoot that was active then.
type Claim struct {
	Amount     *big.Int
	Timestamp  uint64
	MerkleRoot *types.Hash
}

func NewClaim(amount *big.Int, timestamp uint64, merkleRoot *types.Hash) *Claim {
	return &Claim{
		Amount:     amount,
		Timestamp:  timestamp,
		MerkleRoot: merkleRoot,
	}
}

// ClaimLeaf is one Merkle leaf with its Proof, where Amount is the cumulative total User has earned of Token, not the part still unclaimed.
type ClaimLeaf struct {
	User   *types.Address
	Token  *types.Address
	Amount *big.Int
	Proof  []types.Hash
}

func NewClaimLeaf(user, token *types.Address, amount *big.Int, proof []types.Hash) *ClaimLeaf {
	return &ClaimLeaf{
		User:   user,
		Token:  token,
		Amount: amount,
		Proof:  proof,
	}
}

func (l *ClaimLeaf) Validate() error {
	if l == nil {
		return fmt.Errorf("%w: leaf is nil", bind.ErrInvalidRequest)
	}

	if l.User == nil || l.User.IsZero() {
		return fmt.Errorf("%w: user is nil or the zero address", bind.ErrInvalidRequest)
	}

	if l.Token == nil || l.Token.IsZero() {
		return fmt.Errorf("%w: token is nil or the zero address", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(l.Amount, 208) {
		return fmt.Errorf("%w: amount %v is nil or not a uint208", bind.ErrInvalidRequest, l.Amount)
	}

	return nil
}

// Hash returns the leaf keccak256(abi.encode(user, token, amount)) that Distributor checks the proof from.
func (l *ClaimLeaf) Hash() (*types.Hash, error) {
	if err := l.Validate(); err != nil {
		return nil, fmt.Errorf("merkl: leaf hash: %w", err)
	}
	encoded, err := abi.Pack(leafTypes, l.User, l.Token, l.Amount)
	if err != nil {
		return nil, fmt.Errorf("merkl: leaf hash: %w", err)
	}
	return core.Keccak256(encoded), nil
}

// Verify reports whether Proof leads from the leaf to root, hashing each sorted pair as _verifyProof does, and fails with ErrInvalidUninitializedRoot on a zero root.
func (l *ClaimLeaf) Verify(root *types.Hash) (bool, error) {
	if root.IsZero() {
		return false, fmt.Errorf("merkl: verify: %w", ErrInvalidUninitializedRoot)
	}
	current, err := l.Hash()
	if err != nil {
		return false, fmt.Errorf("merkl: verify: %w", err)
	}
	for i := range l.Proof {
		if bytes.Compare(current.Bytes(), (&l.Proof[i]).Bytes()) < 0 {
			current = core.Keccak256(slices.Concat(current.Bytes(), (&l.Proof[i]).Bytes()))
		} else {
			current = core.Keccak256(slices.Concat((&l.Proof[i]).Bytes(), current.Bytes()))
		}
	}
	return current.Equal(root), nil
}

// RecipientClaimLeaf is a claimWithRecipient leaf: a non-zero Recipient overrides the stored one only when the sender is User, and a non-empty Data calls the recipient's onClaim.
type RecipientClaimLeaf struct {
	ClaimLeaf
	Recipient *types.Address
	Data      []byte
}

func NewRecipientClaimLeaf(leaf *ClaimLeaf, recipient *types.Address, data []byte) *RecipientClaimLeaf {
	return &RecipientClaimLeaf{
		ClaimLeaf: *leaf,
		Recipient: recipient,
		Data:      data,
	}
}

func (l *RecipientClaimLeaf) Validate() error {
	if l == nil {
		return fmt.Errorf("%w: leaf is nil", bind.ErrInvalidRequest)
	}

	if err := l.ClaimLeaf.Validate(); err != nil {
		return err
	}

	if l.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DistributorRequest names the Distributor for its argument-free reads.
type DistributorRequest struct {
	Contract *types.Address
}

func NewDistributorRequest(contract *types.Address) *DistributorRequest {
	return &DistributorRequest{
		Contract: contract,
	}
}

func (r *DistributorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UserTokenRequest is the (user, token) input of claimed and claimRecipient on Contract, where a zero Token reads the default recipient.
type UserTokenRequest struct {
	Contract *types.Address
	User     *types.Address
	Token    *types.Address
}

func NewUserTokenRequest(contract, user, token *types.Address) *UserTokenRequest {
	return &UserTokenRequest{
		Contract: contract,
		User:     user,
		Token:    token,
	}
}

func (r *UserTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// OperatorRequest is the (user, operator) input of operators and toggleOperator on Contract, where a zero Operator stands for any sender.
type OperatorRequest struct {
	Contract *types.Address
	User     *types.Address
	Operator *types.Address
}

func NewOperatorRequest(contract, user, operator *types.Address) *OperatorRequest {
	return &OperatorRequest{
		Contract: contract,
		User:     user,
		Operator: operator,
	}
}

func (r *OperatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil || r.User.IsZero() {
		return fmt.Errorf("%w: user is nil or the zero address", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MainOperatorRequest is mainOperators(operator, token)'s input on Contract, where a zero Token stands for every token.
type MainOperatorRequest struct {
	Contract *types.Address
	Operator *types.Address
	Token    *types.Address
}

func NewMainOperatorRequest(contract, operator, token *types.Address) *MainOperatorRequest {
	return &MainOperatorRequest{
		Contract: contract,
		Operator: operator,
		Token:    token,
	}
}

func (r *MainOperatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimRequest is claim's input on Contract: the leaves to pay out, each to its stored claim recipient or else its user.
type ClaimRequest struct {
	Contract *types.Address
	Leaves   []ClaimLeaf
}

func NewClaimRequest(contract *types.Address, leaves []ClaimLeaf) *ClaimRequest {
	return &ClaimRequest{
		Contract: contract,
		Leaves:   leaves,
	}
}

func (r *ClaimRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Leaves) == 0 {
		return fmt.Errorf("%w: leaves is empty", bind.ErrInvalidRequest)
	}

	for i := range r.Leaves {
		if err := (&r.Leaves[i]).Validate(); err != nil {
			return fmt.Errorf("leaves[%d]: %w", i, err)
		}
	}

	return nil
}

// ClaimWithRecipientRequest is claimWithRecipient's input on Contract.
type ClaimWithRecipientRequest struct {
	Contract *types.Address
	Leaves   []RecipientClaimLeaf
}

func NewClaimWithRecipientRequest(contract *types.Address, leaves []RecipientClaimLeaf) *ClaimWithRecipientRequest {
	return &ClaimWithRecipientRequest{
		Contract: contract,
		Leaves:   leaves,
	}
}

func (r *ClaimWithRecipientRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Leaves) == 0 {
		return fmt.Errorf("%w: leaves is empty", bind.ErrInvalidRequest)
	}

	for i := range r.Leaves {
		if err := (&r.Leaves[i]).Validate(); err != nil {
			return fmt.Errorf("leaves[%d]: %w", i, err)
		}
	}

	return nil
}

// SetClaimRecipientRequest is setClaimRecipient's input on Contract: a zero Recipient clears it, and a zero Token sets the sender's default for every token.
type SetClaimRecipientRequest struct {
	Contract  *types.Address
	Recipient *types.Address
	Token     *types.Address
}

func NewSetClaimRecipientRequest(contract, recipient, token *types.Address) *SetClaimRecipientRequest {
	return &SetClaimRecipientRequest{
		Contract:  contract,
		Recipient: recipient,
		Token:     token,
	}
}

func (r *SetClaimRecipientRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Recipient == nil {
		return fmt.Errorf("%w: recipient is nil", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ClaimedEvent is a Claimed log, whose Amount is the part paid out by that claim, zero when nothing new was earned.
type ClaimedEvent struct {
	Contract *types.Address
	User     *types.Address
	Token    *types.Address
	Amount   *big.Int
}

func NewClaimedEvent(contract, user, token *types.Address, amount *big.Int) *ClaimedEvent {
	return &ClaimedEvent{
		Contract: contract,
		User:     user,
		Token:    token,
		Amount:   amount,
	}
}

// ClaimRecipientUpdatedEvent is a ClaimRecipientUpdated log.
type ClaimRecipientUpdatedEvent struct {
	Contract  *types.Address
	User      *types.Address
	Token     *types.Address
	Recipient *types.Address
}

func NewClaimRecipientUpdatedEvent(contract, user, token, recipient *types.Address) *ClaimRecipientUpdatedEvent {
	return &ClaimRecipientUpdatedEvent{
		Contract:  contract,
		User:      user,
		Token:     token,
		Recipient: recipient,
	}
}

// OperatorToggledEvent is an OperatorToggled log, IsWhitelisted being the operator's new status.
type OperatorToggledEvent struct {
	Contract      *types.Address
	User          *types.Address
	Operator      *types.Address
	IsWhitelisted bool
}

func NewOperatorToggledEvent(contract, user, operator *types.Address, isWhitelisted bool) *OperatorToggledEvent {
	return &OperatorToggledEvent{
		Contract:      contract,
		User:          user,
		Operator:      operator,
		IsWhitelisted: isWhitelisted,
	}
}

// TreeUpdatedEvent is a TreeUpdated log: the new root, which claims use once EndOfDisputePeriod passes undisputed.
type TreeUpdatedEvent struct {
	Contract           *types.Address
	MerkleRoot         *types.Hash
	IPFSHash           *types.Hash
	EndOfDisputePeriod uint64
}

func NewTreeUpdatedEvent(contract *types.Address, merkleRoot, ipfsHash *types.Hash, endOfDisputePeriod uint64) *TreeUpdatedEvent {
	return &TreeUpdatedEvent{
		Contract:           contract,
		MerkleRoot:         merkleRoot,
		IPFSHash:           ipfsHash,
		EndOfDisputePeriod: endOfDisputePeriod,
	}
}
