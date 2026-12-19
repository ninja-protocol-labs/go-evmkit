package erc7769

import (
	"fmt"
	"math"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4337"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// GasEstimate is eth_estimateUserOperationGas's result, where the paymaster limits are nil when the bundler omits them.
type GasEstimate struct {
	PreVerificationGas            *big.Int
	VerificationGasLimit          *big.Int
	CallGasLimit                  *big.Int
	PaymasterVerificationGasLimit *big.Int
	PaymasterPostOpGasLimit       *big.Int
}

func NewGasEstimate(preVerificationGas, verificationGasLimit, callGasLimit, paymasterVerificationGasLimit, paymasterPostOpGasLimit *big.Int) *GasEstimate {
	return &GasEstimate{
		PreVerificationGas:            preVerificationGas,
		VerificationGasLimit:          verificationGasLimit,
		CallGasLimit:                  callGasLimit,
		PaymasterVerificationGasLimit: paymasterVerificationGasLimit,
		PaymasterPostOpGasLimit:       paymasterPostOpGasLimit,
	}
}

// UserOperationByHash is eth_getUserOperationByHash's result, where TransactionHash, BlockHash and BlockNumber stay unset while the op is pending.
type UserOperationByHash struct {
	Op              *erc4337.UserOperation
	Authorization   *core.Authorization
	EntryPoint      *types.Address
	BlockNumber     uint64
	BlockHash       *types.Hash
	TransactionHash *types.Hash
}

func NewUserOperationByHash(op *erc4337.UserOperation, authorization *core.Authorization, entryPoint *types.Address, blockNumber uint64, blockHash, transactionHash *types.Hash) *UserOperationByHash {
	return &UserOperationByHash{
		Op:              op,
		Authorization:   authorization,
		EntryPoint:      entryPoint,
		BlockNumber:     blockNumber,
		BlockHash:       blockHash,
		TransactionHash: transactionHash,
	}
}

// Pending reports whether the op is still in the bundler mempool.
func (u *UserOperationByHash) Pending() bool {
	return u.TransactionHash == nil
}

// UserOperationReceipt is eth_getUserOperationReceipt's result, where Logs are this op's only and Receipt is the whole bundle's.
type UserOperationReceipt struct {
	UserOpHash    *types.Hash
	EntryPoint    *types.Address
	Sender        *types.Address
	Nonce         *big.Int
	Paymaster     *types.Address
	ActualGasCost *big.Int
	ActualGasUsed *big.Int
	Success       bool
	Reason        []byte
	Logs          []core.Log
	Receipt       *core.Receipt
}

func NewUserOperationReceipt(userOpHash *types.Hash, entryPoint, sender *types.Address, nonce *big.Int, paymaster *types.Address, actualGasCost, actualGasUsed *big.Int, success bool, reason []byte, logs []core.Log, receipt *core.Receipt) *UserOperationReceipt {
	return &UserOperationReceipt{
		UserOpHash:    userOpHash,
		EntryPoint:    entryPoint,
		Sender:        sender,
		Nonce:         nonce,
		Paymaster:     paymaster,
		ActualGasCost: actualGasCost,
		ActualGasUsed: actualGasUsed,
		Success:       success,
		Reason:        reason,
		Logs:          logs,
		Receipt:       receipt,
	}
}

// SendUserOperationRequest carries a fully priced and signed op, where Authorization is the sender's eip7702Auth, set only to change its delegation.
type SendUserOperationRequest struct {
	EntryPoint    *types.Address
	Op            *erc4337.UserOperation
	Authorization *core.Authorization
}

func NewSendUserOperationRequest(entryPoint *types.Address, op *erc4337.UserOperation, authorization *core.Authorization) *SendUserOperationRequest {
	return &SendUserOperationRequest{
		EntryPoint:    entryPoint,
		Op:            op,
		Authorization: authorization,
	}
}

func (r *SendUserOperationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.EntryPoint == nil || r.EntryPoint.IsZero() {
		return fmt.Errorf("%w: entry point is nil or zero", bind.ErrInvalidRequest)
	}

	if err := r.Op.Validate(); err != nil {
		return fmt.Errorf("op: %w", err)
	}

	if len(r.Op.Signature) == 0 {
		return fmt.Errorf("op: %w: signature is empty", bind.ErrInvalidRequest)
	}

	if r.Authorization != nil {
		if r.Authorization.ChainID == nil || r.Authorization.ChainID.Sign() < 0 || r.Authorization.ChainID.BitLen() > 256 {
			return fmt.Errorf("authorization: %w: chain id is nil or out of uint256 range", bind.ErrInvalidRequest)
		}
		if r.Authorization.Address == nil {
			return fmt.Errorf("authorization: %w: address is nil", bind.ErrInvalidRequest)
		}
		if r.Authorization.Nonce == math.MaxUint64 {
			return fmt.Errorf("authorization: %w: nonce 2^64-1 is never applied (EIP-7702)", bind.ErrInvalidRequest)
		}
		if r.Authorization.Signature.IsZero() {
			return fmt.Errorf("authorization: %w: authorization is unsigned", bind.ErrInvalidRequest)
		}
		authority, err := r.Authorization.Authority()
		if err != nil {
			return fmt.Errorf("authorization: %w: %w", bind.ErrInvalidRequest, err)
		}
		if !authority.Equal(r.Op.Sender) {
			return fmt.Errorf("authorization: %w: signed by %s, not the sender %s", bind.ErrInvalidRequest, authority, r.Op.Sender)
		}
	}

	return nil
}

// EstimateUserOperationGasRequest carries an op whose gas and fee fields may be nil, and an unsigned Authorization is sent with a zero signature.
type EstimateUserOperationGasRequest struct {
	EntryPoint    *types.Address
	Op            *erc4337.UserOperation
	Authorization *core.Authorization
	StateOverride *rpc.StateOverride
}

func NewEstimateUserOperationGasRequest(entryPoint *types.Address, op *erc4337.UserOperation, authorization *core.Authorization, stateOverride *rpc.StateOverride) *EstimateUserOperationGasRequest {
	return &EstimateUserOperationGasRequest{
		EntryPoint:    entryPoint,
		Op:            op,
		Authorization: authorization,
		StateOverride: stateOverride,
	}
}

func (r *EstimateUserOperationGasRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.EntryPoint == nil || r.EntryPoint.IsZero() {
		return fmt.Errorf("%w: entry point is nil or zero", bind.ErrInvalidRequest)
	}

	if r.Op == nil {
		return fmt.Errorf("op: %w: user operation is nil", bind.ErrInvalidRequest)
	}

	op := *r.Op
	if op.CallGasLimit == nil {
		op.CallGasLimit = new(big.Int)
	}
	if op.VerificationGasLimit == nil {
		op.VerificationGasLimit = new(big.Int)
	}
	if op.PreVerificationGas == nil {
		op.PreVerificationGas = new(big.Int)
	}
	if op.MaxFeePerGas == nil {
		op.MaxFeePerGas = new(big.Int)
	}
	if op.MaxPriorityFeePerGas == nil {
		op.MaxPriorityFeePerGas = new(big.Int)
	}
	if op.Paymaster != nil && op.PaymasterVerificationGasLimit == nil {
		op.PaymasterVerificationGasLimit = new(big.Int)
	}
	if op.Paymaster != nil && op.PaymasterPostOpGasLimit == nil {
		op.PaymasterPostOpGasLimit = new(big.Int)
	}
	if err := op.Validate(); err != nil {
		return fmt.Errorf("op: %w", err)
	}

	if r.Authorization != nil {
		if r.Authorization.ChainID == nil || r.Authorization.ChainID.Sign() < 0 || r.Authorization.ChainID.BitLen() > 256 {
			return fmt.Errorf("authorization: %w: chain id is nil or out of uint256 range", bind.ErrInvalidRequest)
		}
		if r.Authorization.Address == nil {
			return fmt.Errorf("authorization: %w: address is nil", bind.ErrInvalidRequest)
		}
		if r.Authorization.Nonce == math.MaxUint64 {
			return fmt.Errorf("authorization: %w: nonce 2^64-1 is never applied (EIP-7702)", bind.ErrInvalidRequest)
		}
	}

	if r.StateOverride != nil {
		if err := r.StateOverride.Validate(); err != nil {
			return fmt.Errorf("state override: %w", err)
		}
	}

	return nil
}

type UserOperationHashRequest struct {
	Hash *types.Hash
}

func NewUserOperationHashRequest(hash *types.Hash) *UserOperationHashRequest {
	return &UserOperationHashRequest{
		Hash: hash,
	}
}

func (r *UserOperationHashRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Hash == nil {
		return fmt.Errorf("%w: hash is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// authorizationJSON is ERC-7769's eip7702Auth tuple.
type authorizationJSON struct {
	ChainID string `json:"chainId"`
	Address string `json:"address"`
	Nonce   string `json:"nonce"`
	YParity string `json:"yParity"`
	R       string `json:"r"`
	S       string `json:"s"`
}

// userOperationJSON is ERC-7769's UserOperation object, where empty strings are left out.
type userOperationJSON struct {
	Sender                        string             `json:"sender"`
	Nonce                         string             `json:"nonce"`
	Factory                       string             `json:"factory,omitzero"`
	FactoryData                   string             `json:"factoryData,omitzero"`
	CallData                      string             `json:"callData"`
	CallGasLimit                  string             `json:"callGasLimit,omitzero"`
	VerificationGasLimit          string             `json:"verificationGasLimit,omitzero"`
	PreVerificationGas            string             `json:"preVerificationGas,omitzero"`
	MaxFeePerGas                  string             `json:"maxFeePerGas,omitzero"`
	MaxPriorityFeePerGas          string             `json:"maxPriorityFeePerGas,omitzero"`
	Paymaster                     string             `json:"paymaster,omitzero"`
	PaymasterVerificationGasLimit string             `json:"paymasterVerificationGasLimit,omitzero"`
	PaymasterPostOpGasLimit       string             `json:"paymasterPostOpGasLimit,omitzero"`
	PaymasterData                 string             `json:"paymasterData,omitzero"`
	Signature                     string             `json:"signature"`
	EIP7702Auth                   *authorizationJSON `json:"eip7702Auth,omitzero"`
}

// newUserOperationJSON encodes op and auth, leaving nil gas fields out and defaulting factory and paymaster data to 0x when their address is set.
// shortMarker sends the EIP-7702 marker as "0x7702", and paymasterData carries the v0.9 signature suffix.
func newUserOperationJSON(op *erc4337.UserOperation, auth *core.Authorization, shortMarker bool) (*userOperationJSON, error) {
	out := &userOperationJSON{
		Sender:    op.Sender.String(),
		CallData:  encoding.Hex.EncodePrefixed(op.CallData),
		Signature: encoding.Hex.EncodePrefixed(op.Signature),
	}

	var err error
	if out.Nonce, err = encoding.Hex.EncodeBig(op.Nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}

	if op.Factory != nil {
		out.Factory = op.Factory.String()
		out.FactoryData = encoding.Hex.EncodePrefixed(op.FactoryData)
	}
	if shortMarker && op.IsEIP7702() {
		out.Factory = "0x7702"
	}

	if op.Paymaster != nil {
		out.Paymaster = op.Paymaster.String()
		out.PaymasterData = encoding.Hex.EncodePrefixed(op.EncodePaymasterData())
	}

	if op.CallGasLimit != nil {
		if out.CallGasLimit, err = encoding.Hex.EncodeBig(op.CallGasLimit); err != nil {
			return nil, fmt.Errorf("callGasLimit: %w", err)
		}
	}
	if op.VerificationGasLimit != nil {
		if out.VerificationGasLimit, err = encoding.Hex.EncodeBig(op.VerificationGasLimit); err != nil {
			return nil, fmt.Errorf("verificationGasLimit: %w", err)
		}
	}
	if op.PreVerificationGas != nil {
		if out.PreVerificationGas, err = encoding.Hex.EncodeBig(op.PreVerificationGas); err != nil {
			return nil, fmt.Errorf("preVerificationGas: %w", err)
		}
	}
	if op.MaxFeePerGas != nil {
		if out.MaxFeePerGas, err = encoding.Hex.EncodeBig(op.MaxFeePerGas); err != nil {
			return nil, fmt.Errorf("maxFeePerGas: %w", err)
		}
	}
	if op.MaxPriorityFeePerGas != nil {
		if out.MaxPriorityFeePerGas, err = encoding.Hex.EncodeBig(op.MaxPriorityFeePerGas); err != nil {
			return nil, fmt.Errorf("maxPriorityFeePerGas: %w", err)
		}
	}
	if op.PaymasterVerificationGasLimit != nil {
		if out.PaymasterVerificationGasLimit, err = encoding.Hex.EncodeBig(op.PaymasterVerificationGasLimit); err != nil {
			return nil, fmt.Errorf("paymasterVerificationGasLimit: %w", err)
		}
	}
	if op.PaymasterPostOpGasLimit != nil {
		if out.PaymasterPostOpGasLimit, err = encoding.Hex.EncodeBig(op.PaymasterPostOpGasLimit); err != nil {
			return nil, fmt.Errorf("paymasterPostOpGasLimit: %w", err)
		}
	}

	if auth == nil {
		return out, nil
	}

	out.EIP7702Auth = &authorizationJSON{
		Address: auth.Address.String(),
		Nonce:   encoding.Hex.EncodeUint64(auth.Nonce),
		YParity: "0x0",
		R:       "0x0",
		S:       "0x0",
	}
	if out.EIP7702Auth.ChainID, err = encoding.Hex.EncodeBig(auth.ChainID); err != nil {
		return nil, fmt.Errorf("eip7702Auth: chainId: %w", err)
	}
	if !auth.Signature.IsZero() {
		out.EIP7702Auth.YParity = encoding.Hex.EncodeUint64(auth.Signature.V().Uint64())
		if out.EIP7702Auth.R, err = encoding.Hex.EncodeBig(auth.Signature.R()); err != nil {
			return nil, fmt.Errorf("eip7702Auth: r: %w", err)
		}
		if out.EIP7702Auth.S, err = encoding.Hex.EncodeBig(auth.Signature.S()); err != nil {
			return nil, fmt.Errorf("eip7702Auth: s: %w", err)
		}
	}
	return out, nil
}

// userOperation decodes j, where absent factory, paymaster and their gas fields stay nil, a "0x7702" factory becomes erc4337.EIP7702Marker, and a v0.9 suffix becomes PaymasterSignature.
func (j *userOperationJSON) userOperation() (*erc4337.UserOperation, *core.Authorization, error) {
	sender, err := types.NewAddressFromHex(j.Sender)
	if err != nil {
		return nil, nil, fmt.Errorf("sender: %w", err)
	}
	nonce, err := encoding.Hex.DecodeBig(j.Nonce)
	if err != nil {
		return nil, nil, fmt.Errorf("nonce: %w", err)
	}
	callData, err := encoding.Hex.Decode(j.CallData)
	if err != nil {
		return nil, nil, fmt.Errorf("callData: %w", err)
	}
	signature, err := encoding.Hex.Decode(j.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("signature: %w", err)
	}
	op := &erc4337.UserOperation{
		Sender:    sender,
		Nonce:     nonce,
		CallData:  callData,
		Signature: signature,
	}

	if j.Factory == "0x7702" {
		op.Factory = erc4337.EIP7702Marker.Copy()
	} else if j.Factory != "" {
		if op.Factory, err = types.NewAddressFromHex(j.Factory); err != nil {
			return nil, nil, fmt.Errorf("factory: %w", err)
		}
	}
	if op.Factory != nil {
		if op.FactoryData, err = encoding.Hex.Decode(j.FactoryData); err != nil {
			return nil, nil, fmt.Errorf("factoryData: %w", err)
		}
	}

	if j.Paymaster != "" {
		if op.Paymaster, err = types.NewAddressFromHex(j.Paymaster); err != nil {
			return nil, nil, fmt.Errorf("paymaster: %w", err)
		}
		var data []byte
		if data, err = encoding.Hex.Decode(j.PaymasterData); err != nil {
			return nil, nil, fmt.Errorf("paymasterData: %w", err)
		}
		op.PaymasterData, op.PaymasterSignature = erc4337.DecodePaymasterData(data)
	}

	if j.CallGasLimit != "" {
		if op.CallGasLimit, err = encoding.Hex.DecodeBig(j.CallGasLimit); err != nil {
			return nil, nil, fmt.Errorf("callGasLimit: %w", err)
		}
	}
	if j.VerificationGasLimit != "" {
		if op.VerificationGasLimit, err = encoding.Hex.DecodeBig(j.VerificationGasLimit); err != nil {
			return nil, nil, fmt.Errorf("verificationGasLimit: %w", err)
		}
	}
	if j.PreVerificationGas != "" {
		if op.PreVerificationGas, err = encoding.Hex.DecodeBig(j.PreVerificationGas); err != nil {
			return nil, nil, fmt.Errorf("preVerificationGas: %w", err)
		}
	}
	if j.MaxFeePerGas != "" {
		if op.MaxFeePerGas, err = encoding.Hex.DecodeBig(j.MaxFeePerGas); err != nil {
			return nil, nil, fmt.Errorf("maxFeePerGas: %w", err)
		}
	}
	if j.MaxPriorityFeePerGas != "" {
		if op.MaxPriorityFeePerGas, err = encoding.Hex.DecodeBig(j.MaxPriorityFeePerGas); err != nil {
			return nil, nil, fmt.Errorf("maxPriorityFeePerGas: %w", err)
		}
	}
	if j.PaymasterVerificationGasLimit != "" {
		if op.PaymasterVerificationGasLimit, err = encoding.Hex.DecodeBig(j.PaymasterVerificationGasLimit); err != nil {
			return nil, nil, fmt.Errorf("paymasterVerificationGasLimit: %w", err)
		}
	}
	if j.PaymasterPostOpGasLimit != "" {
		if op.PaymasterPostOpGasLimit, err = encoding.Hex.DecodeBig(j.PaymasterPostOpGasLimit); err != nil {
			return nil, nil, fmt.Errorf("paymasterPostOpGasLimit: %w", err)
		}
	}

	if j.EIP7702Auth == nil {
		return op, nil, nil
	}

	chainID, err := encoding.Hex.DecodeBig(j.EIP7702Auth.ChainID)
	if err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: chainId: %w", err)
	}
	delegate, err := types.NewAddressFromHex(j.EIP7702Auth.Address)
	if err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: address: %w", err)
	}
	authNonce, err := encoding.Hex.DecodeUint64(j.EIP7702Auth.Nonce)
	if err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: nonce: %w", err)
	}
	yParity, err := encoding.Hex.DecodeUint64(j.EIP7702Auth.YParity)
	if err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: yParity: %w", err)
	}
	r, err := encoding.Hex.DecodeBig(j.EIP7702Auth.R)
	if err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: r: %w", err)
	}
	s, err := encoding.Hex.DecodeBig(j.EIP7702Auth.S)
	if err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: s: %w", err)
	}
	if yParity > 1 || r.BitLen() > 256 || s.BitLen() > 256 {
		return nil, nil, fmt.Errorf("eip7702Auth: signature out of range")
	}

	auth := core.NewAuthorization(chainID, delegate, authNonce)
	if r.Sign() == 0 && s.Sign() == 0 {
		return op, auth, nil
	}
	sig := make([]byte, types.SignatureLength)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:64])
	sig[64] = byte(yParity)
	if auth.Signature, err = types.NewSignatureFromBytes(sig); err != nil {
		return nil, nil, fmt.Errorf("eip7702Auth: %w", err)
	}
	return op, auth, nil
}

