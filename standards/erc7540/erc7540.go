// Package erc7540 is a client for ERC-7540 asynchronous vaults, mirroring IERC7540.sol; the ERC-7575 (with ERC-4626, ERC-20 and ERC-165) surface is
// promoted from an embedded *erc7575.ERC7575, whose deposit, mint, withdraw and redeem claim Requests once they are Claimable.
package erc7540

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7575"
)

// IERC7540 mirrors IERC7540.sol, embedding erc7575 since ERC-7540 requires ERC-7575, ERC-4626, ERC-20 and ERC-165.
type IERC7540 interface {
	erc7575.IERC7575

	PendingDepositRequest(ctx context.Context, opts *bind.CallOptions, req *PendingDepositRequestRequest) (*big.Int, error)
	ClaimableDepositRequest(ctx context.Context, opts *bind.CallOptions, req *ClaimableDepositRequestRequest) (*big.Int, error)
	PendingRedeemRequest(ctx context.Context, opts *bind.CallOptions, req *PendingRedeemRequestRequest) (*big.Int, error)
	ClaimableRedeemRequest(ctx context.Context, opts *bind.CallOptions, req *ClaimableRedeemRequestRequest) (*big.Int, error)
	IsOperator(ctx context.Context, opts *bind.CallOptions, req *IsOperatorRequest) (bool, error)
	CallRequestDeposit(ctx context.Context, opts *bind.CallOptions, req *RequestDepositRequest) (*big.Int, error)
	CallRequestRedeem(ctx context.Context, opts *bind.CallOptions, req *RequestRedeemRequest) (*big.Int, error)
	CallSetOperator(ctx context.Context, opts *bind.CallOptions, req *SetOperatorRequest) (bool, error)
	CallDepositWithController(ctx context.Context, opts *bind.CallOptions, req *DepositWithControllerRequest) (*big.Int, error)
	CallMintWithController(ctx context.Context, opts *bind.CallOptions, req *MintWithControllerRequest) (*big.Int, error)

	RequestDeposit(ctx context.Context, opts *bind.TransactOptions, req *RequestDepositRequest) (core.Transaction, *types.Hash, error)
	RequestRedeem(ctx context.Context, opts *bind.TransactOptions, req *RequestRedeemRequest) (core.Transaction, *types.Hash, error)
	SetOperator(ctx context.Context, opts *bind.TransactOptions, req *SetOperatorRequest) (core.Transaction, *types.Hash, error)
	DepositWithController(ctx context.Context, opts *bind.TransactOptions, req *DepositWithControllerRequest) (core.Transaction, *types.Hash, error)
	MintWithController(ctx context.Context, opts *bind.TransactOptions, req *MintWithControllerRequest) (core.Transaction, *types.Hash, error)
}

var _ IERC7540 = (*ERC7540)(nil)

// ERC7540 calls any ERC-7540 vault over a Client; ERC-4626 previews, deposit, mint, withdraw and redeem are redefined to map ERC-7540 reverts, the rest is promoted from *erc7575.ERC7575.
type ERC7540 struct {
	*erc7575.ERC7575

	c rpc.Client
}

// New returns an ERC7540 calling vaults via cli.
func New(cli rpc.Client) *ERC7540 {
	return &ERC7540{
		ERC7575: erc7575.New(cli),
		c:       cli,
	}
}

// PendingDepositRequest returns the assets of req.Controller's request req.RequestID still Pending on req.Contract.
func (e *ERC7540) PendingDepositRequest(ctx context.Context, opts *bind.CallOptions, req *PendingDepositRequestRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: pendingDepositRequest: %w", err)
	}

	calldata, err := EncodePendingDepositRequest(req.RequestID, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: pendingDepositRequest: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: pendingDepositRequest: %w", MapRevertError(err))
	}

	out, err := DecodePendingDepositRequest(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: pendingDepositRequest: %w", err)
	}

	return out, nil
}

// ClaimableDepositRequest returns the assets of req.Controller's request req.RequestID that deposit or mint can claim.
func (e *ERC7540) ClaimableDepositRequest(ctx context.Context, opts *bind.CallOptions, req *ClaimableDepositRequestRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: claimableDepositRequest: %w", err)
	}

	calldata, err := EncodeClaimableDepositRequest(req.RequestID, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: claimableDepositRequest: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: claimableDepositRequest: %w", MapRevertError(err))
	}

	out, err := DecodeClaimableDepositRequest(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: claimableDepositRequest: %w", err)
	}

	return out, nil
}

