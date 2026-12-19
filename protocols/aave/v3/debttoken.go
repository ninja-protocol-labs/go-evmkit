package v3

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IVariableDebtToken = (*VariableDebtToken)(nil)

// IVariableDebtToken mirrors a variable debt token's credit delegation (ICreditDelegationToken, EIP712Base) and scaled balance getters, leaving balanceOf and the rest of ERC-20 to erc20.
type IVariableDebtToken interface {
	IVariableDebtTokenReader
	IVariableDebtTokenWriter
}

// VariableDebtToken calls any Aave V3 variable debt token over a Client.
type VariableDebtToken struct {
	*VariableDebtTokenReader
	*VariableDebtTokenWriter
}

// NewVariableDebtToken returns a VariableDebtToken calling contracts via c.
func NewVariableDebtToken(c rpc.Client) *VariableDebtToken {
	return &VariableDebtToken{
		VariableDebtTokenReader: NewVariableDebtTokenReader(c),
		VariableDebtTokenWriter: NewVariableDebtTokenWriter(c),
	}
}