// gasEstimateJSON is eth_estimateUserOperationGas's result object.
type gasEstimateJSON struct {
	PreVerificationGas            string `json:"preVerificationGas"`
	VerificationGasLimit          string `json:"verificationGasLimit"`
	CallGasLimit                  string `json:"callGasLimit"`
	PaymasterVerificationGasLimit string `json:"paymasterVerificationGasLimit"`
	PaymasterPostOpGasLimit       string `json:"paymasterPostOpGasLimit"`
}

// userOperationByHashJSON accepts the op both nested under userOperation (eth-infinitism, Alto, Rundler) and inlined (ERC-7769 text).
type userOperationByHashJSON struct {
	userOperationJSON `json:",inline"`
	UserOperation     *userOperationJSON `json:"userOperation"`
	EntryPoint        string             `json:"entryPoint"`
	BlockNumber       string             `json:"blockNumber"`
	BlockHash         string             `json:"blockHash"`
	TransactionHash   string             `json:"transactionHash"`
}

// userOperationReceiptJSON is eth_getUserOperationReceipt's result object.
type userOperationReceiptJSON struct {
	UserOpHash    string        `json:"userOpHash"`
	EntryPoint    string        `json:"entryPoint"`
	Sender        string        `json:"sender"`
	Nonce         string        `json:"nonce"`
	Paymaster     string        `json:"paymaster"`
	ActualGasCost string        `json:"actualGasCost"`
	ActualGasUsed string        `json:"actualGasUsed"`
	Success       *bool         `json:"success"`
	Reason        string        `json:"reason"`
	Logs          []core.Log    `json:"logs"`
	Receipt       *core.Receipt `json:"receipt"`
}