// PendingRedeemRequest returns the shares of req.Controller's request req.RequestID still Pending on req.Contract.
func (e *ERC7540) PendingRedeemRequest(ctx context.Context, opts *bind.CallOptions, req *PendingRedeemRequestRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: pendingRedeemRequest: %w", err)
	}

	calldata, err := EncodePendingRedeemRequest(req.RequestID, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: pendingRedeemRequest: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: pendingRedeemRequest: %w", MapRevertError(err))
	}

	out, err := DecodePendingRedeemRequest(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: pendingRedeemRequest: %w", err)
	}

	return out, nil
}

// ClaimableRedeemRequest returns the shares of req.Controller's request req.RequestID that redeem or withdraw can claim.
func (e *ERC7540) ClaimableRedeemRequest(ctx context.Context, opts *bind.CallOptions, req *ClaimableRedeemRequestRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: claimableRedeemRequest: %w", err)
	}

	calldata, err := EncodeClaimableRedeemRequest(req.RequestID, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: claimableRedeemRequest: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: claimableRedeemRequest: %w", MapRevertError(err))
	}

	out, err := DecodeClaimableRedeemRequest(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: claimableRedeemRequest: %w", err)
	}

	return out, nil
}

// IsOperator reports whether req.Operator may manage req.Controller's requests on req.Contract.
func (e *ERC7540) IsOperator(ctx context.Context, opts *bind.CallOptions, req *IsOperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7540: isOperator: %w", err)
	}

	calldata, err := EncodeIsOperator(req.Controller, req.Operator)
	if err != nil {
		return false, fmt.Errorf("erc7540: isOperator: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7540: isOperator: %w", MapRevertError(err))
	}

	out, err := DecodeIsOperator(data)
	if err != nil {
		return false, fmt.Errorf("erc7540: isOperator: %w", err)
	}

	return out, nil
}

// CallRequestDeposit runs requestDeposit via eth_call as opts.From: moves req.Assets from req.Owner into a Pending deposit request for req.Controller, returning the requestId, or the revert a real call would hit.
func (e *ERC7540) CallRequestDeposit(ctx context.Context, opts *bind.CallOptions, req *RequestDepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callRequestDeposit: %w", err)
	}

	calldata, err := EncodeRequestDeposit(req.Assets, req.Controller, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRequestDeposit: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRequestDeposit: %w", MapRevertError(err))
	}

	out, err := DecodeRequestDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRequestDeposit: %w", err)
	}

	return out, nil
}

// CallRequestRedeem runs requestRedeem via eth_call as opts.From: takes req.Shares from req.Owner into a Pending redeem request for req.Controller, returning the requestId, or the revert a real call would hit.
func (e *ERC7540) CallRequestRedeem(ctx context.Context, opts *bind.CallOptions, req *RequestRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callRequestRedeem: %w", err)
	}

	calldata, err := EncodeRequestRedeem(req.Shares, req.Controller, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRequestRedeem: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRequestRedeem: %w", MapRevertError(err))
	}

	out, err := DecodeRequestRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRequestRedeem: %w", err)
	}

	return out, nil
}

// CallSetOperator runs setOperator via eth_call as opts.From: grants or revokes req.Operator for the sender's requests, or the revert a real call would hit.
func (e *ERC7540) CallSetOperator(ctx context.Context, opts *bind.CallOptions, req *SetOperatorRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("erc7540: callSetOperator: %w", err)
	}

	calldata, err := EncodeSetOperator(req.Operator, req.Approved)
	if err != nil {
		return false, fmt.Errorf("erc7540: callSetOperator: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("erc7540: callSetOperator: %w", MapRevertError(err))
	}

	out, err := DecodeSetOperator(data)
	if err != nil {
		return false, fmt.Errorf("erc7540: callSetOperator: %w", err)
	}

	return out, nil
}

// CallDepositWithController runs deposit via eth_call as opts.From: claims req.Assets of req.Controller's Claimable deposit as shares for req.Receiver (the ERC-7540 deposit overload), or the revert a real call would hit.
func (e *ERC7540) CallDepositWithController(ctx context.Context, opts *bind.CallOptions, req *DepositWithControllerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callDepositWithController: %w", err)
	}

	calldata, err := EncodeDepositWithController(req.Assets, req.Receiver, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callDepositWithController: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callDepositWithController: %w", MapRevertError(err))
	}

	out, err := DecodeDepositWithController(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callDepositWithController: %w", err)
	}

	return out, nil
}

