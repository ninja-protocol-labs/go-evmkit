package v4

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

// NewTokenizationSpokeDomain returns the EIP-712 domain the TokenizationSpoke at spoke checks signed intents and share permits against.
func NewTokenizationSpokeDomain(chainID *big.Int, spoke *types.Address) *eip712.Domain {
	return eip712.NewDomain("Tokenization Spoke", "1", chainID, spoke, nil)
}

// TokenizationSpokeRequest is the input of a TokenizationSpoke's parameterless calls on Contract.
type TokenizationSpokeRequest struct {
	Contract *types.Address
}

func NewTokenizationSpokeRequest(contract *types.Address) *TokenizationSpokeRequest {
	return &TokenizationSpokeRequest{
		Contract: contract,
	}
}

func (r *TokenizationSpokeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// tokenizedDepositIntentTypes matches TokenizedDeposit's typehash.
var tokenizedDepositIntentTypes = eip712.NewTypes("TokenizedDeposit",
	eip712.NewField("depositor", abi.Address.String()),
	eip712.NewField("assets", abi.Uint256.String()),
	eip712.NewField("receiver", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// TokenizedDepositIntent is ITokenizationSpoke.TokenizedDeposit, pulling Assets of the asset from Depositor, which must have approved the TokenizationSpoke, and minting the shares to Receiver.
type TokenizedDepositIntent struct {
	Depositor *types.Address
	Assets    *big.Int
	Receiver  *types.Address
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewTokenizedDepositIntent(depositor *types.Address, assets *big.Int, receiver *types.Address, nonce, deadline *big.Int) *TokenizedDepositIntent {
	return &TokenizedDepositIntent{
		Depositor: depositor,
		Assets:    assets,
		Receiver:  receiver,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *TokenizedDepositIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Depositor == nil {
		return fmt.Errorf("%w: depositor is nil", bind.ErrInvalidRequest)
	}

	if p.Depositor.IsZero() {
		return fmt.Errorf("%w: depositor is the zero address", bind.ErrInvalidRequest)
	}

	if p.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Assets) {
		return fmt.Errorf("%w: %w: assets is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if p.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Depositor signs for p under domain.
func (p *TokenizedDepositIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedDepositIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: tokenizedDepositIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"depositor": p.Depositor,
		"assets":    p.Assets,
		"receiver":  p.Receiver,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "TokenizedDeposit", tokenizedDepositIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedDepositIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *TokenizedDepositIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: tokenizedDepositIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedDepositIntent: sign: %w", err)
	}

	return sig, nil
}

// tokenizedMintIntentTypes matches TokenizedMint's typehash.
var tokenizedMintIntentTypes = eip712.NewTypes("TokenizedMint",
	eip712.NewField("depositor", abi.Address.String()),
	eip712.NewField("shares", abi.Uint256.String()),
	eip712.NewField("receiver", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// TokenizedMintIntent is ITokenizationSpoke.TokenizedMint, minting Shares to Receiver and pulling their asset cost from Depositor, which must have approved the TokenizationSpoke.
type TokenizedMintIntent struct {
	Depositor *types.Address
	Shares    *big.Int
	Receiver  *types.Address
	Nonce     *big.Int
	Deadline  *big.Int
}

func NewTokenizedMintIntent(depositor *types.Address, shares *big.Int, receiver *types.Address, nonce, deadline *big.Int) *TokenizedMintIntent {
	return &TokenizedMintIntent{
		Depositor: depositor,
		Shares:    shares,
		Receiver:  receiver,
		Nonce:     nonce,
		Deadline:  deadline,
	}
}

func (p *TokenizedMintIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Depositor == nil {
		return fmt.Errorf("%w: depositor is nil", bind.ErrInvalidRequest)
	}

	if p.Depositor.IsZero() {
		return fmt.Errorf("%w: depositor is the zero address", bind.ErrInvalidRequest)
	}

	if p.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Shares) {
		return fmt.Errorf("%w: %w: shares is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if p.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Depositor signs for p under domain.
func (p *TokenizedMintIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedMintIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: tokenizedMintIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"depositor": p.Depositor,
		"shares":    p.Shares,
		"receiver":  p.Receiver,
		"nonce":     p.Nonce,
		"deadline":  p.Deadline,
	}

	h, err := eip712.Hash(domain, "TokenizedMint", tokenizedMintIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedMintIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *TokenizedMintIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: tokenizedMintIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedMintIntent: sign: %w", err)
	}

	return sig, nil
}

// tokenizedWithdrawIntentTypes matches TokenizedWithdraw's typehash.
var tokenizedWithdrawIntentTypes = eip712.NewTypes("TokenizedWithdraw",
	eip712.NewField("owner", abi.Address.String()),
	eip712.NewField("assets", abi.Uint256.String()),
	eip712.NewField("receiver", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// TokenizedWithdrawIntent is ITokenizationSpoke.TokenizedWithdraw, burning Owner's shares for Assets of the asset paid to Receiver.
type TokenizedWithdrawIntent struct {
	Owner    *types.Address
	Assets   *big.Int
	Receiver *types.Address
	Nonce    *big.Int
	Deadline *big.Int
}

func NewTokenizedWithdrawIntent(owner *types.Address, assets *big.Int, receiver *types.Address, nonce, deadline *big.Int) *TokenizedWithdrawIntent {
	return &TokenizedWithdrawIntent{
		Owner:    owner,
		Assets:   assets,
		Receiver: receiver,
		Nonce:    nonce,
		Deadline: deadline,
	}
}

func (p *TokenizedWithdrawIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if p.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	if p.Assets == nil {
		return fmt.Errorf("%w: assets is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Assets, 256) {
		return fmt.Errorf("%w: assets is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Assets) {
		return fmt.Errorf("%w: %w: assets is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if p.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Owner signs for p under domain.
func (p *TokenizedWithdrawIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedWithdrawIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: tokenizedWithdrawIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"owner":    p.Owner,
		"assets":   p.Assets,
		"receiver": p.Receiver,
		"nonce":    p.Nonce,
		"deadline": p.Deadline,
	}

	h, err := eip712.Hash(domain, "TokenizedWithdraw", tokenizedWithdrawIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedWithdrawIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *TokenizedWithdrawIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: tokenizedWithdrawIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedWithdrawIntent: sign: %w", err)
	}

	return sig, nil
}

// tokenizedRedeemIntentTypes matches TokenizedRedeem's typehash.
var tokenizedRedeemIntentTypes = eip712.NewTypes("TokenizedRedeem",
	eip712.NewField("owner", abi.Address.String()),
	eip712.NewField("shares", abi.Uint256.String()),
	eip712.NewField("receiver", abi.Address.String()),
	eip712.NewField("nonce", abi.Uint256.String()),
	eip712.NewField("deadline", abi.Uint256.String()),
)

// TokenizedRedeemIntent is ITokenizationSpoke.TokenizedRedeem, burning Shares of Owner and paying their asset value to Receiver.
type TokenizedRedeemIntent struct {
	Owner    *types.Address
	Shares   *big.Int
	Receiver *types.Address
	Nonce    *big.Int
	Deadline *big.Int
}

func NewTokenizedRedeemIntent(owner *types.Address, shares *big.Int, receiver *types.Address, nonce, deadline *big.Int) *TokenizedRedeemIntent {
	return &TokenizedRedeemIntent{
		Owner:    owner,
		Shares:   shares,
		Receiver: receiver,
		Nonce:    nonce,
		Deadline: deadline,
	}
}

func (p *TokenizedRedeemIntent) Validate() error {
	if p == nil {
		return fmt.Errorf("%w: params are nil", bind.ErrInvalidRequest)
	}

	if p.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	if p.Owner.IsZero() {
		return fmt.Errorf("%w: owner is the zero address", bind.ErrInvalidRequest)
	}

	if p.Shares == nil {
		return fmt.Errorf("%w: shares is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Shares, 256) {
		return fmt.Errorf("%w: shares is out of uint256 range", bind.ErrInvalidRequest)
	}

	if ops.BigIsZero(p.Shares) {
		return fmt.Errorf("%w: %w: shares is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
	}

	if p.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if p.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	if p.Nonce == nil {
		return fmt.Errorf("%w: nonce is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Nonce, 256) {
		return fmt.Errorf("%w: nonce is out of uint256 range", bind.ErrInvalidRequest)
	}

	if p.Deadline == nil {
		return fmt.Errorf("%w: deadline is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(p.Deadline, 256) {
		return fmt.Errorf("%w: deadline is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// Hash returns the EIP-712 digest Owner signs for p under domain.
func (p *TokenizedRedeemIntent) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedRedeemIntent: hash: %w", err)
	}

	if domain == nil {
		return nil, fmt.Errorf("aavev4: tokenizedRedeemIntent: hash: %w: domain is nil", bind.ErrInvalidRequest)
	}

	message := eip712.Message{
		"owner":    p.Owner,
		"shares":   p.Shares,
		"receiver": p.Receiver,
		"nonce":    p.Nonce,
		"deadline": p.Deadline,
	}

	h, err := eip712.Hash(domain, "TokenizedRedeem", tokenizedRedeemIntentTypes, message)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedRedeemIntent: hash: %w", err)
	}

	return h, nil
}

// Sign returns signer's signature over p's digest under domain, so pass LegacyBytes() as the call's signature.
func (p *TokenizedRedeemIntent) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := p.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("aavev4: tokenizedRedeemIntent: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("aavev4: tokenizedRedeemIntent: sign: %w", err)
	}

	return sig, nil
}

// TokenizedDepositWithSigRequest is depositWithSig(params, signature)'s input on the TokenizationSpoke Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type TokenizedDepositWithSigRequest struct {
	Contract  *types.Address
	Params    *TokenizedDepositIntent
	Signature []byte
}

func NewTokenizedDepositWithSigRequest(contract *types.Address, params *TokenizedDepositIntent, signature []byte) *TokenizedDepositWithSigRequest {
	return &TokenizedDepositWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *TokenizedDepositWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// TokenizedMintWithSigRequest is mintWithSig(params, signature)'s input on the TokenizationSpoke Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type TokenizedMintWithSigRequest struct {
	Contract  *types.Address
	Params    *TokenizedMintIntent
	Signature []byte
}

func NewTokenizedMintWithSigRequest(contract *types.Address, params *TokenizedMintIntent, signature []byte) *TokenizedMintWithSigRequest {
	return &TokenizedMintWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *TokenizedMintWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// TokenizedWithdrawWithSigRequest is withdrawWithSig(params, signature)'s input on the TokenizationSpoke Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type TokenizedWithdrawWithSigRequest struct {
	Contract  *types.Address
	Params    *TokenizedWithdrawIntent
	Signature []byte
}

func NewTokenizedWithdrawWithSigRequest(contract *types.Address, params *TokenizedWithdrawIntent, signature []byte) *TokenizedWithdrawWithSigRequest {
	return &TokenizedWithdrawWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *TokenizedWithdrawWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// TokenizedRedeemWithSigRequest is redeemWithSig(params, signature)'s input on the TokenizationSpoke Contract, where Signature is the signer's LegacyBytes() or an ERC-1271 signature.
type TokenizedRedeemWithSigRequest struct {
	Contract  *types.Address
	Params    *TokenizedRedeemIntent
	Signature []byte
}

func NewTokenizedRedeemWithSigRequest(contract *types.Address, params *TokenizedRedeemIntent, signature []byte) *TokenizedRedeemWithSigRequest {
	return &TokenizedRedeemWithSigRequest{
		Contract:  contract,
		Params:    params,
		Signature: signature,
	}
}

func (r *TokenizedRedeemWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if err := r.Params.Validate(); err != nil {
		return err
	}

	if len(r.Signature) == 0 {
		return fmt.Errorf("%w: signature is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositWithPermitRequest is depositWithPermit(assets, receiver, deadline, v, r, s)'s input on Contract, where Signature is the caller's ERC-2612 permit over Assets of the asset to Contract.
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

	if ops.BigIsZero(r.Assets) {
		return fmt.Errorf("%w: %w: assets is zero", bind.ErrInvalidRequest, ErrInvalidAmount)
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

	if r.Signature == nil || r.Signature.IsZero() {
		return fmt.Errorf("%w: signature is nil or empty", bind.ErrInvalidRequest)
	}

	return nil
}

// RenounceAllowanceRequest is renounceAllowance(owner)'s input on Contract, zeroing the share allowance Owner gave the caller.
type RenounceAllowanceRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewRenounceAllowanceRequest(contract, owner *types.Address) *RenounceAllowanceRequest {
	return &RenounceAllowanceRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *RenounceAllowanceRequest) Validate() error {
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

	return nil
}

// SetTokenizationSpokeImmutablesEvent is the SetTokenizationSpokeImmutables log a TokenizationSpoke emits once at deployment, with Contract the emitter.
type SetTokenizationSpokeImmutablesEvent struct {
	Contract *types.Address
	Hub      *types.Address
	AssetID  *big.Int
}

func NewSetTokenizationSpokeImmutablesEvent(contract, hub *types.Address, assetID *big.Int) *SetTokenizationSpokeImmutablesEvent {
	return &SetTokenizationSpokeImmutablesEvent{
		Contract: contract,
		Hub:      hub,
		AssetID:  assetID,
	}
}
