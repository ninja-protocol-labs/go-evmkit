package core

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/core/rlp"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

var (
	_ Transaction = (*LegacyTx)(nil)
	_ Transaction = (*DynamicFeeTx)(nil)
	_ Transaction = (*SetCodeTx)(nil)
)

var (
	// ErrUnsigned is returned when a transaction has no Signature.
	ErrUnsigned = errors.New("core: transaction is unsigned")

	// ErrInvalidTxType is returned for an empty encoding or a type other than 0, 2 or 4,
	// or one that does not match the receiver.
	ErrInvalidTxType = errors.New("core: invalid transaction type")

	// ErrInvalidInteger is returned for an integer field that is negative or above 256 bits.
	ErrInvalidInteger = errors.New("core: integer field must be an unsigned 256-bit integer")

	// ErrInvalidTransaction is returned for a structurally invalid transaction.
	ErrInvalidTransaction = errors.New("core: invalid transaction")

	// ErrTipAboveFeeCap is returned when a type-2 or type-4 transaction's GasTipCap exceeds its GasFeeCap.
	ErrTipAboveFeeCap = errors.New("core: max priority fee per gas higher than max fee per gas")

	// ErrNonceMax is returned for a tx nonce of 2^64-1, which EIP-2681 makes invalid.
	ErrNonceMax = errors.New("nonce 2^64-1 is invalid (EIP-2681)")

	// ErrAuthorizationNonceMax is returned for an authorization nonce of 2^64-1, which EIP-7702 never applies.
	ErrAuthorizationNonceMax = errors.New("authorization nonce 2^64-1 is never applied")

	// ErrAuthorizationNonce is returned when the sender's own authorizations do not carry nonce+1, nonce+2, … in list order.
	ErrAuthorizationNonce = errors.New("self-sponsored authorization nonce must follow the tx nonce and earlier self authorizations")
)

// authorizationMagic prefixes the EIP-7702 authorization signing payload.
const authorizationMagic byte = 0x05

var (
	bigTwo      = big.NewInt(2)
	eip155VBase = big.NewInt(35)
)

// TxType is the EIP-2718 transaction type byte.
type TxType byte

const (
	// LegacyTxType is the pre-EIP-2718 transaction, protected by EIP-155.
	LegacyTxType TxType = 0x00
	// DynamicFeeTxType is the EIP-1559 transaction.
	DynamicFeeTxType TxType = 0x02
	// SetCodeTxType is the EIP-7702 transaction.
	SetCodeTxType TxType = 0x04
)

// Transaction is implemented by *LegacyTx, *DynamicFeeTx and *SetCodeTx.
type Transaction interface {
	Type() TxType
	// SigningPayload returns the bytes SigningHash hashes; OP Stack fee oracles price this unsigned encoding.
	SigningPayload() ([]byte, error)
	// SigningHash returns the digest to sign, ignoring Signature.
	SigningHash() (*types.Hash, error)
	// Sign signs SigningHash and stores the result in Signature.
	Sign(Signer) error
	// Hash returns keccak256 of the signed encoding.
	Hash() (*types.Hash, error)
	// EncodeRLP returns the signed wire encoding, or ErrUnsigned.
	EncodeRLP() ([]byte, error)
	// DecodeRLP parses a signed wire encoding, including Signature.
	DecodeRLP([]byte) error
	// Sender recovers the signer's address.
	Sender() (*types.Address, error)
	// Gas returns GasLimit.
	Gas() uint64
	// AddressNonce returns Nonce.
	AddressNonce() uint64
	// Amount returns a copy of Value, treating nil as 0.
	Amount() *big.Int
	// Chain returns a copy of ChainID, treating nil as 0; 0 means an unprotected legacy tx bound to no chain.
	Chain() *big.Int
	// MaxFee returns GasLimit × the per-gas price cap (nil prices count as 0); it excludes value and any L1 data or operator fee charged outside gas.
	MaxFee() *big.Int
	// Validate rejects what signing would (out-of-range numbers, tip above fee cap, a type-4 tx without To) and nonces that can never apply when sender sends the tx; a nil sender skips the type-4 self-sponsored order check.
	Validate(sender *types.Address) error
}

// DecodeTransaction parses a signed transaction, choosing its type from the first byte.
func DecodeTransaction(raw []byte) (Transaction, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("%w: empty encoding", ErrInvalidTxType)
	}

	var tx Transaction
	switch first := raw[0]; {
	case first >= 0xc0:
		tx = new(LegacyTx)
	case first == byte(DynamicFeeTxType):
		tx = new(DynamicFeeTx)
	case first == byte(SetCodeTxType):
		tx = new(SetCodeTx)
	default:
		return nil, fmt.Errorf("%w: first byte 0x%02x", ErrInvalidTxType, first)
	}

	if err := tx.DecodeRLP(raw); err != nil {
		return nil, err
	}
	return tx, nil
}

// AccessTuple is an EIP-2930 access list entry.
type AccessTuple struct {
	Address     *types.Address
	StorageKeys []types.Hash
}

// AccessList is an EIP-2930 access list.
type AccessList []AccessTuple

// NewAccessList returns an access list holding tuples.
func NewAccessList(tuples ...AccessTuple) AccessList {
	return tuples
}

// With appends an entry for address with keys and returns the list.
func (al AccessList) With(address *types.Address, keys ...types.Hash) AccessList {
	return append(al, AccessTuple{Address: address, StorageKeys: keys})
}

