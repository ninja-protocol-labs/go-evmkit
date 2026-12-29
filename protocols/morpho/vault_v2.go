package morpho

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var _ IVaultV2 = (*VaultV2)(nil)

// IVaultV2 mirrors IVaultV2: an ERC-4626 vault with ERC-2612 share permits whose maxDeposit, maxMint, maxWithdraw and maxRedeem always return 0.
type IVaultV2 interface {
	erc4626.IERC4626
	erc2612.IERC2612Reader
	erc2612.IERC2612Writer
	IVaultV2Reader
	IVaultV2Writer
}

// VaultV2 calls a Morpho Vault V2 over a Client, its deposit, mint, withdraw and redeem coming from the Vault V2 reader and writer, so build it with NewVaultV2 and do not replace its embedded clients; calling through the ERC4626 field skips the opts checks and Vault V2 error mapping.
type VaultV2 struct {
	*erc4626.ERC4626
	*erc2612.ERC2612Reader
	*erc2612.ERC2612Writer
	*VaultV2Reader
	*VaultV2Writer
}

// NewVaultV2 returns a VaultV2 calling contracts via c.
func NewVaultV2(c rpc.Client) *VaultV2 {
	return &VaultV2{
		ERC4626:       erc4626.New(c),
		ERC2612Reader: erc2612.NewERC2612Reader(c),
		ERC2612Writer: erc2612.NewERC2612Writer(c),
		VaultV2Reader: NewVaultV2Reader(c),
		VaultV2Writer: NewVaultV2Writer(c),
	}
}
