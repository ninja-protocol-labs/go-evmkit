// Package link is a client for the Chainlink LINK token, an ERC-20 with the ERC-677 transferAndCall that VRF, Automation, Functions and Staking are funded through.
// Bridged LINK on some chains lacks increaseApproval and decreaseApproval, so only the ERC-20 approve is exposed.
package link

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
)

var _ ILinkToken = (*LinkToken)(nil)

// ILinkToken mirrors LinkTokenInterface without the approval helpers, embedding erc20 for the shared ERC-20 surface.
type ILinkToken interface {
	erc20.IERC20Metadata
	ILinkTokenWriter
}

// LinkToken calls any LINK token over a Client and holds no contract address, promoting ERC-20 methods from the embedded *erc20.ERC20.
type LinkToken struct {
	*erc20.ERC20
	*LinkTokenWriter
}

// New returns a LinkToken calling tokens via c.
func New(c rpc.Client) *LinkToken {
	return &LinkToken{
		ERC20:           erc20.New(c),
		LinkTokenWriter: NewLinkTokenWriter(c),
	}
}
