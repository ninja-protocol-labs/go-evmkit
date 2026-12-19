package erc4337

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"math/bits"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
)

const (
	primaryType = "PackedUserOperation"

	domainName    = "ERC4337"
	domainVersion = "1"

	senderName             = "sender"
	nonceName              = "nonce"
	initCodeName           = "initCode"
	callDataName           = "callData"
	accountGasLimitsName   = "accountGasLimits"
	preVerificationGasName = "preVerificationGas"
	gasFeesName            = "gasFees"
	paymasterAndDataName   = "paymasterAndData"
)

// packedUserOperationTypes is the v0.8 EIP-712 schema for PackedUserOperation, which leaves signature unsigned.
var packedUserOperationTypes = eip712.NewTypes(primaryType,
	eip712.NewField(senderName, abi.Address.String()),
	eip712.NewField(nonceName, abi.Uint256.String()),
	eip712.NewField(initCodeName, abi.Bytes.String()),
	eip712.NewField(callDataName, abi.Bytes.String()),
	eip712.NewField(accountGasLimitsName, abi.Bytes32.String()),
	eip712.NewField(preVerificationGasName, abi.Uint256.String()),
	eip712.NewField(gasFeesName, abi.Bytes32.String()),
	eip712.NewField(paymasterAndDataName, abi.Bytes.String()),
)

// UserOperation is ERC-4337's unpacked user operation in ERC-7769 field order, where nil Factory and Paymaster leave initCode and paymasterAndData empty.
// PaymasterSignature (v0.9 only) is appended with a PaymasterSuffixLength suffix, and HashV09 signs only its presence, so sign and estimate with a final-length placeholder.
type UserOperation struct {
	Sender                        *types.Address
	Nonce                         *big.Int
	Factory                       *types.Address
	FactoryData                   []byte
	CallData                      []byte
	CallGasLimit                  *big.Int
	VerificationGasLimit          *big.Int
	PreVerificationGas            *big.Int
	MaxFeePerGas                  *big.Int
	MaxPriorityFeePerGas          *big.Int
	Paymaster                     *types.Address
	PaymasterVerificationGasLimit *big.Int
	PaymasterPostOpGasLimit       *big.Int
	PaymasterData                 []byte
	PaymasterSignature            []byte
	Signature                     []byte
}

