package calibur

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
)

const (
	caliburDomainName     = "Calibur"
	caliburDomainVersion  = "1.0.0"
	signedBatchedCallType = "SignedBatchedCall"
)

// RootKeyHash is the key hash of the account's own secp256k1 key (the EOA itself).
var RootKeyHash = [32]byte{}

var signedBatchedCallTypes = eip712.Types{
	signedBatchedCallType: {
		eip712.NewField("batchedCall", "BatchedCall"),
		eip712.NewField("nonce", abi.Uint256.String()),
		eip712.NewField("keyHash", abi.Bytes32.String()),
		eip712.NewField("executor", abi.Address.String()),
		eip712.NewField("deadline", abi.Uint256.String()),
	},
	"BatchedCall": {
		eip712.NewField("calls", "Call[]"),
		eip712.NewField("revertOnFailure", abi.Bool.String()),
	},
	"Call": {
		eip712.NewField("to", abi.Address.String()),
		eip712.NewField("value", abi.Uint256.String()),
		eip712.NewField("data", abi.Bytes.String()),
	},
}

// NewCaliburDomain returns the EIP-712 domain of account delegated to implementation, where saltPrefix is 0 until the account calls updateSalt.
func NewCaliburDomain(chainID *big.Int, account, implementation *types.Address, saltPrefix uint64) *eip712.Domain {
	var salt [32]byte
	new(big.Int).SetUint64(saltPrefix).FillBytes(salt[:12])
	copy(salt[12:], implementation.Bytes())
	return eip712.NewDomain(caliburDomainName, caliburDomainVersion, chainID, account, types.NewHashFromBytes(salt[:]))
}

// PackNonce returns the Calibur nonce for key (uint192) and seq: key<<64 | seq.
func PackNonce(key *big.Int, seq uint64) (*big.Int, error) {
	if key == nil || key.Sign() < 0 || key.BitLen() > 192 {
		return nil, fmt.Errorf("calibur: packNonce: %w: key must be a uint192", bind.ErrInvalidRequest)
	}
	return new(big.Int).Or(new(big.Int).Lsh(key, 64), new(big.Int).SetUint64(seq)), nil
}

// BatchedCall is Calibur's call batch, where RevertOnFailure reverts the whole batch on the first failing call.
type BatchedCall struct {
	Calls           []erc7821.Call
	RevertOnFailure bool
}

func NewBatchedCall(calls []erc7821.Call, revertOnFailure bool) *BatchedCall {
	return &BatchedCall{
		Calls:           calls,
		RevertOnFailure: revertOnFailure,
	}
}

// SignedBatchedCall is a batch signed by KeyHash for any submitter (nil or zero Executor) or only Executor, and a zero Deadline never expires.
type SignedBatchedCall struct {
	BatchedCall BatchedCall
	Nonce       *big.Int
	KeyHash     [32]byte
	Executor    *types.Address
	Deadline    *big.Int
}

func NewSignedBatchedCall(batchedCall BatchedCall, nonce *big.Int, keyHash [32]byte, executor *types.Address, deadline *big.Int) *SignedBatchedCall {
	return &SignedBatchedCall{
		BatchedCall: batchedCall,
		Nonce:       nonce,
		KeyHash:     keyHash,
		Executor:    executor,
		Deadline:    deadline,
	}
}

func (c *SignedBatchedCall) Validate() error {
	if c == nil {
		return fmt.Errorf("%w: signed batched call is nil", bind.ErrInvalidRequest)
	}

	if c.Nonce == nil || c.Nonce.Sign() < 0 || c.Nonce.BitLen() > 256 {
		return fmt.Errorf("%w: nonce must be a uint256", bind.ErrInvalidRequest)
	}

	if c.Deadline != nil && (c.Deadline.Sign() < 0 || c.Deadline.BitLen() > 256) {
		return fmt.Errorf("%w: deadline must be a uint256", bind.ErrInvalidRequest)
	}

	for i := range c.BatchedCall.Calls {
		if err := c.BatchedCall.Calls[i].Validate(); err != nil {
			return fmt.Errorf("calls[%d]: %w", i, err)
		}
	}

	return nil
}

