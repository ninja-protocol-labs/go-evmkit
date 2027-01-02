package gsm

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

// EIP-712 domain of the WithSig trades.
const (
	DomainName    = "GSM"
	DomainVersion = "1"
)

// EIP-712 names of the WithSig structs and their fields.
const (
	buyAssetWithSigType  = "BuyAssetWithSig"
	sellAssetWithSigType = "SellAssetWithSig"
	originatorName       = "originator"
	minAmountName        = "minAmount"
	maxAmountName        = "maxAmount"
	receiverName         = "receiver"
	nonceName            = "nonce"
	deadlineName         = "deadline"
)

var (
	buyAssetWithSigTypes = eip712.NewTypes(buyAssetWithSigType,
		eip712.NewField(originatorName, abi.Address.String()),
		eip712.NewField(minAmountName, abi.Uint256.String()),
		eip712.NewField(receiverName, abi.Address.String()),
		eip712.NewField(nonceName, abi.Uint256.String()),
		eip712.NewField(deadlineName, abi.Uint256.String()),
	)
	sellAssetWithSigTypes = eip712.NewTypes(sellAssetWithSigType,
		eip712.NewField(originatorName, abi.Address.String()),
		eip712.NewField(maxAmountName, abi.Uint256.String()),
		eip712.NewField(receiverName, abi.Address.String()),
		eip712.NewField(nonceName, abi.Uint256.String()),
		eip712.NewField(deadlineName, abi.Uint256.String()),
	)
)

// NewDomain returns the EIP-712 domain of the GSM at gsm on chainID.
func NewDomain(chainID *big.Int, gsm *types.Address) *eip712.Domain {
	return eip712.NewDomain(DomainName, DomainVersion, chainID, gsm, nil)
}

