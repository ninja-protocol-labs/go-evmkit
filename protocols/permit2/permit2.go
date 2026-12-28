// Package permit2 is a client for Uniswap's Permit2 (AllowanceTransfer and SignatureTransfer), mirroring solidity/interfaces/IPermit2.sol.
package permit2

import (
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IPermit2 = (*Permit2)(nil)

var defaultPermit2Address = types.MustNewAddressFromHex("0x000000000022D473030F116dDEE9F6B43aC78BA3")

// DefaultPermit2Address returns Permit2's canonical CREATE2 address, identical on nearly every EVM chain.
func DefaultPermit2Address() *types.Address {
	return defaultPermit2Address.Copy()
}

// IEIP712 is DOMAIN_SEPARATOR(), which IAllowanceTransfer and ISignatureTransfer both inherit.
type IEIP712 interface {
	IEIP712Reader
}

// IAllowanceTransfer mirrors IAllowanceTransfer.sol.
type IAllowanceTransfer interface {
	IEIP712
	IAllowanceTransferReader
	IAllowanceTransferWriter
}

// ISignatureTransfer mirrors ISignatureTransfer.sol.
type ISignatureTransfer interface {
	IEIP712
	ISignatureTransferReader
	ISignatureTransferWriter
}

// IPermit2 mirrors IPermit2.sol.
type IPermit2 interface {
	IAllowanceTransfer
	ISignatureTransfer
}

// Permit2 calls any Permit2 deployment over a Client.
type Permit2 struct {
	*EIP712Reader
	*AllowanceTransferReader
	*AllowanceTransferWriter
	*SignatureTransferReader
	*SignatureTransferWriter
}

// New returns a Permit2 calling contracts via c.
func New(c rpc.Client) *Permit2 {
	return &Permit2{
		EIP712Reader:            NewEIP712Reader(c),
		AllowanceTransferReader: NewAllowanceTransferReader(c),
		AllowanceTransferWriter: NewAllowanceTransferWriter(c),
		SignatureTransferReader: NewSignatureTransferReader(c),
		SignatureTransferWriter: NewSignatureTransferWriter(c),
	}
}
