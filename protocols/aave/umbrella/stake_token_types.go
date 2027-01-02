package umbrella

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

// cooldownWithPermitTypes is the EIP-712 schema cooldownWithPermit checks, under the stake token's own domain.
var cooldownWithPermitTypes = eip712.NewTypes("CooldownWithPermit",
	eip712.NewField("user", abi.Address.String()),
	eip712.NewField("caller", abi.Address.String()),
	eip712.NewField("cooldownNonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// StakeTokenRequest is a no-argument read on Contract, such as getCooldown() or REWARDS_CONTROLLER().
type StakeTokenRequest struct {
	Contract *types.Address
}

func NewStakeTokenRequest(contract *types.Address) *StakeTokenRequest {
	return &StakeTokenRequest{
		Contract: contract,
	}
}

func (r *StakeTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// StakerRequest is a per-user read on Contract: getStakerCooldown or cooldownNonces.
type StakerRequest struct {
	Contract *types.Address
	User     *types.Address
}

func NewStakerRequest(contract, user *types.Address) *StakerRequest {
	return &StakerRequest{
		Contract: contract,
		User:     user,
	}
}

func (r *StakerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsCooldownOperatorRequest is isCooldownOperator(user, operator)'s input on Contract.
type IsCooldownOperatorRequest struct {
	Contract *types.Address
	User     *types.Address
	Operator *types.Address
}

func NewIsCooldownOperatorRequest(contract, user, operator *types.Address) *IsCooldownOperatorRequest {
	return &IsCooldownOperatorRequest{
		Contract: contract,
		User:     user,
		Operator: operator,
	}
}

func (r *IsCooldownOperatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.Operator == nil {
		return fmt.Errorf("%w: operator is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownRequest is cooldown()'s input on Contract, which starts a cooldown over the sender's whole balance.
type CooldownRequest struct {
	Contract *types.Address
}

func NewCooldownRequest(contract *types.Address) *CooldownRequest {
	return &CooldownRequest{
		Contract: contract,
	}
}

func (r *CooldownRequest) Validate() error {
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

// CooldownOnBehalfOfRequest is cooldownOnBehalfOf(owner)'s input on Contract, sent by an operator Owner approved with SetCooldownOperator.
type CooldownOnBehalfOfRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewCooldownOnBehalfOfRequest(contract, owner *types.Address) *CooldownOnBehalfOfRequest {
	return &CooldownOnBehalfOfRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *CooldownOnBehalfOfRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if r.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// CooldownWithPermitRequest is cooldownWithPermit(user, deadline, sig)'s input on Contract, where Signature is User's CooldownWithPermit signature naming the sender as caller.
type CooldownWithPermitRequest struct {
	Contract  *types.Address
	User      *types.Address
	Deadline  *big.Int
	Signature *types.Signature
}

func NewCooldownWithPermitRequest(contract, user *types.Address, deadline *big.Int, signature *types.Signature) *CooldownWithPermitRequest {
	return &CooldownWithPermitRequest{
		Contract:  contract,
		User:      user,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *CooldownWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.User == nil {
		return fmt.Errorf("%w: user is nil", bind.ErrInvalidRequest)
	}

	if r.User.IsZero() {
		return fmt.Errorf("%w: user is the zero address", bind.ErrInvalidRequest)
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

// SetCooldownOperatorRequest is setCooldownOperator(operator, flag)'s input on Contract, letting Operator start the sender's cooldowns.
type SetCooldownOperatorRequest struct {
	Contract *types.Address
	Operator *types.Address
	Flag     bool
}

func NewSetCooldownOperatorRequest(contract, operator *types.Address, flag bool) *SetCooldownOperatorRequest {
	return &SetCooldownOperatorRequest{
		Contract: contract,
		Operator: operator,
		Flag:     flag,
	}
}

func (r *SetCooldownOperatorRequest) Validate() error {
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

	return nil
}

// DepositWithPermitRequest is depositWithPermit(assets, receiver, deadline, sig)'s input on Contract, where Signature is the sender's ERC-2612 permit of Assets to Contract on the asset.
type DepositWithPermitRequest struct {
	Contract  *types.Address
	Assets    *big.Int
	Receiver  *types.Address
	Deadline  *big.Int
	Signature *types.Signature
}

func NewDepositWithPermitRequest(contract *types.Address, assets *big.Int, receiver *types.Address, deadline *big.Int, signature *types.Signature) *DepositWithPermitRequest {
	return &DepositWithPermitRequest{
		Contract:  contract,
		Assets:    assets,
		Receiver:  receiver,
		Deadline:  deadline,
		Signature: signature,
	}
}

func (r *DepositWithPermitRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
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

// CooldownWithPermit is the EIP-712 struct User signs so Caller can start User's cooldown, Nonce being cooldownNonces(User).
type CooldownWithPermit struct {
	User     *types.Address
	Caller   *types.Address
	Nonce    *big.Int
	Deadline *big.Int
}

func NewCooldownWithPermit(user, caller *types.Address, nonce, deadline *big.Int) *CooldownWithPermit {
	return &CooldownWithPermit{
		User:     user,
		Caller:   caller,
		Nonce:    nonce,
		Deadline: deadline,
	}
}

// Hash returns the signable EIP-712 digest for p under the stake token's domain.
func (p *CooldownWithPermit) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if p == nil {
		return nil, fmt.Errorf("umbrella: hash: %w: permit is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		"user":          p.User,
		"caller":        p.Caller,
		"cooldownNonce": p.Nonce,
		"deadline":      p.Deadline,
	}

	h, err := eip712.Hash(domain, "CooldownWithPermit", cooldownWithPermitTypes, message)
	if err != nil {
		return nil, fmt.Errorf("umbrella: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over p's digest under domain, for CooldownWithPermitRequest.Signature.
func (p *CooldownWithPermit) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("umbrella: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("umbrella: sign: %w", err)
	}
	return sig, nil
}

// CooldownStatus is where a StakerCooldown stands against its withdrawal window.
type CooldownStatus uint8

const (
	CooldownNone       CooldownStatus = iota // no cooldown, so maxRedeem is zero
	CooldownPending                          // the cooldown is still running, so redeem reverts with ErrExceededMaxRedeem
	CooldownRedeemable                       // inside the withdrawal window, so redeem pays up to Amount
	CooldownExpired                          // the window closed, so Cooldown must be called again
)

// String returns the status name.
func (s CooldownStatus) String() string {
	switch s {
	case CooldownNone:
		return "none"
	case CooldownPending:
		return "pending"
	case CooldownRedeemable:
		return "redeemable"
	case CooldownExpired:
		return "expired"
	default:
		return fmt.Sprintf("CooldownStatus(%d)", uint8(s))
	}
}

// StakerCooldown mirrors IERC4626StakeToken.CooldownSnapshot: the shares under cooldown, when the window opens, and how long it stays open.
type StakerCooldown struct {
	Amount           *big.Int
	EndOfCooldown    *big.Int
	WithdrawalWindow *big.Int
}

func NewStakerCooldown(amount, endOfCooldown, withdrawalWindow *big.Int) *StakerCooldown {
	return &StakerCooldown{
		Amount:           amount,
		EndOfCooldown:    endOfCooldown,
		WithdrawalWindow: withdrawalWindow,
	}
}

// Status places c at time now with the bounds maxRedeem checks; nil values count as zero.
func (c *StakerCooldown) Status(now *big.Int) CooldownStatus {
	if c == nil || ops.BigIsZero(c.Amount) {
		return CooldownNone
	}
	end := ops.BigOrZero(c.EndOfCooldown)
	if ops.BigLt(ops.BigOrZero(now), end) {
		return CooldownPending
	}
	if ops.BigGt(ops.BigSub(ops.BigOrZero(now), end), ops.BigOrZero(c.WithdrawalWindow)) {
		return CooldownExpired
	}
	return CooldownRedeemable
}