// BuyAssetWithSig is the struct an originator signs so anyone can send buyAssetWithSig for them, with Nonce from nonces(originator).
type BuyAssetWithSig struct {
	Originator *types.Address
	MinAmount  *big.Int
	Receiver   *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewBuyAssetWithSig(originator *types.Address, minAmount *big.Int, receiver *types.Address, nonce, deadline *big.Int) *BuyAssetWithSig {
	return &BuyAssetWithSig{
		Originator: originator,
		MinAmount:  minAmount,
		Receiver:   receiver,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

// Hash returns the EIP-712 digest of b under domain.
func (b *BuyAssetWithSig) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if b == nil {
		return nil, fmt.Errorf("gsm: hash: %w: buyAssetWithSig is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		originatorName: b.Originator,
		minAmountName:  b.MinAmount,
		receiverName:   b.Receiver,
		nonceName:      b.Nonce,
		deadlineName:   b.Deadline,
	}

	h, err := eip712.Hash(domain, buyAssetWithSigType, buyAssetWithSigTypes, message)
	if err != nil {
		return nil, fmt.Errorf("gsm: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over b's EIP-712 digest under domain, which the signer must be b.Originator for.
func (b *BuyAssetWithSig) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := b.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("gsm: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("gsm: sign: %w", err)
	}
	return sig, nil
}

// SellAssetWithSig is the struct an originator signs so anyone can send sellAssetWithSig for them, with Nonce from nonces(originator).
type SellAssetWithSig struct {
	Originator *types.Address
	MaxAmount  *big.Int
	Receiver   *types.Address
	Nonce      *big.Int
	Deadline   *big.Int
}

func NewSellAssetWithSig(originator *types.Address, maxAmount *big.Int, receiver *types.Address, nonce, deadline *big.Int) *SellAssetWithSig {
	return &SellAssetWithSig{
		Originator: originator,
		MaxAmount:  maxAmount,
		Receiver:   receiver,
		Nonce:      nonce,
		Deadline:   deadline,
	}
}

// Hash returns the EIP-712 digest of s under domain.
func (s *SellAssetWithSig) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if s == nil {
		return nil, fmt.Errorf("gsm: hash: %w: sellAssetWithSig is nil", bind.ErrInvalidRequest)
	}

	message := map[string]any{
		originatorName: s.Originator,
		maxAmountName:  s.MaxAmount,
		receiverName:   s.Receiver,
		nonceName:      s.Nonce,
		deadlineName:   s.Deadline,
	}

	h, err := eip712.Hash(domain, sellAssetWithSigType, sellAssetWithSigTypes, message)
	if err != nil {
		return nil, fmt.Errorf("gsm: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over s's EIP-712 digest under domain, which the signer must be s.Originator for.
func (s *SellAssetWithSig) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := s.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("gsm: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("gsm: sign: %w", err)
	}
	return sig, nil
}

// GSMRequest targets a view without arguments on Contract.
type GSMRequest struct {
	Contract *types.Address
}

func NewGSMRequest(contract *types.Address) *GSMRequest {
	return &GSMRequest{
		Contract: contract,
	}
}

func (r *GSMRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NoncesRequest is nonces(owner)'s input on Contract.
type NoncesRequest struct {
	Contract *types.Address
	Owner    *types.Address
}

func NewNoncesRequest(contract, owner *types.Address) *NoncesRequest {
	return &NoncesRequest{
		Contract: contract,
		Owner:    owner,
	}
}

func (r *NoncesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Owner == nil {
		return fmt.Errorf("%w: owner is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// QuoteRequest is a quote view's input on Contract: the GHO or underlying Amount to price.
type QuoteRequest struct {
	Contract *types.Address
	Amount   *big.Int
}

func NewQuoteRequest(contract *types.Address, amount *big.Int) *QuoteRequest {
	return &QuoteRequest{
		Contract: contract,
		Amount:   amount,
	}
}

func (r *QuoteRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// SwapRequest is buyAsset(minAmount, receiver) or sellAsset(maxAmount, receiver)'s input on Contract, with Amount in underlying units.
type SwapRequest struct {
	Contract *types.Address
	Amount   *big.Int
	Receiver *types.Address
}

func NewSwapRequest(contract *types.Address, amount *big.Int, receiver *types.Address) *SwapRequest {
	return &SwapRequest{
		Contract: contract,
		Amount:   amount,
		Receiver: receiver,
	}
}

func (r *SwapRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.Receiver == nil {
		return fmt.Errorf("%w: receiver is nil", bind.ErrInvalidRequest)
	}

	if r.Receiver.IsZero() {
		return fmt.Errorf("%w: receiver is the zero address", bind.ErrInvalidRequest)
	}

	return nil
}

// SwapWithSigRequest is buyAssetWithSig or sellAssetWithSig's input on Contract, where Signature is Originator's over the matching WithSig struct.
type SwapWithSigRequest struct {
	Contract   *types.Address
	Originator *types.Address
	Amount     *big.Int
	Receiver   *types.Address
	Deadline   *big.Int
	Signature  *types.Signature
}

func NewSwapWithSigRequest(contract, originator *types.Address, amount *big.Int, receiver *types.Address, deadline *big.Int, signature *types.Signature) *SwapWithSigRequest {
	return &SwapWithSigRequest{
		Contract:   contract,
		Originator: originator,
		Amount:     amount,
		Receiver:   receiver,
		Deadline:   deadline,
		Signature:  signature,
	}
}

func (r *SwapWithSigRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Originator == nil {
		return fmt.Errorf("%w: originator is nil", bind.ErrInvalidRequest)
	}

	if r.Originator.IsZero() {
		return fmt.Errorf("%w: originator is the zero address", bind.ErrInvalidRequest)
	}

	if r.Amount == nil {
		return fmt.Errorf("%w: amount is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.Amount, 256) {
		return fmt.Errorf("%w: amount is out of uint256 range", bind.ErrInvalidRequest)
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

// Quote is a quote view's result: the underlying and total GHO of the trade, the GHO before the fee, and the fee in GHO.
type Quote struct {
	AssetAmount *big.Int
	GhoAmount   *big.Int
	GrossAmount *big.Int
	Fee         *big.Int
}

func NewQuote(assetAmount, ghoAmount, grossAmount, fee *big.Int) *Quote {
	return &Quote{
		AssetAmount: assetAmount,
		GhoAmount:   ghoAmount,
		GrossAmount: grossAmount,
		Fee:         fee,
	}
}

// Swap is a trade's result: the underlying moved and the GHO the user paid on a buy or got on a sell.
type Swap struct {
	AssetAmount *big.Int
	GhoAmount   *big.Int
}

func NewSwap(assetAmount, ghoAmount *big.Int) *Swap {
	return &Swap{
		AssetAmount: assetAmount,
		GhoAmount:   ghoAmount,
	}
}

// Backing is getCurrentBacking's result: the GHO value of the held underlying above or below the GHO drawn, one of them zero.
type Backing struct {
	Excess  *big.Int
	Deficit *big.Int
}

func NewBacking(excess, deficit *big.Int) *Backing {
	return &Backing{
		Excess:  excess,
		Deficit: deficit,
	}
}