// Validate checks u against EntryPoint v0.8's static rules: uint120 gas values (AA94) and a non-zero paymaster (AA98).
func (u *UserOperation) Validate() error {
	if u == nil {
		return fmt.Errorf("%w: user operation is nil", bind.ErrInvalidRequest)
	}

	if u.Sender == nil || u.Sender.IsZero() {
		return fmt.Errorf("%w: sender is nil or zero", bind.ErrInvalidRequest)
	}

	if u.Nonce == nil || u.Nonce.Sign() < 0 || u.Nonce.BitLen() > 256 {
		return fmt.Errorf("%w: nonce is nil or out of uint256 range", bind.ErrInvalidRequest)
	}

	if u.Factory != nil && u.Factory.IsZero() {
		return fmt.Errorf("%w: factory is zero", bind.ErrInvalidRequest)
	}

	if u.Factory == nil && len(u.FactoryData) != 0 {
		return fmt.Errorf("%w: factory data is set without a factory", bind.ErrInvalidRequest)
	}

	if u.CallGasLimit == nil || u.CallGasLimit.Sign() < 0 || u.CallGasLimit.BitLen() > MaxGasValueBits {
		return fmt.Errorf("%w: call gas limit is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if u.VerificationGasLimit == nil || u.VerificationGasLimit.Sign() < 0 || u.VerificationGasLimit.BitLen() > MaxGasValueBits {
		return fmt.Errorf("%w: verification gas limit is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if u.PreVerificationGas == nil || u.PreVerificationGas.Sign() < 0 || u.PreVerificationGas.BitLen() > MaxGasValueBits {
		return fmt.Errorf("%w: pre-verification gas is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if u.MaxFeePerGas == nil || u.MaxFeePerGas.Sign() < 0 || u.MaxFeePerGas.BitLen() > MaxGasValueBits {
		return fmt.Errorf("%w: max fee per gas is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if u.MaxPriorityFeePerGas == nil || u.MaxPriorityFeePerGas.Sign() < 0 || u.MaxPriorityFeePerGas.BitLen() > MaxGasValueBits {
		return fmt.Errorf("%w: max priority fee per gas is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if u.Paymaster == nil && (u.PaymasterVerificationGasLimit != nil || u.PaymasterPostOpGasLimit != nil || len(u.PaymasterData) != 0 || len(u.PaymasterSignature) != 0) {
		return fmt.Errorf("%w: paymaster fields are set without a paymaster", bind.ErrInvalidRequest)
	}

	if u.Paymaster != nil && u.Paymaster.IsZero() {
		return fmt.Errorf("%w: paymaster is zero", bind.ErrInvalidRequest)
	}

	if u.Paymaster != nil && (u.PaymasterVerificationGasLimit == nil || u.PaymasterVerificationGasLimit.Sign() < 0 || u.PaymasterVerificationGasLimit.BitLen() > MaxGasValueBits) {
		return fmt.Errorf("%w: paymaster verification gas limit is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if u.Paymaster != nil && (u.PaymasterPostOpGasLimit == nil || u.PaymasterPostOpGasLimit.Sign() < 0 || u.PaymasterPostOpGasLimit.BitLen() > MaxGasValueBits) {
		return fmt.Errorf("%w: paymaster post-op gas limit is nil or out of uint120 range", bind.ErrInvalidRequest)
	}

	if len(u.PaymasterSignature) > math.MaxUint16 {
		return fmt.Errorf("%w: paymaster signature is longer than %d bytes", bind.ErrInvalidRequest, math.MaxUint16)
	}

	if _, sig := DecodePaymasterData(u.PaymasterData); len(u.PaymasterSignature) != 0 && sig != nil {
		return fmt.Errorf("%w: paymaster data already ends with a paymaster signature suffix", bind.ErrInvalidRequest)
	}

	return nil
}

// IsEIP7702 reports whether u's Factory is EIP7702Marker.
func (u *UserOperation) IsEIP7702() bool {
	return u != nil && u.Factory.Equal(EIP7702Marker)
}

// Pack returns u in EntryPoint's PackedUserOperation layout.
func (u *UserOperation) Pack() (*PackedUserOperation, error) {
	if err := u.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: pack: %w", err)
	}

	p := &PackedUserOperation{
		Sender:             u.Sender.Copy(),
		Nonce:              new(big.Int).Set(u.Nonce),
		InitCode:           []byte{},
		CallData:           bytes.Clone(u.CallData),
		PreVerificationGas: new(big.Int).Set(u.PreVerificationGas),
		PaymasterAndData:   []byte{},
		Signature:          bytes.Clone(u.Signature),
	}
	if p.CallData == nil {
		p.CallData = []byte{}
	}
	if p.Signature == nil {
		p.Signature = []byte{}
	}

	if u.Factory != nil {
		p.InitCode = append(u.Factory.Bytes(), u.FactoryData...)
	}

	u.VerificationGasLimit.FillBytes(p.AccountGasLimits[:16])
	u.CallGasLimit.FillBytes(p.AccountGasLimits[16:])
	u.MaxPriorityFeePerGas.FillBytes(p.GasFees[:16])
	u.MaxFeePerGas.FillBytes(p.GasFees[16:])

	if u.Paymaster != nil {
		p.PaymasterAndData = make([]byte, PaymasterDataOffset, PaymasterDataOffset+len(u.PaymasterData))
		copy(p.PaymasterAndData, u.Paymaster.Bytes())
		u.PaymasterVerificationGasLimit.FillBytes(p.PaymasterAndData[20:36])
		u.PaymasterPostOpGasLimit.FillBytes(p.PaymasterAndData[36:PaymasterDataOffset])
		p.PaymasterAndData = append(p.PaymasterAndData, u.EncodePaymasterData()...)
	}

	return p, nil
}

// EncodePaymasterData returns the bytes after paymasterAndData's gas fields: PaymasterData, then PaymasterSignature's v0.9 suffix when set.
func (u *UserOperation) EncodePaymasterData() []byte {
	data := bytes.Clone(u.PaymasterData)
	if n := len(u.PaymasterSignature); n > 0 {
		data = append(append(append(data, u.PaymasterSignature...), byte(n>>8), byte(n)), PaymasterSignatureMagic[:]...)
	}
	return data
}

// DecodePaymasterData splits EncodePaymasterData's output, returning data without a valid v0.9 suffix whole with a nil signature.
func DecodePaymasterData(data []byte) ([]byte, []byte) {
	if n := len(data); n >= PaymasterSuffixLength && bytes.Equal(data[n-8:], PaymasterSignatureMagic[:]) {
		if sigLen := int(data[n-10])<<8 | int(data[n-9]); sigLen > 0 && sigLen <= n-PaymasterSuffixLength {
			return bytes.Clone(data[:n-PaymasterSuffixLength-sigLen]), bytes.Clone(data[n-PaymasterSuffixLength-sigLen : n-PaymasterSuffixLength])
		}
	}
	return bytes.Clone(data), nil
}

// HashV08 returns EntryPoint v0.8's getUserOpHash for u, using delegate (the sender's EIP-7702 delegate) only when IsEIP7702.
func (u *UserOperation) HashV08(entryPoint *types.Address, chainID *big.Int, delegate *types.Address) (*types.Hash, error) {
	return u.hash("hashV08", false, entryPoint, chainID, delegate)
}

// HashV09 returns EntryPoint v0.9's getUserOpHash for u: HashV08 except that a paymaster signature suffix is hashed as PaymasterSignatureMagic alone.
func (u *UserOperation) HashV09(entryPoint *types.Address, chainID *big.Int, delegate *types.Address) (*types.Hash, error) {
	return u.hash("hashV09", true, entryPoint, chainID, delegate)
}

// hash computes getUserOpHash for HashV08 and HashV09, where v09 drops a paymaster signature suffix from paymasterAndData.
func (u *UserOperation) hash(name string, v09 bool, entryPoint *types.Address, chainID *big.Int, delegate *types.Address) (*types.Hash, error) {
	if entryPoint == nil || entryPoint.IsZero() {
		return nil, fmt.Errorf("erc4337: %s: %w: entry point is nil or zero", name, bind.ErrInvalidRequest)
	}

	if chainID == nil || chainID.Sign() <= 0 || chainID.BitLen() > 256 {
		return nil, fmt.Errorf("erc4337: %s: %w: chain id is nil or out of range", name, bind.ErrInvalidRequest)
	}

	if u.IsEIP7702() && (delegate == nil || delegate.IsZero()) {
		return nil, fmt.Errorf("erc4337: %s: %w: delegate is nil or zero for an EIP-7702 account", name, bind.ErrInvalidRequest)
	}

	p, err := u.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: %s: %w", name, err)
	}

	initCode := p.InitCode
	if u.IsEIP7702() {
		initCode = append(delegate.Bytes(), p.InitCode[20:]...)
	}

	paymasterAndData := p.PaymasterAndData
	if n := len(paymasterAndData); v09 && n >= PaymasterDataOffset+PaymasterSuffixLength && bytes.Equal(paymasterAndData[n-8:], PaymasterSignatureMagic[:]) {
		sigLen := int(paymasterAndData[n-10])<<8 | int(paymasterAndData[n-9])
		if sigLen > n-PaymasterDataOffset-PaymasterSuffixLength {
			return nil, fmt.Errorf("erc4337: %s: %w: paymaster signature length %d overruns %d-byte paymasterAndData", name, ErrInvalidPaymasterSignatureLength, sigLen, n)
		}
		if sigLen > 0 {
			paymasterAndData = append(bytes.Clone(paymasterAndData[:n-PaymasterSuffixLength-sigLen]), PaymasterSignatureMagic[:]...)
		}
	}

	message := eip712.Message{
		senderName:             p.Sender,
		nonceName:              p.Nonce,
		initCodeName:           initCode,
		callDataName:           p.CallData,
		accountGasLimitsName:   p.AccountGasLimits[:],
		preVerificationGasName: p.PreVerificationGas,
		gasFeesName:            p.GasFees[:],
		paymasterAndDataName:   paymasterAndData,
	}

	h, err := eip712.Hash(eip712.NewDomain(domainName, domainVersion, chainID, entryPoint, nil), primaryType, packedUserOperationTypes, message)
	if err != nil {
		return nil, fmt.Errorf("erc4337: %s: %w", name, err)
	}
	return h, nil
}

// SignV08 returns signer's signature over HashV08, and the account decides the Signature bytes (Simple7702Account takes LegacyBytes()).
func (u *UserOperation) SignV08(entryPoint *types.Address, chainID *big.Int, delegate *types.Address, signer core.Signer) (*types.Signature, error) {
	digest, err := u.HashV08(entryPoint, chainID, delegate)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc4337: signV08: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc4337: signV08: %w", err)
	}
	return sig, nil
}

// SignV09 returns signer's signature over HashV09, and with a placeholder PaymasterSignature set the paymaster can sign the same digest and replace it.
func (u *UserOperation) SignV09(entryPoint *types.Address, chainID *big.Int, delegate *types.Address, signer core.Signer) (*types.Signature, error) {
	digest, err := u.HashV09(entryPoint, chainID, delegate)
	if err != nil {
		return nil, err
	}

	if signer == nil {
		return nil, fmt.Errorf("erc4337: signV09: %w", core.ErrSignerUnset)
	}
	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc4337: signV09: %w", err)
	}
	return sig, nil
}

// PackedUserOperation is EntryPoint's PackedUserOperation struct in Solidity field order.
type PackedUserOperation struct {
	Sender             *types.Address
	Nonce              *big.Int
	InitCode           []byte
	CallData           []byte
	AccountGasLimits   [32]byte
	PreVerificationGas *big.Int
	GasFees            [32]byte
	PaymasterAndData   []byte
	Signature          []byte
}

// Unpack splits p's packed fields into a UserOperation, mapping a 2-to-19-byte EIP-7702 initCode to EIP7702Marker and a valid v0.9 suffix to PaymasterSignature.
func (p *PackedUserOperation) Unpack() (*UserOperation, error) {
	if p == nil {
		return nil, fmt.Errorf("erc4337: unpack: %w: packed user operation is nil", bind.ErrInvalidRequest)
	}

	if p.Sender == nil || p.Nonce == nil || p.PreVerificationGas == nil {
		return nil, fmt.Errorf("erc4337: unpack: %w: sender, nonce or pre-verification gas is nil", bind.ErrInvalidRequest)
	}

	u := &UserOperation{
		Sender:               p.Sender.Copy(),
		Nonce:                new(big.Int).Set(p.Nonce),
		CallData:             bytes.Clone(p.CallData),
		CallGasLimit:         new(big.Int).SetBytes(p.AccountGasLimits[16:]),
		VerificationGasLimit: new(big.Int).SetBytes(p.AccountGasLimits[:16]),
		PreVerificationGas:   new(big.Int).Set(p.PreVerificationGas),
		MaxFeePerGas:         new(big.Int).SetBytes(p.GasFees[16:]),
		MaxPriorityFeePerGas: new(big.Int).SetBytes(p.GasFees[:16]),
		Signature:            bytes.Clone(p.Signature),
	}

	switch {
	case len(p.InitCode) >= 20:
		u.Factory = types.NewAddressFromBytes(p.InitCode[:20])
		u.FactoryData = bytes.Clone(p.InitCode[20:])
	case len(p.InitCode) >= 2 && bytes.Equal(p.InitCode, EIP7702Marker.Bytes()[:len(p.InitCode)]):
		u.Factory = EIP7702Marker.Copy()
	case len(p.InitCode) != 0:
		return nil, fmt.Errorf("erc4337: unpack: %w: init code is %d bytes, neither empty, an EIP-7702 marker nor a factory", bind.ErrInvalidRequest, len(p.InitCode))
	}

	switch {
	case len(p.PaymasterAndData) >= PaymasterDataOffset:
		u.Paymaster = types.NewAddressFromBytes(p.PaymasterAndData[:20])
		u.PaymasterVerificationGasLimit = new(big.Int).SetBytes(p.PaymasterAndData[20:36])
		u.PaymasterPostOpGasLimit = new(big.Int).SetBytes(p.PaymasterAndData[36:PaymasterDataOffset])
		u.PaymasterData, u.PaymasterSignature = DecodePaymasterData(p.PaymasterAndData[PaymasterDataOffset:])
	case len(p.PaymasterAndData) != 0:
		return nil, fmt.Errorf("erc4337: unpack: %w: paymaster and data is %d bytes, shorter than %d (AA93)", bind.ErrInvalidRequest, len(p.PaymasterAndData), PaymasterDataOffset)
	}

	if err := u.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: unpack: %w", err)
	}
	return u, nil
}

// UserOpsPerAggregator is IEntryPoint's UserOpsPerAggregator: ops validated together by Aggregator's Signature.
type UserOpsPerAggregator struct {
	UserOps    []UserOperation
	Aggregator *types.Address
	Signature  []byte
}

func NewUserOpsPerAggregator(userOps []UserOperation, aggregator *types.Address, signature []byte) *UserOpsPerAggregator {
	return &UserOpsPerAggregator{
		UserOps:    userOps,
		Aggregator: aggregator,
		Signature:  signature,
	}
}

// DepositInfo is IStakeManager's DepositInfo for one account.
type DepositInfo struct {
	Deposit         *big.Int
	Staked          bool
	Stake           *big.Int
	UnstakeDelaySec uint32
	WithdrawTime    uint64
}

func NewDepositInfo(deposit *big.Int, staked bool, stake *big.Int, unstakeDelaySec uint32, withdrawTime uint64) *DepositInfo {
	return &DepositInfo{
		Deposit:         deposit,
		Staked:          staked,
		Stake:           stake,
		UnstakeDelaySec: unstakeDelaySec,
		WithdrawTime:    withdrawTime,
	}
}

// DelegateAndRevertResult is the DelegateAndRevert(success, ret) answer of delegateAndRevert.
type DelegateAndRevertResult struct {
	Success bool
	Ret     []byte
}

func NewDelegateAndRevertResult(success bool, ret []byte) *DelegateAndRevertResult {
	return &DelegateAndRevertResult{
		Success: success,
		Ret:     ret,
	}
}

// FailedOp is a FailedOp or FailedOpWithRevert revert: the offending op's index in the bundle, its "AAxx" reason and, for FailedOpWithRevert, the inner revert data.
type FailedOp struct {
	OpIndex *big.Int
	Reason  string
	Inner   []byte
}

func NewFailedOp(opIndex *big.Int, reason string, inner []byte) *FailedOp {
	return &FailedOp{
		OpIndex: opIndex,
		Reason:  reason,
		Inner:   inner,
	}
}

// GetNonceRequest is getNonce(sender, key)'s input on Contract.
type GetNonceRequest struct {
	Contract *types.Address
	Sender   *types.Address
	Key      *big.Int
}

func NewGetNonceRequest(contract, sender *types.Address, key *big.Int) *GetNonceRequest {
	return &GetNonceRequest{
		Contract: contract,
		Sender:   sender,
		Key:      key,
	}
}

func (r *GetNonceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Sender == nil {
		return fmt.Errorf("%w: sender is nil", bind.ErrInvalidRequest)
	}

	if r.Key == nil || r.Key.Sign() < 0 || r.Key.BitLen() > MaxNonceKeyBits {
		return fmt.Errorf("%w: key is nil or out of uint192 range", bind.ErrInvalidRequest)
	}

	return nil
}

// NonceSequenceNumberRequest is nonceSequenceNumber(sender, key)'s input on Contract.
type NonceSequenceNumberRequest struct {
	Contract *types.Address
	Sender   *types.Address
	Key      *big.Int
}

func NewNonceSequenceNumberRequest(contract, sender *types.Address, key *big.Int) *NonceSequenceNumberRequest {
	return &NonceSequenceNumberRequest{
		Contract: contract,
		Sender:   sender,
		Key:      key,
	}
}

func (r *NonceSequenceNumberRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Sender == nil {
		return fmt.Errorf("%w: sender is nil", bind.ErrInvalidRequest)
	}

	if r.Key == nil || r.Key.Sign() < 0 || r.Key.BitLen() > MaxNonceKeyBits {
		return fmt.Errorf("%w: key is nil or out of uint192 range", bind.ErrInvalidRequest)
	}

	return nil
}

// GetUserOpHashRequest is getUserOpHash(userOp)'s input on Contract, where an EIP-7702 Op needs its sender delegated at the call's block.
type GetUserOpHashRequest struct {
	Contract *types.Address
	Op       *UserOperation
}

func NewGetUserOpHashRequest(contract *types.Address, op *UserOperation) *GetUserOpHashRequest {
	return &GetUserOpHashRequest{
		Contract: contract,
		Op:       op,
	}
}

func (r *GetUserOpHashRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if err := r.Op.Validate(); err != nil {
		return fmt.Errorf("op: %w", err)
	}

	return nil
}

// GetSenderAddressRequest is getSenderAddress(initCode)'s input on Contract, where InitCode is factory ‖ factoryData.
type GetSenderAddressRequest struct {
	Contract *types.Address
	InitCode []byte
}

func NewGetSenderAddressRequest(contract *types.Address, initCode []byte) *GetSenderAddressRequest {
	return &GetSenderAddressRequest{
		Contract: contract,
		InitCode: initCode,
	}
}

func (r *GetSenderAddressRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.InitCode) < 20 {
		return fmt.Errorf("%w: init code is shorter than a factory address", bind.ErrInvalidRequest)
	}

	return nil
}