// Hash returns the signable EIP-712 digest for c under domain.
func (c *SignedBatchedCall) Hash(domain *eip712.Domain) (*types.Hash, error) {
	if err := c.Validate(); err != nil {
		return nil, fmt.Errorf("calibur: signedBatchedCall: hash: %w", err)
	}

	calls := make([]eip712.Message, len(c.BatchedCall.Calls))
	for i, call := range c.BatchedCall.Calls {
		to := call.To
		if to == nil {
			to = types.ZeroAddress()
		}
		value := call.Value
		if value == nil {
			value = new(big.Int)
		}
		data := call.Data
		if data == nil {
			data = []byte{}
		}
		calls[i] = eip712.Message{"to": to, "value": value, "data": data}
	}

	executor := c.Executor
	if executor == nil {
		executor = types.ZeroAddress()
	}
	deadline := c.Deadline
	if deadline == nil {
		deadline = new(big.Int)
	}

	message := eip712.Message{
		"batchedCall": eip712.Message{"calls": calls, "revertOnFailure": c.BatchedCall.RevertOnFailure},
		"nonce":       c.Nonce,
		"keyHash":     c.KeyHash[:],
		"executor":    executor,
		"deadline":    deadline,
	}

	h, err := eip712.Hash(domain, signedBatchedCallType, signedBatchedCallTypes, message)
	if err != nil {
		return nil, fmt.Errorf("calibur: signedBatchedCall: hash: %w", err)
	}
	return h, nil
}

// Sign returns signer's signature over c's EIP-712 digest under domain, so wrap LegacyBytes() with WrapSignature for execute.
func (c *SignedBatchedCall) Sign(domain *eip712.Domain, signer core.Signer) (*types.Signature, error) {
	digest, err := c.Hash(domain)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("calibur: signedBatchedCall: sign: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("calibur: signedBatchedCall: sign: %w", err)
	}
	return sig, nil
}

// ExecuteSignedRequest is execute(signedBatchedCall, wrappedSignature)'s input on the delegated Account.
type ExecuteSignedRequest struct {
	Account           *types.Address
	SignedBatchedCall *SignedBatchedCall
	WrappedSignature  []byte
}

func NewExecuteSignedRequest(account *types.Address, signedBatchedCall *SignedBatchedCall, wrappedSignature []byte) *ExecuteSignedRequest {
	return &ExecuteSignedRequest{
		Account:           account,
		SignedBatchedCall: signedBatchedCall,
		WrappedSignature:  wrappedSignature,
	}
}

func (r *ExecuteSignedRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	if len(r.WrappedSignature) == 0 {
		return fmt.Errorf("%w: wrapped signature is empty", bind.ErrInvalidRequest)
	}

	return r.SignedBatchedCall.Validate()
}

// GetSeqRequest is getSeq(key)'s input on the delegated Account.
type GetSeqRequest struct {
	Account *types.Address
	Key     *big.Int
}

func NewGetSeqRequest(account *types.Address, key *big.Int) *GetSeqRequest {
	return &GetSeqRequest{
		Account: account,
		Key:     key,
	}
}

func (r *GetSeqRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	if r.Key == nil || r.Key.Sign() < 0 || r.Key.BitLen() > 192 {
		return fmt.Errorf("%w: key must be a uint192", bind.ErrInvalidRequest)
	}

	return nil
}

// DomainSeparatorRequest is domainSeparator()'s input on Account.
type DomainSeparatorRequest struct {
	Account *types.Address
}

func NewDomainSeparatorRequest(account *types.Address) *DomainSeparatorRequest {
	return &DomainSeparatorRequest{
		Account: account,
	}
}

func (r *DomainSeparatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}
