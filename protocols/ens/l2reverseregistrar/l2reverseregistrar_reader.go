package l2reverseregistrar

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IL2ReverseRegistrarReader = (*L2ReverseRegistrarReader)(nil)

// IL2ReverseRegistrarReader is the read surface of IL2ReverseRegistrar.
type IL2ReverseRegistrarReader interface {
	NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error)
	CoinType(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error)
	CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error
	CallSetNameForOwnableWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForOwnableWithSignatureRequest) error
}

// L2ReverseRegistrarReader implements IL2ReverseRegistrarReader over a Client.
type L2ReverseRegistrarReader struct {
	c rpc.Client
}

// NewL2ReverseRegistrarReader returns a L2ReverseRegistrarReader calling contracts via c.
func NewL2ReverseRegistrarReader(c rpc.Client) *L2ReverseRegistrarReader {
	return &L2ReverseRegistrarReader{
		c: c,
	}
}

// NameForAddr returns req.Addr's primary name on this chain, "" if unset.
func (r *L2ReverseRegistrarReader) NameForAddr(ctx context.Context, opts *bind.CallOptions, req *AddrRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", fmt.Errorf("l2reverseregistrar: nameForAddr: %w", err)
	}

	calldata, err := EncodeNameForAddr(req.Addr)
	if err != nil {
		return "", fmt.Errorf("l2reverseregistrar: nameForAddr: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return "", fmt.Errorf("l2reverseregistrar: nameForAddr: %w", MapRevertError(err))
	}

	return DecodeNameForAddr(raw)
}

// CoinType returns the ENSIP-11 coin type the registrar names addresses for, 0x80000000 | chainId.
func (r *L2ReverseRegistrarReader) CoinType(ctx context.Context, opts *bind.CallOptions, req *ContractRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: coinType: %w", err)
	}

	raw, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCoinType())
	if err != nil {
		return nil, fmt.Errorf("l2reverseregistrar: coinType: %w", MapRevertError(err))
	}

	return DecodeCoinType(raw)
}

// CallSetNameForAddrWithSignature simulates SetNameForAddrWithSignature with eth_call, checking the coin types, signature and expiry before a relay pays gas.
func (r *L2ReverseRegistrarReader) CallSetNameForAddrWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForAddrWithSignatureRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForAddrWithSignature(req.Addr, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForAddrWithSignature: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForAddrWithSignature: %w", MapRevertError(err))
	}
	return nil
}

// CallSetNameForOwnableWithSignature simulates SetNameForOwnableWithSignature with eth_call, checking ownership, coin types, signature and expiry.
func (r *L2ReverseRegistrarReader) CallSetNameForOwnableWithSignature(ctx context.Context, opts *bind.CallOptions, req *SetNameForOwnableWithSignatureRequest) error {
	if err := req.Validate(); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForOwnableWithSignature: %w", err)
	}

	calldata, err := EncodeSetNameForOwnableWithSignature(req.ContractAddr, req.Owner, req.SignatureExpiry, req.Name, req.CoinTypes, req.Signature)
	if err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForOwnableWithSignature: %w", err)
	}

	if _, err := bind.Call(ctx, r.c, opts, req.Contract, calldata); err != nil {
		return fmt.Errorf("l2reverseregistrar: callSetNameForOwnableWithSignature: %w", MapRevertError(err))
	}
	return nil
}