// DelegateAndRevertRequest is delegateAndRevert(target, data)'s input on Contract.
type DelegateAndRevertRequest struct {
	Contract *types.Address
	Target   *types.Address
	Data     []byte
}

func NewDelegateAndRevertRequest(contract, target *types.Address, data []byte) *DelegateAndRevertRequest {
	return &DelegateAndRevertRequest{
		Contract: contract,
		Target:   target,
		Data:     data,
	}
}

func (r *DelegateAndRevertRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Target == nil {
		return fmt.Errorf("%w: target is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// EntryPointRequest is the input of EntryPoint's argument-less views (senderCreator, getPackedUserOpTypeHash, getDomainSeparatorV4) on Contract.
type EntryPointRequest struct {
	Contract *types.Address
}

func NewEntryPointRequest(contract *types.Address) *EntryPointRequest {
	return &EntryPointRequest{
		Contract: contract,
	}
}

func (r *EntryPointRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	return nil
}

// AccountRequest is getDepositInfo(account)'s and balanceOf(account)'s input on Contract.
type AccountRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewAccountRequest(contract, account *types.Address) *AccountRequest {
	return &AccountRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *AccountRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// HandleOpsRequest is handleOps(ops, beneficiary)'s input on Contract, where EntryPoint pays the bundle's collected fees to Beneficiary.
type HandleOpsRequest struct {
	Contract    *types.Address
	Ops         []UserOperation
	Beneficiary *types.Address
}

func NewHandleOpsRequest(contract *types.Address, ops []UserOperation, beneficiary *types.Address) *HandleOpsRequest {
	return &HandleOpsRequest{
		Contract:    contract,
		Ops:         ops,
		Beneficiary: beneficiary,
	}
}

func (r *HandleOpsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if len(r.Ops) == 0 {
		return fmt.Errorf("%w: ops is empty", bind.ErrInvalidRequest)
	}
	for i := range r.Ops {
		if err := r.Ops[i].Validate(); err != nil {
			return fmt.Errorf("ops[%d]: %w", i, err)
		}
	}

	if r.Beneficiary == nil || r.Beneficiary.IsZero() {
		return fmt.Errorf("%w: beneficiary is nil or zero", bind.ErrInvalidRequest)
	}

	return nil
}

// HandleAggregatedOpsRequest is handleAggregatedOps(opsPerAggregator, beneficiary)'s input on Contract.
type HandleAggregatedOpsRequest struct {
	Contract         *types.Address
	OpsPerAggregator []UserOpsPerAggregator
	Beneficiary      *types.Address
}

func NewHandleAggregatedOpsRequest(contract *types.Address, opsPerAggregator []UserOpsPerAggregator, beneficiary *types.Address) *HandleAggregatedOpsRequest {
	return &HandleAggregatedOpsRequest{
		Contract:         contract,
		OpsPerAggregator: opsPerAggregator,
		Beneficiary:      beneficiary,
	}
}

func (r *HandleAggregatedOpsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if len(r.OpsPerAggregator) == 0 {
		return fmt.Errorf("%w: ops per aggregator is empty", bind.ErrInvalidRequest)
	}
	for i, group := range r.OpsPerAggregator {
		if group.Aggregator == nil {
			return fmt.Errorf("%w: ops per aggregator[%d].aggregator is nil", bind.ErrInvalidRequest, i)
		}
		for j := range group.UserOps {
			if err := group.UserOps[j].Validate(); err != nil {
				return fmt.Errorf("ops per aggregator[%d].userOps[%d]: %w", i, j, err)
			}
		}
	}

	if r.Beneficiary == nil || r.Beneficiary.IsZero() {
		return fmt.Errorf("%w: beneficiary is nil or zero", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositToRequest is depositTo(account)'s input on Contract, depositing opts' value.
type DepositToRequest struct {
	Contract *types.Address
	Account  *types.Address
}

func NewDepositToRequest(contract, account *types.Address) *DepositToRequest {
	return &DepositToRequest{
		Contract: contract,
		Account:  account,
	}
}

func (r *DepositToRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if r.Account == nil || r.Account.IsZero() {
		return fmt.Errorf("%w: account is nil or zero", bind.ErrInvalidRequest)
	}

	return nil
}

// AddStakeRequest is addStake(unstakeDelaySec)'s input on Contract, staking opts' value.
type AddStakeRequest struct {
	Contract        *types.Address
	UnstakeDelaySec uint32
}

func NewAddStakeRequest(contract *types.Address, unstakeDelaySec uint32) *AddStakeRequest {
	return &AddStakeRequest{
		Contract:        contract,
		UnstakeDelaySec: unstakeDelaySec,
	}
}

func (r *AddStakeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawStakeRequest is withdrawStake(withdrawAddress)'s input on Contract.
type WithdrawStakeRequest struct {
	Contract        *types.Address
	WithdrawAddress *types.Address
}

func NewWithdrawStakeRequest(contract, withdrawAddress *types.Address) *WithdrawStakeRequest {
	return &WithdrawStakeRequest{
		Contract:        contract,
		WithdrawAddress: withdrawAddress,
	}
}

func (r *WithdrawStakeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if r.WithdrawAddress == nil || r.WithdrawAddress.IsZero() {
		return fmt.Errorf("%w: withdraw address is nil or zero", bind.ErrInvalidRequest)
	}

	return nil
}

// WithdrawToRequest is withdrawTo(withdrawAddress, withdrawAmount)'s input on Contract.
type WithdrawToRequest struct {
	Contract        *types.Address
	WithdrawAddress *types.Address
	WithdrawAmount  *big.Int
}

func NewWithdrawToRequest(contract, withdrawAddress *types.Address, withdrawAmount *big.Int) *WithdrawToRequest {
	return &WithdrawToRequest{
		Contract:        contract,
		WithdrawAddress: withdrawAddress,
		WithdrawAmount:  withdrawAmount,
	}
}

func (r *WithdrawToRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if r.WithdrawAddress == nil || r.WithdrawAddress.IsZero() {
		return fmt.Errorf("%w: withdraw address is nil or zero", bind.ErrInvalidRequest)
	}

	if r.WithdrawAmount == nil || r.WithdrawAmount.Sign() < 0 {
		return fmt.Errorf("%w: withdraw amount is nil or negative", bind.ErrInvalidRequest)
	}

	return nil
}

// IncrementNonceRequest is incrementNonce(key)'s input on Contract, moving opts.Signer's own sequence for Key.
type IncrementNonceRequest struct {
	Contract *types.Address
	Key      *big.Int
}

func NewIncrementNonceRequest(contract *types.Address, key *big.Int) *IncrementNonceRequest {
	return &IncrementNonceRequest{
		Contract: contract,
		Key:      key,
	}
}

func (r *IncrementNonceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if r.Key == nil || r.Key.Sign() < 0 || r.Key.BitLen() > MaxNonceKeyBits {
		return fmt.Errorf("%w: key is nil or out of uint192 range", bind.ErrInvalidRequest)
	}

	return nil
}

// MaxValidUntil is the uint48 maximum ParseValidationData reports for a zero (never expiring) validUntil.
const MaxValidUntil = 1<<48 - 1

// EstimationGasLimit is the verification and call gas ceiling EstimateUserOperationGas simulates with when the op leaves them nil.
const EstimationGasLimit = 10_000_000

// ReturnInfo is simulateValidation's gas and validation summary, where PreOpGas includes the op's preVerificationGas.
type ReturnInfo struct {
	PreOpGas                *big.Int
	Prefund                 *big.Int
	AccountValidationData   *big.Int
	PaymasterValidationData *big.Int
	PaymasterContext        []byte
}

func NewReturnInfo(preOpGas, prefund, accountValidationData, paymasterValidationData *big.Int, paymasterContext []byte) *ReturnInfo {
	return &ReturnInfo{
		PreOpGas:                preOpGas,
		Prefund:                 prefund,
		AccountValidationData:   accountValidationData,
		PaymasterValidationData: paymasterValidationData,
		PaymasterContext:        paymasterContext,
	}
}

// StakeInfo is an entity's stake and unstake delay as simulateValidation reports them.
type StakeInfo struct {
	Stake           *big.Int
	UnstakeDelaySec *big.Int
}

func NewStakeInfo(stake, unstakeDelaySec *big.Int) *StakeInfo {
	return &StakeInfo{
		Stake:           stake,
		UnstakeDelaySec: unstakeDelaySec,
	}
}

// AggregatorStakeInfo is the op's signature aggregator and its stake, with a zero Aggregator when the op is not aggregated.
type AggregatorStakeInfo struct {
	Aggregator *types.Address
	StakeInfo  *StakeInfo
}

func NewAggregatorStakeInfo(aggregator *types.Address, stakeInfo *StakeInfo) *AggregatorStakeInfo {
	return &AggregatorStakeInfo{
		Aggregator: aggregator,
		StakeInfo:  stakeInfo,
	}
}

// ValidationResult is simulateValidation's result.
type ValidationResult struct {
	ReturnInfo     *ReturnInfo
	SenderInfo     *StakeInfo
	FactoryInfo    *StakeInfo
	PaymasterInfo  *StakeInfo
	AggregatorInfo *AggregatorStakeInfo
}

func NewValidationResult(returnInfo *ReturnInfo, senderInfo, factoryInfo, paymasterInfo *StakeInfo, aggregatorInfo *AggregatorStakeInfo) *ValidationResult {
	return &ValidationResult{
		ReturnInfo:     returnInfo,
		SenderInfo:     senderInfo,
		FactoryInfo:    factoryInfo,
		PaymasterInfo:  paymasterInfo,
		AggregatorInfo: aggregatorInfo,
	}
}

// ExecutionResult is simulateHandleOp's result, where Paid is the simulated actualGasCost and Target* report the optional target call.
type ExecutionResult struct {
	PreOpGas                *big.Int
	Paid                    *big.Int
	AccountValidationData   *big.Int
	PaymasterValidationData *big.Int
	TargetSuccess           bool
	TargetResult            []byte
}

func NewExecutionResult(preOpGas, paid, accountValidationData, paymasterValidationData *big.Int, targetSuccess bool, targetResult []byte) *ExecutionResult {
	return &ExecutionResult{
		PreOpGas:                preOpGas,
		Paid:                    paid,
		AccountValidationData:   accountValidationData,
		PaymasterValidationData: paymasterValidationData,
		TargetSuccess:           targetSuccess,
		TargetResult:            targetResult,
	}
}

// ValidationData is a parsed validationData word, where Aggregator 0x…01 means the signature check failed.
type ValidationData struct {
	Aggregator *types.Address
	ValidAfter uint64
	ValidUntil uint64
}

func NewValidationData(aggregator *types.Address, validAfter, validUntil uint64) *ValidationData {
	return &ValidationData{
		Aggregator: aggregator,
		ValidAfter: validAfter,
		ValidUntil: validUntil,
	}
}

// IsBlockRange reports whether v0.9 reads d's validity window as block numbers: ValidityBlockRangeFlag set on both ends, masked off by the EntryPoint.
func (d *ValidationData) IsBlockRange() bool {
	return d != nil && d.ValidAfter >= ValidityBlockRangeFlag && d.ValidUntil >= ValidityBlockRangeFlag
}

// SigFailed reports whether the aggregator field is SIG_VALIDATION_FAILED (1).
func (d *ValidationData) SigFailed() bool {
	return d != nil && d.Aggregator.Equal(types.NewAddressFromBytes([]byte{1}))
}

// GasEstimate is EstimateUserOperationGas's result, without buffers.
type GasEstimate struct {
	PreVerificationGas   *big.Int
	VerificationGasLimit *big.Int
	CallGasLimit         *big.Int
}

func NewGasEstimate(preVerificationGas, verificationGasLimit, callGasLimit *big.Int) *GasEstimate {
	return &GasEstimate{
		PreVerificationGas:   preVerificationGas,
		VerificationGasLimit: verificationGasLimit,
		CallGasLimit:         callGasLimit,
	}
}

// PreVerificationGasConfig is the eth-infinitism bundler's PreVerificationGasCalculatorConfig.
type PreVerificationGasConfig struct {
	TransactionGasStipend           uint64
	FixedGasOverhead                uint64
	PerUserOpGasOverhead            uint64
	PerUserOpWordGasOverhead        float64
	ExecuteUserOpGasOverhead        uint64
	ExecuteUserOpPerWordGasOverhead float64
	StandardTokenGasCost            uint64
	UseEIP7623                      bool
	FloorPerTokenGasCost            uint64
	TokensPerNonzeroByte            uint64
	EIP7702AuthGas                  uint64
	ExpectedBundleSize              uint64
}

// DefaultPreVerificationGasConfig is the reference bundler's MainnetConfig, which ignores L2 data fees.
var DefaultPreVerificationGasConfig = PreVerificationGasConfig{
	TransactionGasStipend:           21000,
	FixedGasOverhead:                9830,
	PerUserOpGasOverhead:            7260,
	PerUserOpWordGasOverhead:        9.5,
	ExecuteUserOpGasOverhead:        1610,
	ExecuteUserOpPerWordGasOverhead: 8.2,
	StandardTokenGasCost:            4,
	UseEIP7623:                      true,
	FloorPerTokenGasCost:            10,
	TokensPerNonzeroByte:            4,
	EIP7702AuthGas:                  25000,
	ExpectedBundleSize:              1,
}

// Validate rejects a nil config, a zero bundle size and per-word overheads that are negative, NaN or infinite.
func (c *PreVerificationGasConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("%w: config is nil", bind.ErrInvalidRequest)
	}

	if c.ExpectedBundleSize == 0 {
		return fmt.Errorf("%w: expected bundle size is zero", bind.ErrInvalidRequest)
	}
	if v := c.PerUserOpWordGasOverhead; v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: per user op word gas overhead %v is not a finite non-negative number", bind.ErrInvalidRequest, v)
	}
	if v := c.ExecuteUserOpPerWordGasOverhead; v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%w: execute user op per word gas overhead %v is not a finite non-negative number", bind.ErrInvalidRequest, v)
	}

	return nil
}

// EstimatePreVerificationGas ports the reference bundler's PreVerificationGasCalculator, where authorization adds the outer tx's EIP-7702 authorization cost.
func EstimatePreVerificationGas(op *UserOperation, cfg *PreVerificationGasConfig, verificationGasUsed uint64, authorization bool) (*big.Int, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: config: %w", err)
	}

	p, err := op.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w", err)
	}

	encoded, err := abi.Pack(abi.NewTypes(abi.Bytes32, abi.Address, abi.Uint256, abi.Bytes, abi.Bytes, abi.Bytes32, abi.Uint256, abi.Bytes32, abi.Bytes, abi.Bytes),
		PackedUserOperationTypehash.Bytes(), p.Sender, p.Nonce, p.InitCode, p.CallData, p.AccountGasLimits[:], p.PreVerificationGas, p.GasFees[:], p.PaymasterAndData, p.Signature)
	if err != nil {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w", err)
	}

	var tokens uint64
	for _, b := range encoded {
		inc := uint64(1)
		if b != 0 {
			inc = cfg.TokensPerNonzeroByte
		}
		var carry uint64
		if tokens, carry = bits.Add64(tokens, inc, 0); carry != 0 {
			return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w: calldata tokens overflow uint64", bind.ErrInvalidRequest)
		}
	}
	standardHi, standardGas := bits.Mul64(cfg.StandardTokenGasCost, tokens)
	floorHi, floorGas := bits.Mul64(cfg.FloorPerTokenGasCost, tokens)
	if standardHi != 0 || floorHi != 0 {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w: token gas overflows uint64", bind.ErrInvalidRequest)
	}

	words := float64(len(encoded)+31) / 32
	perUserOp := float64(cfg.PerUserOpGasOverhead)
	if authorization {
		perUserOp += float64(cfg.EIP7702AuthGas)
	}
	var callDataOverhead float64
	if sel := executeUserOpFn.Selector(); bytes.HasPrefix(p.CallData, sel[:]) {
		perUserOp += float64(cfg.ExecuteUserOpGasOverhead) + cfg.ExecuteUserOpPerWordGasOverhead*words
	} else {
		callDataOverhead = float64((len(p.CallData)+31)/32) * cfg.PerUserOpWordGasOverhead
	}

	bundleSize := float64(cfg.ExpectedBundleSize)
	overhead := float64(cfg.FixedGasOverhead)/bundleSize + perUserOp + callDataOverhead
	stipend := float64(cfg.TransactionGasStipend) / bundleSize
	if !cfg.UseEIP7623 {
		total := math.Ceil(float64(standardGas) + stipend + overhead)
		if total >= math.MaxUint64 {
			return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w: estimate %v overflows uint64", bind.ErrInvalidRequest, total)
		}
		return new(big.Int).SetUint64(uint64(total)), nil
	}

	postOpGas := new(big.Int)
	if op.PaymasterPostOpGasLimit != nil {
		postOpGas.Set(op.PaymasterPostOpGasLimit)
	}
	execGas := new(big.Int).Div(postOpGas.Add(postOpGas, op.CallGasLimit), big.NewInt(10))
	if !execGas.IsUint64() {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w: (callGasLimit + paymasterPostOpGasLimit) / 10 overflows uint64", bind.ErrInvalidRequest)
	}
	usedGas, carry := bits.Add64(execGas.Uint64(), verificationGasUsed, 0)
	if carry != 0 {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w: used gas overflows uint64", bind.ErrInvalidRequest)
	}
	used := float64(usedGas)
	total := math.Round(stipend+max(float64(standardGas)+overhead+used, float64(floorGas))) - used
	if total < 0 || total >= math.MaxUint64 {
		return nil, fmt.Errorf("erc4337: estimatePreVerificationGas: %w: estimate %v is out of uint64 range", bind.ErrInvalidRequest, total)
	}
	return new(big.Int).SetUint64(uint64(total)), nil
}

// Version is the EntryPoint release a simulation emulates, with V08 as the zero value.
type Version uint8

const (
	V08 Version = iota
	V09
)

// SimulateValidationRequest is EntryPointSimulations' simulateValidation(op) input, run on Contract's address by state override with Version's code.
type SimulateValidationRequest struct {
	Contract *types.Address
	Op       *UserOperation
	Version  Version
}

func NewSimulateValidationRequest(contract *types.Address, op *UserOperation) *SimulateValidationRequest {
	return &SimulateValidationRequest{
		Contract: contract,
		Op:       op,
	}
}

func (r *SimulateValidationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Version > V09 {
		return fmt.Errorf("%w: unknown entry point version %d", bind.ErrInvalidRequest, r.Version)
	}

	if err := r.Op.Validate(); err != nil {
		return fmt.Errorf("op: %w", err)
	}

	return nil
}

// SimulateHandleOpRequest is simulateHandleOp(op, target, targetCallData)'s input on Contract, where a nil Target skips the target call.
type SimulateHandleOpRequest struct {
	Contract       *types.Address
	Op             *UserOperation
	Target         *types.Address
	TargetCallData []byte
	Version        Version
}

func NewSimulateHandleOpRequest(contract *types.Address, op *UserOperation, target *types.Address, targetCallData []byte) *SimulateHandleOpRequest {
	return &SimulateHandleOpRequest{
		Contract:       contract,
		Op:             op,
		Target:         target,
		TargetCallData: targetCallData,
	}
}

func (r *SimulateHandleOpRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Version > V09 {
		return fmt.Errorf("%w: unknown entry point version %d", bind.ErrInvalidRequest, r.Version)
	}

	if err := r.Op.Validate(); err != nil {
		return fmt.Errorf("op: %w", err)
	}

	if r.Target == nil && len(r.TargetCallData) != 0 {
		return fmt.Errorf("%w: target call data is set without a target", bind.ErrInvalidRequest)
	}

	return nil
}

// EstimateUserOperationGasRequest is EstimateUserOperationGas's input, where Op needs its fees and a well-formed stub signature and nil gas limits are estimated.
type EstimateUserOperationGasRequest struct {
	Contract *types.Address
	Op       *UserOperation
	// Config prices preVerificationGas, and nil uses DefaultPreVerificationGasConfig.
	Config *PreVerificationGasConfig
	// Authorization adds the cost of a new EIP-7702 authorization in the bundle transaction.
	Authorization bool
	// Version picks the EntryPointSimulations code, and zero is V08.
	Version Version
}

func NewEstimateUserOperationGasRequest(contract *types.Address, op *UserOperation, config *PreVerificationGasConfig, authorization bool) *EstimateUserOperationGasRequest {
	return &EstimateUserOperationGasRequest{
		Contract:      contract,
		Op:            op,
		Config:        config,
		Authorization: authorization,
	}
}

func (r *EstimateUserOperationGasRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Version > V09 {
		return fmt.Errorf("%w: unknown entry point version %d", bind.ErrInvalidRequest, r.Version)
	}

	if r.Op == nil {
		return fmt.Errorf("op: %w: user operation is nil", bind.ErrInvalidRequest)
	}

	if err := r.simulationOp().Validate(); err != nil {
		return fmt.Errorf("op: %w", err)
	}

	if r.Config != nil {
		if err := r.Config.Validate(); err != nil {
			return fmt.Errorf("config: %w", err)
		}
	}

	return nil
}

// simulationOp copies Op with nil gas limits set to EstimationGasLimit and a nil preVerificationGas set to zero.
func (r *EstimateUserOperationGasRequest) simulationOp() *UserOperation {
	op := *r.Op
	if op.VerificationGasLimit == nil {
		op.VerificationGasLimit = big.NewInt(EstimationGasLimit)
	}
	if op.CallGasLimit == nil {
		op.CallGasLimit = big.NewInt(EstimationGasLimit)
	}
	if op.PreVerificationGas == nil {
		op.PreVerificationGas = new(big.Int)
	}
	return &op
}

// ValidateSignaturesRequest is validateSignatures(userOps, signature)'s input on the aggregator Contract.
type ValidateSignaturesRequest struct {
	Contract  *types.Address
	UserOps   []UserOperation
	Signature []byte
}

func NewValidateSignaturesRequest(contract *types.Address, userOps []UserOperation, signature []byte) *ValidateSignaturesRequest {
	return &ValidateSignaturesRequest{
		Contract:  contract,
		UserOps:   userOps,
		Signature: signature,
	}
}

func (r *ValidateSignaturesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	for i := range r.UserOps {
		if err := (&r.UserOps[i]).Validate(); err != nil {
			return fmt.Errorf("userOps[%d]: %w", i, err)
		}
	}

	return nil
}

// ValidateUserOpSignatureRequest is validateUserOpSignature(userOp)'s input on the aggregator Contract.
type ValidateUserOpSignatureRequest struct {
	Contract *types.Address
	UserOp   *UserOperation
}

func NewValidateUserOpSignatureRequest(contract *types.Address, userOp *UserOperation) *ValidateUserOpSignatureRequest {
	return &ValidateUserOpSignatureRequest{
		Contract: contract,
		UserOp:   userOp,
	}
}

func (r *ValidateUserOpSignatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	if err := r.UserOp.Validate(); err != nil {
		return fmt.Errorf("userOp: %w", err)
	}

	return nil
}

// AggregateSignaturesRequest is aggregateSignatures(userOps)'s input on the aggregator Contract.
type AggregateSignaturesRequest struct {
	Contract *types.Address
	UserOps  []UserOperation
}

func NewAggregateSignaturesRequest(contract *types.Address, userOps []UserOperation) *AggregateSignaturesRequest {
	return &AggregateSignaturesRequest{
		Contract: contract,
		UserOps:  userOps,
	}
}

func (r *AggregateSignaturesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil || r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is nil or zero", bind.ErrInvalidRequest)
	}

	for i := range r.UserOps {
		if err := (&r.UserOps[i]).Validate(); err != nil {
			return fmt.Errorf("userOps[%d]: %w", i, err)
		}
	}

	return nil
}