// userOperationReceipt decodes j, where an empty or zero paymaster becomes nil, and a missing success or receipt, or a disagreeing UserOperationEvent in the bundle receipt, is an error.
func (j *userOperationReceiptJSON) userOperationReceipt() (*UserOperationReceipt, error) {
	userOpHash, err := types.NewHashFromHex(j.UserOpHash)
	if err != nil {
		return nil, fmt.Errorf("userOpHash: %w", err)
	}
	entryPoint, err := types.NewAddressFromHex(j.EntryPoint)
	if err != nil {
		return nil, fmt.Errorf("entryPoint: %w", err)
	}
	sender, err := types.NewAddressFromHex(j.Sender)
	if err != nil {
		return nil, fmt.Errorf("sender: %w", err)
	}
	nonce, err := encoding.Hex.DecodeBig(j.Nonce)
	if err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	actualGasCost, err := encoding.Hex.DecodeBig(j.ActualGasCost)
	if err != nil {
		return nil, fmt.Errorf("actualGasCost: %w", err)
	}
	actualGasUsed, err := encoding.Hex.DecodeBig(j.ActualGasUsed)
	if err != nil {
		return nil, fmt.Errorf("actualGasUsed: %w", err)
	}
	if j.Success == nil {
		return nil, fmt.Errorf("success is missing")
	}

	var paymaster *types.Address
	if j.Paymaster != "" && j.Paymaster != "0x" {
		if paymaster, err = types.NewAddressFromHex(j.Paymaster); err != nil {
			return nil, fmt.Errorf("paymaster: %w", err)
		}
		if paymaster.IsZero() {
			paymaster = nil
		}
	}

	var reason []byte
	if j.Reason != "" {
		if reason, err = encoding.Hex.Decode(j.Reason); err != nil {
			return nil, fmt.Errorf("reason: %w", err)
		}
	}

	if j.Receipt == nil {
		return nil, fmt.Errorf("receipt is missing")
	}
	if *j.Success && !j.Receipt.Success() {
		return nil, fmt.Errorf("success is true but the bundle transaction failed")
	}
	for i := range j.Logs {
		if err := j.Receipt.CheckLog(&j.Logs[i]); err != nil {
			return nil, fmt.Errorf("logs[%d]: %w", i, err)
		}
	}

	var event *erc4337.UserOperationEvent
	for i := range j.Receipt.Logs {
		if !j.Receipt.Logs[i].Address.Equal(entryPoint) || len(j.Receipt.Logs[i].Topics) != 4 || !j.Receipt.Logs[i].Topics[1].Equal(userOpHash) {
			continue
		}
		found, err := erc4337.ExtractUserOperationEvents(j.Receipt.Logs[i : i+1])
		if err != nil {
			return nil, fmt.Errorf("receipt.logs[%d]: %w", i, err)
		}
		if len(found) == 0 {
			continue
		}
		if j.Receipt.Logs[i].Removed {
			return nil, fmt.Errorf("receipt.logs[%d]: UserOperationEvent is removed", i)
		}
		if event != nil {
			return nil, fmt.Errorf("receipt.logs[%d]: duplicate UserOperationEvent", i)
		}
		event = &found[0]
	}
	if event != nil {
		eventPaymaster := event.Paymaster
		if eventPaymaster.IsZero() {
			eventPaymaster = nil
		}
		switch {
		case event.Success != *j.Success:
			return nil, fmt.Errorf("success is %t but UserOperationEvent says %t", *j.Success, event.Success)
		case !event.Sender.Equal(sender):
			return nil, fmt.Errorf("sender is %s but UserOperationEvent says %s", sender, event.Sender)
		case event.Nonce.Cmp(nonce) != 0:
			return nil, fmt.Errorf("nonce is %s but UserOperationEvent says %s", nonce, event.Nonce)
		case event.ActualGasCost.Cmp(actualGasCost) != 0:
			return nil, fmt.Errorf("actualGasCost is %s but UserOperationEvent says %s", actualGasCost, event.ActualGasCost)
		case event.ActualGasUsed.Cmp(actualGasUsed) != 0:
			return nil, fmt.Errorf("actualGasUsed is %s but UserOperationEvent says %s", actualGasUsed, event.ActualGasUsed)
		case (paymaster == nil) != (eventPaymaster == nil) || paymaster != nil && !paymaster.Equal(eventPaymaster):
			return nil, fmt.Errorf("paymaster is %v but UserOperationEvent says %v", paymaster, eventPaymaster)
		}
	}

	return NewUserOperationReceipt(userOpHash, entryPoint, sender, nonce, paymaster, actualGasCost, actualGasUsed, *j.Success, reason, j.Logs, j.Receipt), nil
}
