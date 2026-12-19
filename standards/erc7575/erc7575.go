// Package erc7575 is a client for ERC-7575 multi-asset vaults, mirroring IERC7575.sol, with the ERC-4626 (with ERC-20) and ERC-165 surfaces promoted from embedded *erc4626.ERC4626 and *erc165.ERC165.
// Call ERC-20 methods on Share's address, which may differ from the vault.
package erc7575

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IERC7575 = (*ERC7575)(nil)

// IERC7575 mirrors IERC7575.sol and IERC7575Share, embedding erc4626 and erc165 since ERC-7575 requires ERC-4626, ERC-20 and ERC-165.
type IERC7575 interface {
	erc4626.IERC4626
	erc165.IERC165
	IERC7575Reader
}

// ERC7575 calls any ERC-7575 vault or share token over a Client and holds no address.
type ERC7575 struct {
	*erc4626.ERC4626
	*erc165.ERC165
	*ERC7575Reader
}

// New returns an ERC7575 calling vaults and share tokens via c.
func New(c rpc.Client) *ERC7575 {
	return &ERC7575{
		ERC4626:       erc4626.New(c),
		ERC165:        erc165.New(c),
		ERC7575Reader: NewERC7575Reader(c),
	}
}