// CallMintWithController runs mint via eth_call as opts.From: claims exactly req.Shares from req.Controller's Claimable deposit for req.Receiver (the ERC-7540 mint overload), or the revert a real call would hit.
func (e *ERC7540) CallMintWithController(ctx context.Context, opts *bind.CallOptions, req *MintWithControllerRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callMintWithController: %w", err)
	}

	calldata, err := EncodeMintWithController(req.Shares, req.Receiver, req.Controller)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callMintWithController: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callMintWithController: %w", MapRevertError(err))
	}

	out, err := DecodeMintWithController(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callMintWithController: %w", err)
	}

	return out, nil
}

// RequestDeposit sends requestDeposit on req.Contract, signed by opts.Signer: moves req.Assets from req.Owner into a Pending deposit request for req.Controller, returning the requestId.
func (e *ERC7540) RequestDeposit(ctx context.Context, opts *bind.TransactOptions, req *RequestDepositRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: requestDeposit: %w", err)
	}

	calldata, err := EncodeRequestDeposit(req.Assets, req.Controller, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: requestDeposit: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: requestDeposit: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// RequestRedeem sends requestRedeem on req.Contract, signed by opts.Signer: takes req.Shares from req.Owner into a Pending redeem request for req.Controller, returning the requestId.
func (e *ERC7540) RequestRedeem(ctx context.Context, opts *bind.TransactOptions, req *RequestRedeemRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: requestRedeem: %w", err)
	}

	calldata, err := EncodeRequestRedeem(req.Shares, req.Controller, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: requestRedeem: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: requestRedeem: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetOperator sends setOperator on req.Contract, signed by opts.Signer: grants or revokes req.Operator for the sender's requests.
func (e *ERC7540) SetOperator(ctx context.Context, opts *bind.TransactOptions, req *SetOperatorRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: setOperator: %w", err)
	}

	calldata, err := EncodeSetOperator(req.Operator, req.Approved)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: setOperator: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: setOperator: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// DepositWithController sends deposit on req.Contract, signed by opts.Signer: claims req.Assets of req.Controller's Claimable deposit as shares for req.Receiver (the ERC-7540 deposit overload).
func (e *ERC7540) DepositWithController(ctx context.Context, opts *bind.TransactOptions, req *DepositWithControllerRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: depositWithController: %w", err)
	}

	calldata, err := EncodeDepositWithController(req.Assets, req.Receiver, req.Controller)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: depositWithController: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: depositWithController: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// MintWithController sends mint on req.Contract, signed by opts.Signer: claims exactly req.Shares from req.Controller's Claimable deposit for req.Receiver (the ERC-7540 mint overload).
func (e *ERC7540) MintWithController(ctx context.Context, opts *bind.TransactOptions, req *MintWithControllerRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: mintWithController: %w", err)
	}

	calldata, err := EncodeMintWithController(req.Shares, req.Receiver, req.Controller)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: mintWithController: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: mintWithController: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// PreviewDeposit is erc4626 previewDeposit with ERC-7540 reverts mapped; an async deposit vault reverts with ErrAsyncDeposit.
func (e *ERC7540) PreviewDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.PreviewDepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: previewDeposit: %w", err)
	}

	calldata, err := erc4626.EncodePreviewDeposit(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewDeposit: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewDeposit: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodePreviewDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewDeposit: %w", err)
	}

	return out, nil
}

// PreviewMint is erc4626 previewMint with ERC-7540 reverts mapped; an async deposit vault reverts with ErrAsyncDeposit.
func (e *ERC7540) PreviewMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.PreviewMintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: previewMint: %w", err)
	}

	calldata, err := erc4626.EncodePreviewMint(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewMint: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewMint: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodePreviewMint(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewMint: %w", err)
	}

	return out, nil
}

// PreviewWithdraw is erc4626 previewWithdraw with ERC-7540 reverts mapped; an async redeem vault reverts with ErrAsyncRedeem.
func (e *ERC7540) PreviewWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.PreviewWithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: previewWithdraw: %w", err)
	}

	calldata, err := erc4626.EncodePreviewWithdraw(req.Assets)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewWithdraw: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodePreviewWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewWithdraw: %w", err)
	}

	return out, nil
}