// MarshalJSON encodes al in the JSON-RPC shape [{"address", "storageKeys"}, ...].
func (al AccessList) MarshalJSON() ([]byte, error) {
	type tuple struct {
		Address     string   `json:"address"`
		StorageKeys []string `json:"storageKeys"`
	}
	out := make([]tuple, len(al))
	for i, t := range al {
		if t.Address == nil {
			return nil, fmt.Errorf("%w: access list entry %d has no address", ErrInvalidTransaction, i)
		}
		keys := make([]string, len(t.StorageKeys))
		for j := range t.StorageKeys {
			keys[j] = t.StorageKeys[j].String()
		}
		out[i] = tuple{Address: t.Address.String(), StorageKeys: keys}
	}
	return json.Marshal(out)
}

// DecodeAccessList decodes the JSON-RPC shape [{"address", "storageKeys"}, ...]; null and [] give nil.
func DecodeAccessList(data []byte) (AccessList, error) {
	var j []struct {
		Address     *string  `json:"address"`
		StorageKeys []string `json:"storageKeys"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return nil, fmt.Errorf("core: accessList: %w", err)
	}
	var out AccessList
	for i := range j {
		if j[i].Address == nil {
			return nil, fmt.Errorf("core: accessList[%d]: missing address", i)
		}
		address, err := types.NewAddressFromHex(*j[i].Address)
		if err != nil {
			return nil, fmt.Errorf("core: accessList[%d]: address: %w", i, err)
		}
		tuple := AccessTuple{Address: address}
		for k, keyHex := range j[i].StorageKeys {
			key, err := types.NewHashFromHex(keyHex)
			if err != nil {
				return nil, fmt.Errorf("core: accessList[%d].storageKeys[%d]: %w", i, k, err)
			}
			tuple.StorageKeys = append(tuple.StorageKeys, *key)
		}
		out = append(out, tuple)
	}
	return out, nil
}

// Copy returns a deep copy of al, or nil.
func (al AccessList) Copy() AccessList {
	if al == nil {
		return nil
	}
	out := make(AccessList, len(al))
	for i, tuple := range al {
		out[i].StorageKeys = slices.Clone(tuple.StorageKeys)
		if tuple.Address != nil {
			out[i].Address = tuple.Address.Copy()
		}
	}
	return out
}

// Authorization is an EIP-7702 authorization. A ChainID of 0 is valid on every chain; a nil ChainID is rejected, never read as 0.
type Authorization struct {
	ChainID   *big.Int
	Address   *types.Address
	Nonce     uint64
	Signature *types.Signature
}

// NewAuthorization returns an unsigned authorization holding copies of chainID and delegate; nil inputs stay nil.
func NewAuthorization(chainID *big.Int, delegate *types.Address, nonce uint64) *Authorization {
	auth := &Authorization{
		Nonce: nonce,
	}
	if chainID != nil {
		auth.ChainID = new(big.Int).Set(chainID)
	}
	if delegate != nil {
		auth.Address = delegate.Copy()
	}
	return auth
}

func (a *Authorization) validate() error {
	if a.ChainID == nil {
		return fmt.Errorf("%w: authorization has no chainId; use 0 to allow every chain", ErrInvalidTransaction)
	}
	if err := checkUint256(a.ChainID); err != nil {
		return fmt.Errorf("chainId: %w", err)
	}
	if a.Address == nil {
		return fmt.Errorf("%w: authorization has no address", ErrInvalidTransaction)
	}
	return nil
}

// SigningHash returns keccak256(0x05 || rlp([chainId, address, nonce])).
func (a *Authorization) SigningHash() (*types.Hash, error) {
	if err := a.validate(); err != nil {
		return nil, err
	}
	enc, err := rlp.Encode(&rlp.AuthorizationSigRLP{
		ChainID: rlp.BigOrZero(a.ChainID),
		Address: *rlp.FromAddress(a.Address),
		Nonce:   a.Nonce,
	})
	if err != nil {
		return nil, fmt.Errorf("core: authorization signing hash: %w", err)
	}
	return Keccak256(append([]byte{authorizationMagic}, enc...)), nil
}

func (a *Authorization) Sign(s Signer) error {
	digest, err := a.SigningHash()
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("core: sign authorization: %w", ErrSignerUnset)
	}
	sig, err := s.Sign(digest)
	if err != nil {
		return fmt.Errorf("core: sign authorization: %w", err)
	}
	a.SetSignature(sig)
	return nil
}

// Authority recovers the address that signed the authorization.
func (a *Authorization) Authority() (*types.Address, error) {
	return recoverSigner(a.Signature, a.SigningHash)
}

// SetSignature attaches sig, e.g. one produced by an external signer over SigningHash.
func (a *Authorization) SetSignature(sig *types.Signature) {
	a.Signature = sig
}

// AuthorizationList is an EIP-7702 authorization list.
type AuthorizationList []Authorization

// NewAuthorizationList returns an authorization list holding auths.
func NewAuthorizationList(auths ...Authorization) AuthorizationList {
	return auths
}

// With appends auth and returns the list.
func (al AuthorizationList) With(auth Authorization) AuthorizationList {
	return append(al, auth)
}

// MarshalJSON encodes al in the JSON-RPC shape [{"chainId", "address", "nonce", "yParity", "r", "s"}, ...]; every entry must be signed.
func (al AuthorizationList) MarshalJSON() ([]byte, error) {
	type auth struct {
		ChainID string `json:"chainId"`
		Address string `json:"address"`
		Nonce   string `json:"nonce"`
		YParity string `json:"yParity"`
		R       string `json:"r"`
		S       string `json:"s"`
	}
	out := make([]auth, len(al))
	for i, a := range al {
		if err := a.validate(); err != nil {
			return nil, fmt.Errorf("authorization %d: %w", i, err)
		}
		if a.Signature.IsZero() {
			return nil, fmt.Errorf("authorization %d: %w", i, ErrUnsigned)
		}
		yParity, err := rlp.RecoveryID(a.Signature)
		if err != nil {
			return nil, fmt.Errorf("authorization %d: %w", i, err)
		}
		chainID, err := encoding.Hex.EncodeBig(a.ChainID)
		if err != nil {
			return nil, fmt.Errorf("authorization %d: chainId: %w", i, err)
		}
		r, err := encoding.Hex.EncodeBig(a.Signature.R())
		if err != nil {
			return nil, fmt.Errorf("authorization %d: r: %w", i, err)
		}
		sv, err := encoding.Hex.EncodeBig(a.Signature.S())
		if err != nil {
			return nil, fmt.Errorf("authorization %d: s: %w", i, err)
		}
		out[i] = auth{
			ChainID: chainID,
			Address: a.Address.String(),
			Nonce:   encoding.Hex.EncodeUint64(a.Nonce),
			YParity: encoding.Hex.EncodeUint64(uint64(yParity)),
			R:       r,
			S:       sv,
		}
	}
	return json.Marshal(out)
}

// Copy returns a copy of al with independent chain ids, addresses and signatures, or nil.
func (al AuthorizationList) Copy() AuthorizationList {
	if al == nil {
		return nil
	}
	out := make(AuthorizationList, len(al))
	for i, a := range al {
		out[i] = *NewAuthorization(a.ChainID, a.Address, a.Nonce)
		out[i].SetSignature(a.Signature.Copy())
	}
	return out
}

// LegacyTx is a type 0 transaction. A ChainID of 0 means no EIP-155 replay protection.
type LegacyTx struct {
	ChainID  *big.Int
	Nonce    uint64
	GasPrice *big.Int
	GasLimit uint64
	To       *types.Address
	Value    *big.Int
	Data     []byte

	Signature *types.Signature // nil until signed
}

func (*LegacyTx) Type() TxType {
	return LegacyTxType
}

// Copy returns an independent copy of tx, signature included, or nil when tx is nil.
func (tx *LegacyTx) Copy() *LegacyTx {
	if tx == nil {
		return nil
	}

	cp := &LegacyTx{
		Nonce:     tx.Nonce,
		GasLimit:  tx.GasLimit,
		Data:      slices.Clone(tx.Data),
		Signature: tx.Signature.Copy(),
	}

	if tx.ChainID != nil {
		cp.ChainID = new(big.Int).Set(tx.ChainID)
	}
	if tx.To != nil {
		cp.To = tx.To.Copy()
	}
	if tx.Value != nil {
		cp.Value = new(big.Int).Set(tx.Value)
	}
	if tx.GasPrice != nil {
		cp.GasPrice = new(big.Int).Set(tx.GasPrice)
	}
	return cp
}

func (tx *LegacyTx) validate() error {
	if err := checkUint256(tx.ChainID); err != nil {
		return fmt.Errorf("chainId: %w", err)
	}
	if err := checkUint256(tx.GasPrice); err != nil {
		return fmt.Errorf("gasPrice: %w", err)
	}
	if err := checkUint256(tx.Value); err != nil {
		return fmt.Errorf("value: %w", err)
	}
	return nil
}

// SigningPayload returns rlp([nonce, gasPrice, gasLimit, to, value, data, chainId, 0, 0]),
// without the last three fields when ChainID is 0.
func (tx *LegacyTx) SigningPayload() ([]byte, error) {
	if err := tx.validate(); err != nil {
		return nil, err
	}
	chainID := rlp.BigOrZero(tx.ChainID)

	var payload any
	if chainID.Sign() == 0 {
		payload = &rlp.LegacyUnprotectedRLP{
			Nonce:    tx.Nonce,
			GasPrice: rlp.BigOrZero(tx.GasPrice),
			GasLimit: tx.GasLimit,
			To:       rlp.FromAddress(tx.To),
			Value:    rlp.BigOrZero(tx.Value),
			Data:     tx.Data,
		}
	} else {
		payload = &rlp.LegacyProtectedRLP{
			Nonce:    tx.Nonce,
			GasPrice: rlp.BigOrZero(tx.GasPrice),
			GasLimit: tx.GasLimit,
			To:       rlp.FromAddress(tx.To),
			Value:    rlp.BigOrZero(tx.Value),
			Data:     tx.Data,
			ChainID:  chainID,
		}
	}

	enc, err := rlp.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("core: legacy tx signing payload: %w", err)
	}
	return enc, nil
}

// SigningHash returns keccak256(SigningPayload()).
func (tx *LegacyTx) SigningHash() (*types.Hash, error) {
	payload, err := tx.SigningPayload()
	if err != nil {
		return nil, err
	}
	return Keccak256(payload), nil
}

func (tx *LegacyTx) Sign(s Signer) error {
	digest, err := tx.SigningHash()
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("core: sign legacy tx: %w", ErrSignerUnset)
	}
	sig, err := s.Sign(digest)
	if err != nil {
		return fmt.Errorf("core: sign legacy tx: %w", err)
	}
	tx.Signature = sig
	return nil
}

// EncodeRLP returns rlp([nonce, gasPrice, gasLimit, to, value, data, v, r, s]),
// with v = chainId*2 + 35 + recoveryId, or 27 + recoveryId when ChainID is 0.
func (tx *LegacyTx) EncodeRLP() ([]byte, error) {
	if tx.Signature.IsZero() {
		return nil, ErrUnsigned
	}
	if err := tx.validate(); err != nil {
		return nil, err
	}
	if _, err := rlp.RecoveryID(tx.Signature); err != nil {
		return nil, err
	}

	chainID := rlp.BigOrZero(tx.ChainID)
	v := tx.Signature.LegacyV()
	if chainID.Sign() != 0 {
		v = tx.Signature.EIP155V(chainID)
	}

	enc, err := rlp.Encode(rlp.LegacySignedRLP{
		Nonce:    tx.Nonce,
		GasPrice: rlp.BigOrZero(tx.GasPrice),
		GasLimit: tx.GasLimit,
		To:       rlp.FromAddress(tx.To),
		Value:    rlp.BigOrZero(tx.Value),
		Data:     tx.Data,
		V:        v,
		R:        tx.Signature.R(),
		S:        tx.Signature.S(),
	})
	if err != nil {
		return nil, fmt.Errorf("core: encode legacy tx: %w", err)
	}
	return enc, nil
}

func (tx *LegacyTx) Hash() (*types.Hash, error) {
	enc, err := tx.EncodeRLP()
	if err != nil {
		return nil, err
	}
	return Keccak256(enc), nil
}

// DecodeRLP parses a signed legacy transaction. v of 27 or 28 means ChainID 0;
// otherwise ChainID is (v - 35) / 2.
func (tx *LegacyTx) DecodeRLP(data []byte) error {
	var dec rlp.LegacySignedRLP
	if err := rlp.Decode(data, &dec); err != nil {
		return fmt.Errorf("core: decode legacy tx: %w", err)
	}

	chainID := new(big.Int)
	var recID byte
	switch {
	case dec.V.IsUint64() && (dec.V.Uint64() == 27 || dec.V.Uint64() == 28):
		recID = byte(dec.V.Uint64() - 27)
	case dec.V.Cmp(eip155VBase) >= 0:
		rest := new(big.Int).Sub(dec.V, eip155VBase)
		var odd *big.Int
		chainID, odd = new(big.Int).DivMod(rest, bigTwo, new(big.Int))
		recID = byte(odd.Uint64())
		if chainID.Sign() == 0 {
			return fmt.Errorf("core: decode legacy tx: invalid v %s", dec.V)
		}
	default:
		return fmt.Errorf("core: decode legacy tx: invalid v %s", dec.V)
	}

	sig, err := rlp.SignatureFromRS(dec.R, dec.S, recID)
	if err != nil {
		return fmt.Errorf("core: decode legacy tx: %w", err)
	}

	decoded := LegacyTx{
		ChainID:   chainID,
		Nonce:     dec.Nonce,
		GasPrice:  dec.GasPrice,
		GasLimit:  dec.GasLimit,
		To:        rlp.ToAddress(dec.To),
		Value:     dec.Value,
		Data:      dec.Data,
		Signature: sig,
	}
	if err := decoded.validate(); err != nil {
		return fmt.Errorf("core: decode legacy tx: %w", err)
	}
	*tx = decoded
	return nil
}

// Sender recovers the signer's address.
func (tx *LegacyTx) Sender() (*types.Address, error) {
	return recoverSigner(tx.Signature, tx.SigningHash)
}

// Gas returns GasLimit.
func (tx *LegacyTx) Gas() uint64 {
	return tx.GasLimit
}

// AddressNonce returns Nonce.
func (tx *LegacyTx) AddressNonce() uint64 {
	return tx.Nonce
}

// Validate fails on fields SigningPayload rejects and with ErrNonceMax for a nonce of 2^64-1.
func (tx *LegacyTx) Validate(_ *types.Address) error {
	if tx.Nonce == math.MaxUint64 {
		return ErrNonceMax
	}
	return tx.validate()
}

// Amount returns a copy of Value, treating nil as 0.
func (tx *LegacyTx) Amount() *big.Int {
	return new(big.Int).Set(rlp.BigOrZero(tx.Value))
}

// Chain returns a copy of ChainID, treating nil as 0.
func (tx *LegacyTx) Chain() *big.Int {
	return new(big.Int).Set(rlp.BigOrZero(tx.ChainID))
}

// MaxFee returns GasLimit * GasPrice, treating a nil GasPrice as 0.
func (tx *LegacyTx) MaxFee() *big.Int {
	return new(big.Int).Mul(new(big.Int).SetUint64(tx.GasLimit), rlp.BigOrZero(tx.GasPrice))
}

// DynamicFeeTx is a type 2 (EIP-1559) transaction.
type DynamicFeeTx struct {
	ChainID    *big.Int
	Nonce      uint64
	GasTipCap  *big.Int // maxPriorityFeePerGas
	GasFeeCap  *big.Int // maxFeePerGas
	GasLimit   uint64
	To         *types.Address
	Value      *big.Int
	Data       []byte
	AccessList AccessList

	Signature *types.Signature // nil until signed
}

func (*DynamicFeeTx) Type() TxType {
	return DynamicFeeTxType
}

// Copy returns an independent copy of tx, signature included, or nil when tx is nil.
func (tx *DynamicFeeTx) Copy() *DynamicFeeTx {
	if tx == nil {
		return nil
	}

	cp := &DynamicFeeTx{
		Nonce:      tx.Nonce,
		GasLimit:   tx.GasLimit,
		Data:       slices.Clone(tx.Data),
		AccessList: tx.AccessList.Copy(),
		Signature:  tx.Signature.Copy(),
	}

	if tx.ChainID != nil {
		cp.ChainID = new(big.Int).Set(tx.ChainID)
	}
	if tx.To != nil {
		cp.To = tx.To.Copy()
	}
	if tx.Value != nil {
		cp.Value = new(big.Int).Set(tx.Value)
	}
	if tx.GasTipCap != nil {
		cp.GasTipCap = new(big.Int).Set(tx.GasTipCap)
	}
	if tx.GasFeeCap != nil {
		cp.GasFeeCap = new(big.Int).Set(tx.GasFeeCap)
	}
	return cp
}

func (tx *DynamicFeeTx) validate() error {
	if err := checkUint256(tx.ChainID); err != nil {
		return fmt.Errorf("chainId: %w", err)
	}
	if err := checkUint256(tx.GasTipCap); err != nil {
		return fmt.Errorf("gasTipCap: %w", err)
	}
	if err := checkUint256(tx.GasFeeCap); err != nil {
		return fmt.Errorf("gasFeeCap: %w", err)
	}
	if rlp.BigOrZero(tx.GasTipCap).Cmp(rlp.BigOrZero(tx.GasFeeCap)) > 0 {
		return fmt.Errorf("%w: tip %s, fee cap %s", ErrTipAboveFeeCap, rlp.BigOrZero(tx.GasTipCap), rlp.BigOrZero(tx.GasFeeCap))
	}
	if err := checkUint256(tx.Value); err != nil {
		return fmt.Errorf("value: %w", err)
	}
	return nil
}

func (tx *DynamicFeeTx) unsignedRLP() (*rlp.DynamicFeeRLP, error) {
	if err := tx.validate(); err != nil {
		return nil, err
	}
	accessList, err := accessListToRLP(tx.AccessList)
	if err != nil {
		return nil, err
	}
	return &rlp.DynamicFeeRLP{
		ChainID:    rlp.BigOrZero(tx.ChainID),
		Nonce:      tx.Nonce,
		GasTipCap:  rlp.BigOrZero(tx.GasTipCap),
		GasFeeCap:  rlp.BigOrZero(tx.GasFeeCap),
		GasLimit:   tx.GasLimit,
		To:         rlp.FromAddress(tx.To),
		Value:      rlp.BigOrZero(tx.Value),
		Data:       tx.Data,
		AccessList: accessList,
	}, nil
}

// SigningPayload returns 0x02 || rlp([chainId, nonce, gasTipCap, gasFeeCap, gasLimit, to, value, data, accessList]).
func (tx *DynamicFeeTx) SigningPayload() ([]byte, error) {
	payload, err := tx.unsignedRLP()
	if err != nil {
		return nil, err
	}
	enc, err := rlp.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("core: dynamic fee tx signing payload: %w", err)
	}
	return append([]byte{byte(DynamicFeeTxType)}, enc...), nil
}

// SigningHash returns keccak256(SigningPayload()).
func (tx *DynamicFeeTx) SigningHash() (*types.Hash, error) {
	payload, err := tx.SigningPayload()
	if err != nil {
		return nil, err
	}
	return Keccak256(payload), nil
}

func (tx *DynamicFeeTx) Sign(s Signer) error {
	digest, err := tx.SigningHash()
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("core: sign dynamic fee tx: %w", ErrSignerUnset)
	}
	sig, err := s.Sign(digest)
	if err != nil {
		return fmt.Errorf("core: sign dynamic fee tx: %w", err)
	}
	tx.Signature = sig
	return nil
}

// EncodeRLP returns 0x02 || rlp([chainId, nonce, gasTipCap, gasFeeCap,
// gasLimit, to, value, data, accessList, yParity, r, s]).
func (tx *DynamicFeeTx) EncodeRLP() ([]byte, error) {
	if tx.Signature.IsZero() {
		return nil, ErrUnsigned
	}
	yParity, err := rlp.RecoveryID(tx.Signature)
	if err != nil {
		return nil, err
	}
	unsigned, err := tx.unsignedRLP()
	if err != nil {
		return nil, err
	}

	enc, err := rlp.Encode(&rlp.DynamicFeeSignedRLP{
		ChainID:    unsigned.ChainID,
		Nonce:      unsigned.Nonce,
		GasTipCap:  unsigned.GasTipCap,
		GasFeeCap:  unsigned.GasFeeCap,
		GasLimit:   unsigned.GasLimit,
		To:         unsigned.To,
		Value:      unsigned.Value,
		Data:       unsigned.Data,
		AccessList: unsigned.AccessList,
		V:          new(big.Int).SetUint64(uint64(yParity)),
		R:          tx.Signature.R(),
		S:          tx.Signature.S(),
	})
	if err != nil {
		return nil, fmt.Errorf("core: encode dynamic fee tx: %w", err)
	}
	return append([]byte{byte(DynamicFeeTxType)}, enc...), nil
}

func (tx *DynamicFeeTx) Hash() (*types.Hash, error) {
	enc, err := tx.EncodeRLP()
	if err != nil {
		return nil, err
	}
	return Keccak256(enc), nil
}

// DecodeRLP parses a signed type 2 transaction.
func (tx *DynamicFeeTx) DecodeRLP(data []byte) error {
	if len(data) == 0 || data[0] != byte(DynamicFeeTxType) {
		return fmt.Errorf("core: decode dynamic fee tx: %w", ErrInvalidTxType)
	}

	var dec rlp.DynamicFeeSignedRLP
	if err := rlp.Decode(data[1:], &dec); err != nil {
		return fmt.Errorf("core: decode dynamic fee tx: %w", err)
	}
	if !dec.V.IsUint64() || dec.V.Uint64() > 1 {
		return fmt.Errorf("core: decode dynamic fee tx: invalid yParity %s", dec.V)
	}

	sig, err := rlp.SignatureFromRS(dec.R, dec.S, byte(dec.V.Uint64()))
	if err != nil {
		return fmt.Errorf("core: decode dynamic fee tx: %w", err)
	}

	decoded := DynamicFeeTx{
		ChainID:    dec.ChainID,
		Nonce:      dec.Nonce,
		GasTipCap:  dec.GasTipCap,
		GasFeeCap:  dec.GasFeeCap,
		GasLimit:   dec.GasLimit,
		To:         rlp.ToAddress(dec.To),
		Value:      dec.Value,
		Data:       dec.Data,
		AccessList: accessListFromRLP(dec.AccessList),
		Signature:  sig,
	}
	if err := decoded.validate(); err != nil {
		return fmt.Errorf("core: decode dynamic fee tx: %w", err)
	}
	*tx = decoded
	return nil
}

// Sender recovers the signer's address.
func (tx *DynamicFeeTx) Sender() (*types.Address, error) {
	return recoverSigner(tx.Signature, tx.SigningHash)
}

// Gas returns GasLimit.
func (tx *DynamicFeeTx) Gas() uint64 {
	return tx.GasLimit
}

// AddressNonce returns Nonce.
func (tx *DynamicFeeTx) AddressNonce() uint64 {
	return tx.Nonce
}

// Validate fails on fields SigningPayload rejects, such as a tip above the fee cap, and with ErrNonceMax for a nonce of 2^64-1.
func (tx *DynamicFeeTx) Validate(_ *types.Address) error {
	if tx.Nonce == math.MaxUint64 {
		return ErrNonceMax
	}
	return tx.validate()
}

// Amount returns a copy of Value, treating nil as 0.
func (tx *DynamicFeeTx) Amount() *big.Int {
	return new(big.Int).Set(rlp.BigOrZero(tx.Value))
}

// Chain returns a copy of ChainID, treating nil as 0.
func (tx *DynamicFeeTx) Chain() *big.Int {
	return new(big.Int).Set(rlp.BigOrZero(tx.ChainID))
}

// MaxFee returns GasLimit * GasFeeCap, treating a nil GasFeeCap as 0.
func (tx *DynamicFeeTx) MaxFee() *big.Int {
	return new(big.Int).Mul(new(big.Int).SetUint64(tx.GasLimit), rlp.BigOrZero(tx.GasFeeCap))
}

// SetCodeTx is a type 4 (EIP-7702) transaction. To and AuthList are required.
type SetCodeTx struct {
	ChainID    *big.Int
	Nonce      uint64
	GasTipCap  *big.Int // maxPriorityFeePerGas
	GasFeeCap  *big.Int // maxFeePerGas
	GasLimit   uint64
	To         *types.Address
	Value      *big.Int
	Data       []byte
	AccessList AccessList
	AuthList   AuthorizationList

	Signature *types.Signature // nil until signed
}

func (*SetCodeTx) Type() TxType {
	return SetCodeTxType
}

// Copy returns an independent copy of tx, signatures included, or nil when tx is nil.
func (tx *SetCodeTx) Copy() *SetCodeTx {
	if tx == nil {
		return nil
	}

	cp := &SetCodeTx{
		Nonce:      tx.Nonce,
		GasLimit:   tx.GasLimit,
		Data:       slices.Clone(tx.Data),
		AccessList: tx.AccessList.Copy(),
		AuthList:   tx.AuthList.Copy(),
		Signature:  tx.Signature.Copy(),
	}

	if tx.ChainID != nil {
		cp.ChainID = new(big.Int).Set(tx.ChainID)
	}
	if tx.To != nil {
		cp.To = tx.To.Copy()
	}
	if tx.Value != nil {
		cp.Value = new(big.Int).Set(tx.Value)
	}
	if tx.GasTipCap != nil {
		cp.GasTipCap = new(big.Int).Set(tx.GasTipCap)
	}
	if tx.GasFeeCap != nil {
		cp.GasFeeCap = new(big.Int).Set(tx.GasFeeCap)
	}
	return cp
}

func (tx *SetCodeTx) validate() error {
	if err := tx.validateFields(); err != nil {
		return err
	}
	return validateSignedAuthorizations(tx.AuthList)
}

// validateFields checks everything validate does except that each authorization is signed, which a tx built before signing its authorizations lacks.
func (tx *SetCodeTx) validateFields() error {
	if err := checkUint256(tx.ChainID); err != nil {
		return fmt.Errorf("chainId: %w", err)
	}
	if err := checkUint256(tx.GasTipCap); err != nil {
		return fmt.Errorf("gasTipCap: %w", err)
	}
	if err := checkUint256(tx.GasFeeCap); err != nil {
		return fmt.Errorf("gasFeeCap: %w", err)
	}
	if rlp.BigOrZero(tx.GasTipCap).Cmp(rlp.BigOrZero(tx.GasFeeCap)) > 0 {
		return fmt.Errorf("%w: tip %s, fee cap %s", ErrTipAboveFeeCap, rlp.BigOrZero(tx.GasTipCap), rlp.BigOrZero(tx.GasFeeCap))
	}
	if err := checkUint256(tx.Value); err != nil {
		return fmt.Errorf("value: %w", err)
	}
	if tx.To == nil {
		return fmt.Errorf("%w: set code transaction requires a destination", ErrInvalidTransaction)
	}
	if len(tx.AuthList) == 0 {
		return fmt.Errorf("%w: set code transaction requires an authorization", ErrInvalidTransaction)
	}
	return nil
}

func (tx *SetCodeTx) unsignedRLP() (*rlp.SetCodeRLP, error) {
	if err := tx.validate(); err != nil {
		return nil, err
	}
	accessList, err := accessListToRLP(tx.AccessList)
	if err != nil {
		return nil, err
	}

	authList := authorizationListToRLP(tx.AuthList)

	return &rlp.SetCodeRLP{
		ChainID:    rlp.BigOrZero(tx.ChainID),
		Nonce:      tx.Nonce,
		GasTipCap:  rlp.BigOrZero(tx.GasTipCap),
		GasFeeCap:  rlp.BigOrZero(tx.GasFeeCap),
		GasLimit:   tx.GasLimit,
		To:         *rlp.FromAddress(tx.To),
		Value:      rlp.BigOrZero(tx.Value),
		Data:       tx.Data,
		AccessList: accessList,
		AuthList:   authList,
	}, nil
}

// SigningPayload returns 0x04 || rlp([chainId, nonce, gasTipCap, gasFeeCap, gasLimit, to, value, data, accessList,
// authorizationList]), keeping each authorization's signature; every authorization must already be signed.
func (tx *SetCodeTx) SigningPayload() ([]byte, error) {
	payload, err := tx.unsignedRLP()
	if err != nil {
		return nil, err
	}
	enc, err := rlp.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("core: set code tx signing payload: %w", err)
	}
	return append([]byte{byte(SetCodeTxType)}, enc...), nil
}

// SigningHash returns keccak256(SigningPayload()).
func (tx *SetCodeTx) SigningHash() (*types.Hash, error) {
	payload, err := tx.SigningPayload()
	if err != nil {
		return nil, err
	}
	return Keccak256(payload), nil
}

func (tx *SetCodeTx) Sign(s Signer) error {
	digest, err := tx.SigningHash()
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("core: sign set code tx: %w", ErrSignerUnset)
	}
	sig, err := s.Sign(digest)
	if err != nil {
		return fmt.Errorf("core: sign set code tx: %w", err)
	}
	tx.Signature = sig
	return nil
}

// EncodeRLP returns 0x04 || rlp([chainId, nonce, gasTipCap, gasFeeCap, gasLimit,
// to, value, data, accessList, authorizationList, yParity, r, s]).
func (tx *SetCodeTx) EncodeRLP() ([]byte, error) {
	if tx.Signature.IsZero() {
		return nil, ErrUnsigned
	}
	yParity, err := rlp.RecoveryID(tx.Signature)
	if err != nil {
		return nil, err
	}
	unsigned, err := tx.unsignedRLP()
	if err != nil {
		return nil, err
	}

	enc, err := rlp.Encode(&rlp.SetCodeSignedRLP{
		ChainID:    unsigned.ChainID,
		Nonce:      unsigned.Nonce,
		GasTipCap:  unsigned.GasTipCap,
		GasFeeCap:  unsigned.GasFeeCap,
		GasLimit:   unsigned.GasLimit,
		To:         unsigned.To,
		Value:      unsigned.Value,
		Data:       unsigned.Data,
		AccessList: unsigned.AccessList,
		AuthList:   unsigned.AuthList,
		V:          new(big.Int).SetUint64(uint64(yParity)),
		R:          tx.Signature.R(),
		S:          tx.Signature.S(),
	})
	if err != nil {
		return nil, fmt.Errorf("core: encode set code tx: %w", err)
	}
	return append([]byte{byte(SetCodeTxType)}, enc...), nil
}

func (tx *SetCodeTx) Hash() (*types.Hash, error) {
	enc, err := tx.EncodeRLP()
	if err != nil {
		return nil, err
	}
	return Keccak256(enc), nil
}

// DecodeRLP parses a signed type 4 transaction.
func (tx *SetCodeTx) DecodeRLP(data []byte) error {
	if len(data) == 0 || data[0] != byte(SetCodeTxType) {
		return fmt.Errorf("core: decode set code tx: %w", ErrInvalidTxType)
	}

	var dec rlp.SetCodeSignedRLP
	if err := rlp.Decode(data[1:], &dec); err != nil {
		return fmt.Errorf("core: decode set code tx: %w", err)
	}
	if !dec.V.IsUint64() || dec.V.Uint64() > 1 {
		return fmt.Errorf("core: decode set code tx: invalid yParity %s", dec.V)
	}

	sig, err := rlp.SignatureFromRS(dec.R, dec.S, byte(dec.V.Uint64()))
	if err != nil {
		return fmt.Errorf("core: decode set code tx: %w", err)
	}

	authList := make(AuthorizationList, len(dec.AuthList))
	for i, auth := range dec.AuthList {
		authSig, err := rlp.SignatureFromRS(auth.R, auth.S, auth.V)
		if err != nil {
			return fmt.Errorf("core: decode set code tx: authorization %d: %w", i, err)
		}
		authList[i] = Authorization{
			ChainID:   auth.ChainID,
			Address:   types.NewAddressFromBytes(auth.Address[:]),
			Nonce:     auth.Nonce,
			Signature: authSig,
		}
	}

	decoded := SetCodeTx{
		ChainID:    dec.ChainID,
		Nonce:      dec.Nonce,
		GasTipCap:  dec.GasTipCap,
		GasFeeCap:  dec.GasFeeCap,
		GasLimit:   dec.GasLimit,
		To:         types.NewAddressFromBytes(dec.To[:]),
		Value:      dec.Value,
		Data:       dec.Data,
		AccessList: accessListFromRLP(dec.AccessList),
		AuthList:   authList,
		Signature:  sig,
	}
	if err := decoded.validate(); err != nil {
		return fmt.Errorf("core: decode set code tx: %w", err)
	}
	*tx = decoded
	return nil
}

// Sender recovers the signer's address.
func (tx *SetCodeTx) Sender() (*types.Address, error) {
	return recoverSigner(tx.Signature, tx.SigningHash)
}

// Gas returns GasLimit.
func (tx *SetCodeTx) Gas() uint64 {
	return tx.GasLimit
}

// AddressNonce returns Nonce.
func (tx *SetCodeTx) AddressNonce() uint64 {
	return tx.Nonce
}

// Validate fails on fields SigningPayload rejects other than unsigned authorizations, with ErrNonceMax or ErrAuthorizationNonceMax for a 2^64-1 nonce, and with ErrAuthorizationNonce unless sender's own
// signed authorizations carry nonce+1, nonce+2, … below 2^64-1 in list order (EIP-7702 bumps the sender nonce first).
func (tx *SetCodeTx) Validate(sender *types.Address) error {
	if tx.Nonce == math.MaxUint64 {
		return ErrNonceMax
	}
	for i := range tx.AuthList {
		if tx.AuthList[i].Nonce == math.MaxUint64 {
			return fmt.Errorf("authorization %d: %w", i, ErrAuthorizationNonceMax)
		}
	}
	if err := tx.validateFields(); err != nil {
		return err
	}
	if sender == nil {
		return nil
	}

	selfNonce := tx.Nonce + 1
	for i := range tx.AuthList {
		if tx.AuthList[i].Signature.IsZero() {
			continue
		}
		authority, err := tx.AuthList[i].Authority()
		if err != nil {
			return fmt.Errorf("authorization %d: %w", i, err)
		}
		if !authority.Equal(sender) {
			continue
		}
		if selfNonce == math.MaxUint64 {
			return fmt.Errorf("authorization %d: %w: nonce %d, no nonce below 2^64-1 follows (tx nonce %d)", i, ErrAuthorizationNonce, tx.AuthList[i].Nonce, tx.Nonce)
		}
		if tx.AuthList[i].Nonce != selfNonce {
			return fmt.Errorf("authorization %d: %w: nonce %d, want %d (tx nonce %d)", i, ErrAuthorizationNonce, tx.AuthList[i].Nonce, selfNonce, tx.Nonce)
		}
		selfNonce++
	}
	return nil
}

// Amount returns a copy of Value, treating nil as 0.
func (tx *SetCodeTx) Amount() *big.Int {
	return new(big.Int).Set(rlp.BigOrZero(tx.Value))
}

// Chain returns a copy of ChainID, treating nil as 0.
func (tx *SetCodeTx) Chain() *big.Int {
	return new(big.Int).Set(rlp.BigOrZero(tx.ChainID))
}

// MaxFee returns GasLimit * GasFeeCap, treating a nil GasFeeCap as 0.
func (tx *SetCodeTx) MaxFee() *big.Int {
	return new(big.Int).Mul(new(big.Int).SetUint64(tx.GasLimit), rlp.BigOrZero(tx.GasFeeCap))
}

// EncodeAuthorizationList returns the RLP of list exactly as it appears inside a signed type-4 tx; it applies the same checks a type-4 tx does.
func EncodeAuthorizationList(list AuthorizationList) ([]byte, error) {
	if err := validateSignedAuthorizations(list); err != nil {
		return nil, fmt.Errorf("core: encode authorization list: %w", err)
	}
	b, err := rlp.Encode(authorizationListToRLP(list))
	if err != nil {
		return nil, fmt.Errorf("core: encode authorization list: %w", err)
	}
	return b, nil
}

// checkUint256 reports whether n, which may be nil, is an unsigned 256-bit integer.
func checkUint256(n *big.Int) error {
	if n == nil {
		return nil
	}
	if n.Sign() < 0 {
		return ErrInvalidInteger
	}
	if n.BitLen() > 256 {
		return ErrInvalidInteger
	}
	return nil
}

// validateSignedAuthorizations checks what a signed type-4 tx needs of each authorization: chain id range, address, signature and a 0/1 parity.
func validateSignedAuthorizations(list AuthorizationList) error {
	for i := range list {
		auth := &list[i]
		if err := auth.validate(); err != nil {
			return fmt.Errorf("authorization %d: %w", i, err)
		}
		if auth.Signature.IsZero() {
			return fmt.Errorf("authorization %d: %w", i, ErrUnsigned)
		}
		if _, err := rlp.RecoveryID(auth.Signature); err != nil {
			return fmt.Errorf("authorization %d: %w", i, err)
		}
	}
	return nil
}

// authorizationListToRLP converts list after validateSignedAuthorizations has accepted it.
func authorizationListToRLP(list AuthorizationList) []rlp.AuthorizationRLP {
	authList := make([]rlp.AuthorizationRLP, len(list))
	for i, auth := range list {
		yParity, _ := rlp.RecoveryID(auth.Signature)
		authList[i] = rlp.AuthorizationRLP{
			ChainID: rlp.BigOrZero(auth.ChainID),
			Address: *rlp.FromAddress(auth.Address),
			Nonce:   auth.Nonce,
			V:       yParity,
			R:       auth.Signature.R(),
			S:       auth.Signature.S(),
		}
	}
	return authList
}

func accessListToRLP(al AccessList) ([]rlp.AccessTupleRLP, error) {
	out := make([]rlp.AccessTupleRLP, len(al))
	for i, entry := range al {
		if entry.Address == nil {
			return nil, fmt.Errorf("%w: access list entry %d has no address", ErrInvalidTransaction, i)
		}
		out[i].Address = *rlp.FromAddress(entry.Address)

		out[i].StorageKeys = make([][types.HashLength]byte, len(entry.StorageKeys))
		for j, key := range entry.StorageKeys {
			copy(out[i].StorageKeys[j][:], key.Bytes())
		}
	}
	return out, nil
}

func accessListFromRLP(in []rlp.AccessTupleRLP) AccessList {
	if len(in) == 0 {
		return nil
	}
	out := make(AccessList, len(in))
	for i, entry := range in {
		out[i].Address = types.NewAddressFromBytes(entry.Address[:])
		out[i].StorageKeys = make([]types.Hash, len(entry.StorageKeys))
		for j, key := range entry.StorageKeys {
			out[i].StorageKeys[j] = *types.NewHashFromBytes(key[:])
		}
	}
	return out
}

func recoverSigner(sig *types.Signature, signingHash func() (*types.Hash, error)) (*types.Address, error) {
	if sig.IsZero() {
		return nil, ErrUnsigned
	}
	if _, err := rlp.RecoveryID(sig); err != nil {
		return nil, err
	}
	digest, err := signingHash()
	if err != nil {
		return nil, err
	}
	pub, err := sig.ECRecover(digest)
	if err != nil {
		return nil, fmt.Errorf("core: recover signer: %w", err)
	}
	return PubkeyToAddress(pub), nil
}
