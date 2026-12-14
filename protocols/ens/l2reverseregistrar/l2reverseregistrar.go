// Package l2reverseregistrar is a client for ENS's L2ReverseRegistrar, the ENSIP-19 registrar holding primary names for one L2's coin type.
package l2reverseregistrar

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// IL2ReverseRegistrar mirrors IL2ReverseRegistrar, IStandaloneReverseRegistrar, coinType and ERC-165; Base's owner-only migration surface is left out.
type IL2ReverseRegistrar interface {
	erc165.IERC165

	NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error)
	CoinType(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error)
	CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error
	CallSetNameForOwnableWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForOwnableWithSignatureRequest) error

	SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error)
	SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, *types.Hash, error)
	SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, *types.Hash, error)
	SetNameForOwnableWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForOwnableWithSignatureRequest) (core.Transaction, *types.Hash, error)
}

var _ IL2ReverseRegistrar = (*L2ReverseRegistrar)(nil)

// L2ReverseRegistrar calls any L2ReverseRegistrar over a Client; it holds no contract address.
type L2ReverseRegistrar struct {
	*erc165.ERC165

	c rpc.Client
}

// New returns an L2ReverseRegistrar calling deployments via cli.
func New(cli rpc.Client) *L2ReverseRegistrar {
	return &L2ReverseRegistrar{
		ERC165: erc165.New(cli),
		c:      cli,
	}
}

// NameForAddr returns req.Addr's primary name on this chain, "" if unset.
func (l *L2ReverseRegistrar) NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("l2reverseregistrar: nameForAddr: %w", err)
	}

	calldata, err := EncodeNameForAddr(req.Addr)
	if err != nil {
		return "", fmt.Errorf("l2reverseregistrar: nameForAddr: %w", err)
	}

	raw, err := bind.Call(ctx, l.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("l2reverseregistrar: nameForAddr: %w", MapRevertError(err))
	}

	return DecodeNameForAddr(raw)
}

// CoinType returns the ENSIP-11 coin type the registrar names addresses for, 0x80000000 | chainId.
func (l *L2ReverseRegistrar) CoinType(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: coinType: %w", err)
	}

	raw, err := bind.Call(ctx, l.c, opts, req.Contract, EncodeCoinType())
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: coinType: %w", MapRevertError(err))
	}

	return DecodeCoinType(raw)
}

// CallSetNameForAddrWithSignature simulates SetNameForAddrWithSignature with eth_call, checking the coin types, signature and expiry before a relay pays gas.
func (l *L2ReverseRegistrar) CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	if _, err := bind.Call(ctx, l.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForAddrWithSignature: %w", MapRevertError(err))
	}
	return nil
}

// CallSetNameForOwnableWithSignature simulates SetNameForOwnableWithSignature with eth_call, checking ownership, coin types, signature and expiry.
func (l *L2ReverseRegistrar) CallSetNameForOwnableWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForOwnableWithSignatureRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForOwnableWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForOwnableWithSignature(req.ContractAddr, req.Owner, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForOwnableWithSignature: %w", err)
	}

	if _, err := bind.Call(ctx, l.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForOwnableWithSignature: %w", MapRevertError(err))
	}
	return nil
}

// SetName sets the sender's primary name on this chain to req.Name.
func (l *L2ReverseRegistrar) SetName(ctx context.Context, opts *bind.TransactOptions, req *SetNameRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setName: %w", err)
	}

	calldata, err := EncodeSetName(req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setName: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, l.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("l2reverseregistrar: setName: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameForAddr sets req.Addr's primary name; the sender must be req.Addr or the Ownable owner of contract req.Addr.
func (l *L2ReverseRegistrar) SetNameForAddr(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setNameForAddr: %w", err)
	}

	calldata, err := EncodeSetNameForAddr(req.Addr, req.Name)
	if err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setNameForAddr: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, l.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("l2reverseregistrar: setNameForAddr: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameForAddrWithSignature relays req.Addr's signed name; any sender may pay, and the expiry must be within MaxSignatureExpiry of the block.
func (l *L2ReverseRegistrar) SetNameForAddrWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForAddrWithSignatureRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setNameForAddrWithSignature: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, l.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("l2reverseregistrar: setNameForAddrWithSignature: %w", MapRevertError(err))
	}

	return signed, hash, nil
}

// SetNameForOwnableWithSignature relays a contract's name signed by its Ownable owner; any sender may pay.
func (l *L2ReverseRegistrar) SetNameForOwnableWithSignature(ctx context.Context, opts *bind.TransactOptions, req *SetNameForOwnableWithSignatureRequest) (core.Transaction, *types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setNameForOwnableWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForOwnableWithSignature(req.ContractAddr, req.Owner, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return nil, nil, fmt.Errorf("l2reverseregistrar: setNameForOwnableWithSignature: %w", err)
	}

	signed, hash, err := bind.Transact(ctx, l.c, opts, req.Contract, calldata)
	if err != nil {
		return signed, nil, fmt.Errorf("l2reverseregistrar: setNameForOwnableWithSignature: %w", MapRevertError(err))
	}

	return signed, hash, nil
}
