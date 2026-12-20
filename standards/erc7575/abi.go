package erc7575

import (
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
)

var (
	shareFn = abi.NewFunction("share", nil, abi.NewTypes(abi.Address))
	vaultFn = abi.NewFunction("vault", abi.NewTypes(abi.Address), abi.NewTypes(abi.Address))
)

// Events from ERC-7575's share token, for decoding logs via Event.Decode.
var vaultUpdateEvent = abi.NewEvent("VaultUpdate", []abi.EventParam{
	{Type: abi.Address, Indexed: true},
	{Type: abi.Address},
}, false)

// InterfaceID is the ERC-165 id an ERC-7575 vault reports: IERC4626's id XOR share()'s selector.
var InterfaceID = erc165.InterfaceID{0x2f, 0x0a, 0x18, 0xc5}

// ShareInterfaceID is the ERC-165 id an ERC-7575 share token reports: vault(address)'s selector.
var ShareInterfaceID = erc165.InterfaceID{0xf8, 0x15, 0xc0, 0x3d}

// EncodeShare returns the calldata for share().
func EncodeShare() []byte {
	return shareFn.SelectorBytes()
}

// DecodeShare decodes the share token address share() returned.
func DecodeShare(data []byte) (*types.Address, error) {
	out, err := shareFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc7575: decodeShare: %w", err)
	}
	return out, nil
}

// EncodeVault returns the calldata for vault(asset).
func EncodeVault(asset *types.Address) ([]byte, error) {
	data, err := vaultFn.EncodeCall(asset)
	if err != nil {
		return nil, fmt.Errorf("erc7575: encodeVault: %w", err)
	}
	return data, nil
}

// DecodeVault decodes the vault address vault(asset) returned.
func DecodeVault(data []byte) (*types.Address, error) {
	out, err := vaultFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("erc7575: decodeVault: %w", err)
	}
	return out, nil
}

// MapRevertError maps reverts through erc4626.MapRevertError, since an ERC-7575 vault is an ERC-4626 vault.
func MapRevertError(err error) error {
	return erc4626.MapRevertError(err)
}