// PreviewRedeem is erc4626 previewRedeem with ERC-7540 reverts mapped; an async redeem vault reverts with ErrAsyncRedeem.
func (e *ERC7540) PreviewRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.PreviewRedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: previewRedeem: %w", err)
	}

	calldata, err := erc4626.EncodePreviewRedeem(req.Shares)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewRedeem: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewRedeem: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodePreviewRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: previewRedeem: %w", err)
	}

	return out, nil
}

// CallDeposit runs deposit(assets, receiver) via eth_call as opts.From, mapping ERC-7540 reverts; on an async vault it claims opts.From's Claimable deposit.
func (e *ERC7540) CallDeposit(ctx context.Context, opts *bind.CallOptions, req *erc4626.DepositRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callDeposit: %w", err)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callDeposit: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callDeposit: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeDeposit(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callDeposit: %w", err)
	}

	return out, nil
}

// CallMint runs mint(shares, receiver) via eth_call as opts.From, mapping ERC-7540 reverts; on an async vault it claims opts.From's Claimable deposit.
func (e *ERC7540) CallMint(ctx context.Context, opts *bind.CallOptions, req *erc4626.MintRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callMint: %w", err)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callMint: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callMint: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeMint(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callMint: %w", err)
	}

	return out, nil
}

// CallWithdraw runs withdraw via eth_call as opts.From, mapping ERC-7540 reverts; on an async vault req.Owner is the controller and opts.From must be it or its operator.
func (e *ERC7540) CallWithdraw(ctx context.Context, opts *bind.CallOptions, req *erc4626.WithdrawRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callWithdraw: %w", err)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callWithdraw: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callWithdraw: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeWithdraw(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callWithdraw: %w", err)
	}

	return out, nil
}

// CallRedeem runs redeem via eth_call as opts.From, mapping ERC-7540 reverts; on an async vault req.Owner is the controller and opts.From must be it or its operator.
func (e *ERC7540) CallRedeem(ctx context.Context, opts *bind.CallOptions, req *erc4626.RedeemRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("erc7540: callRedeem: %w", err)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRedeem: %w", err)
	}

	data, err := bind.Call(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRedeem: %w", MapRevertError(err))
	}

	out, err := erc4626.DecodeRedeem(data)
	if err != nil {
		return nil, fmt.Errorf("erc7540: callRedeem: %w", err)
	}

	return out, nil
}

// Deposit sends deposit(assets, receiver) on req.Contract, mapping ERC-7540 reverts; on an async vault it claims the signer's Claimable deposit.
func (e *ERC7540) Deposit(ctx context.Context, opts *bind.TransactOptions, req *erc4626.DepositRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: deposit: %w", err)
	}

	calldata, err := erc4626.EncodeDeposit(req.Assets, req.Receiver)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: deposit: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: deposit: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Mint sends mint(shares, receiver) on req.Contract, mapping ERC-7540 reverts; on an async vault it claims the signer's Claimable deposit.
func (e *ERC7540) Mint(ctx context.Context, opts *bind.TransactOptions, req *erc4626.MintRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: mint: %w", err)
	}

	calldata, err := erc4626.EncodeMint(req.Shares, req.Receiver)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: mint: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: mint: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Withdraw sends withdraw(assets, receiver, owner) on req.Contract, mapping ERC-7540 reverts; on an async vault the signer must be the controller or its operator.
func (e *ERC7540) Withdraw(ctx context.Context, opts *bind.TransactOptions, req *erc4626.WithdrawRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: withdraw: %w", err)
	}

	calldata, err := erc4626.EncodeWithdraw(req.Assets, req.Receiver, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: withdraw: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: withdraw: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// Redeem sends redeem(shares, receiver, owner) on req.Contract, mapping ERC-7540 reverts; on an async vault the signer must be the controller or its operator.
func (e *ERC7540) Redeem(ctx context.Context, opts *bind.TransactOptions, req *erc4626.RedeemRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("erc7540: redeem: %w", err)
	}

	calldata, err := erc4626.EncodeRedeem(req.Shares, req.Receiver, req.Owner)
	if err != nil {
		return nil, nil, fmt.Errorf("erc7540: redeem: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, e.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("erc7540: redeem: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
