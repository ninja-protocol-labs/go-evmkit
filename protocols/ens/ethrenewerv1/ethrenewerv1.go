// Package ethrenewerv1 is a client for ENS v2's ETHRenewerV1, the .eth renewer for premigrated v1 names that mirrors each renewal to the v1 BaseRegistrar and NameWrapper.
package ethrenewerv1

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc173"
)

var _ IETHRenewerV1 = (*ETHRenewerV1)(nil)

// IETHRenewerV1 mirrors ETHRenewerV1: IETHRenewer and IRentPriceOracleProvider, shared with ethregistrar, plus the v1 sync and Ownable admin surface.
type IETHRenewerV1 interface {
	erc173.IERC173
	IETHRenewerV1Reader
	IETHRenewerV1Writer
}

// ETHRenewerV1 calls any ETHRenewerV1 deployment over a Client and holds no contract address.
type ETHRenewerV1 struct {
	*erc173.ERC173
	*ETHRenewerV1Reader
	*ETHRenewerV1Writer
}

// New returns an ETHRenewerV1 calling deployments via c.
func New(c rpc.Client) *ETHRenewerV1 {
	return &ETHRenewerV1{
		ERC173:             erc173.New(c),
		ETHRenewerV1Reader: NewETHRenewerV1Reader(c),
		ETHRenewerV1Writer: NewETHRenewerV1Writer(c),
	}
}
