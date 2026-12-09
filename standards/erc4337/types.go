package erc4337

import (
	"bytes"
	"fmt"
	"math/big"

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

// packedUserOperationTypes is the v0.8 EIP-712 schema for PackedUserOperation; signature is not signed.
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

// UserOperation is ERC-4337's unpacked user operation in ERC-7769 field order; nil Factory and Paymaster leave initCode and paymasterAndData empty.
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

	if u.Paymaster == nil && (u.PaymasterVerificationGasLimit != nil || u.PaymasterPostOpGasLimit != nil || len(u.PaymasterData) != 0) {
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
		p.PaymasterAndData = append(p.PaymasterAndData, u.PaymasterData...)
	}

	return p, nil
}

// HashV08 returns EntryPoint v0.8's getUserOpHash for u; delegate is the sender's EIP-7702 delegate and is used only when IsEIP7702.
func (u *UserOperation) HashV08(entryPoint *types.Address, chainID *big.Int, delegate *types.Address) (*types.Hash, error) {
	if entryPoint == nil || entryPoint.IsZero() {
		return nil, fmt.Errorf("erc4337: hashV08: %w: entry point is nil or zero", bind.ErrInvalidRequest)
	}

	if chainID == nil || chainID.Sign() <= 0 || chainID.BitLen() > 256 {
		return nil, fmt.Errorf("erc4337: hashV08: %w: chain id is nil or out of range", bind.ErrInvalidRequest)
	}

	if u.IsEIP7702() && (delegate == nil || delegate.IsZero()) {
		return nil, fmt.Errorf("erc4337: hashV08: %w: delegate is nil or zero for an EIP-7702 account", bind.ErrInvalidRequest)
	}

	p, err := u.Pack()
	if err != nil {
		return nil, fmt.Errorf("erc4337: hashV08: %w", err)
	}

	initCode := p.InitCode
	if u.IsEIP7702() {
		initCode = append(delegate.Bytes(), p.InitCode[20:]...)
	}

	message := eip712.Message{
		senderName:             p.Sender,
		nonceName:              p.Nonce,
		initCodeName:           initCode,
		callDataName:           p.CallData,
		accountGasLimitsName:   p.AccountGasLimits[:],
		preVerificationGasName: p.PreVerificationGas,
		gasFeesName:            p.GasFees[:],
		paymasterAndDataName:   p.PaymasterAndData,
	}

	h, err := eip712.Hash(eip712.NewDomain(domainName, domainVersion, chainID, entryPoint, nil), primaryType, packedUserOperationTypes, message)
	if err != nil {
		return nil, fmt.Errorf("erc4337: hashV08: %w", err)
	}
	return h, nil
}

// SignV08 returns signer's signature over HashV08; the account decides the Signature bytes (Simple7702Account takes LegacyBytes()).
func (u *UserOperation) SignV08(entryPoint *types.Address, chainID *big.Int, delegate *types.Address, signer core.Signer) (*types.Signature, error) {
	digest, err := u.HashV08(entryPoint, chainID, delegate)
	if err != nil {
		return nil, err
	}

	sig, err := signer.Sign(digest)
	if err != nil {
		return nil, fmt.Errorf("erc4337: signV08: %w", err)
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

// Unpack splits p's packed fields into a UserOperation; a 2-to-19-byte EIP-7702 initCode unpacks to EIP7702Marker.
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
		u.PaymasterData = bytes.Clone(p.PaymasterAndData[PaymasterDataOffset:])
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

// GetUserOpHashRequest is getUserOpHash(userOp)'s input on Contract; an EIP-7702 Op needs its sender delegated at the call's block.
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

// GetSenderAddressRequest is getSenderAddress(initCode)'s input on Contract; InitCode is factory ‖ factoryData.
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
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

// HandleOpsRequest is handleOps(ops, beneficiary)'s input on Contract; EntryPoint pays the bundle's collected fees to Beneficiary.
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Ops) == 0 {
		return fmt.Errorf("%w: ops is empty", bind.ErrInvalidRequest)
	}
	for i := range r.Ops {
		if err := r.Ops[i].Validate(); err != nil {
			return fmt.Errorf("ops[%d]: %w", i, err)
		}
	}

	if r.Beneficiary == nil {
		return fmt.Errorf("%w: beneficiary is nil", bind.ErrInvalidRequest)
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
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

	if r.Beneficiary == nil {
		return fmt.Errorf("%w: beneficiary is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DepositToRequest is depositTo(account)'s input on Contract; the amount is opts' value.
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// AddStakeRequest is addStake(unstakeDelaySec)'s input on Contract; the added stake is opts' value.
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.WithdrawAddress == nil {
		return fmt.Errorf("%w: withdraw address is nil", bind.ErrInvalidRequest)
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.WithdrawAddress == nil {
		return fmt.Errorf("%w: withdraw address is nil", bind.ErrInvalidRequest)
	}

	if r.WithdrawAmount == nil || r.WithdrawAmount.Sign() < 0 {
		return fmt.Errorf("%w: withdraw amount is nil or negative", bind.ErrInvalidRequest)
	}

	return nil
}

// IncrementNonceRequest is incrementNonce(key)'s input on Contract; it moves opts.Signer's own sequence for Key.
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

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Key == nil || r.Key.Sign() < 0 || r.Key.BitLen() > MaxNonceKeyBits {
		return fmt.Errorf("%w: key is nil or out of uint192 range", bind.ErrInvalidRequest)
	}

	return nil
}
