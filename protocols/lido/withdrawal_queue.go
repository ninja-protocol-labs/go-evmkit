package lido

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
)

var _ IWithdrawalQueue = (*WithdrawalQueue)(nil)

// IWithdrawalQueue mirrors WithdrawalQueueERC721: the unstETH NFT through erc721, plus requests, status, hints and claims.
type IWithdrawalQueue interface {
	erc721.IERC721Metadata
	IWithdrawalQueueReader
	IWithdrawalQueueWriter
}

// WithdrawalQueue calls the Lido WithdrawalQueueERC721 contract over a Client, whose promoted ERC-721 methods map only erc721 reverts, so pass their errors to MapRevertError.
// Each request is an unstETH NFT with the request ID as token ID, burned when claimed.
type WithdrawalQueue struct {
	*erc721.ERC721
	*WithdrawalQueueReader
	*WithdrawalQueueWriter
}

// NewWithdrawalQueue returns a WithdrawalQueue calling contracts via c.
func NewWithdrawalQueue(c rpc.Client) *WithdrawalQueue {
	return &WithdrawalQueue{
		ERC721:                erc721.New(c),
		WithdrawalQueueReader: NewWithdrawalQueueReader(c),
		WithdrawalQueueWriter: NewWithdrawalQueueWriter(c),
	}
}
