package etherfi

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var _ IWithdrawRequestNFT = (*WithdrawRequestNFT)(nil)

// IWithdrawRequestNFT mirrors WithdrawRequestNFT: the request NFT through erc721, plus request state, finalization and claims.
type IWithdrawRequestNFT interface {
	erc721.IERC721Metadata
	IWithdrawRequestNFTReader
	IWithdrawRequestNFTWriter
}

// WithdrawRequestNFT calls the ether.fi WithdrawRequestNFT contract over a Client, whose promoted ERC-721 methods map only erc721 reverts, so pass their errors to MapRevertError.
// Each request is an NFT with the request ID as token ID, burned when claimed; check IsValid too, since the guardian can invalidate a request.
type WithdrawRequestNFT struct {
	*erc721.ERC721
	*WithdrawRequestNFTReader
	*WithdrawRequestNFTWriter
}

// NewWithdrawRequestNFT returns a WithdrawRequestNFT calling contracts via c.
func NewWithdrawRequestNFT(c rpc.Client) *WithdrawRequestNFT {
	return &WithdrawRequestNFT{
		ERC721:                   erc721.New(c),
		WithdrawRequestNFTReader: NewWithdrawRequestNFTReader(c),
		WithdrawRequestNFTWriter: NewWithdrawRequestNFTWriter(c),
	}
}
