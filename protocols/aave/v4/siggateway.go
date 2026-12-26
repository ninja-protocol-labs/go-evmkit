package v4

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
)

var _ ISignatureGateway = (*SignatureGateway)(nil)

// ISignatureGateway mirrors the user surface of ISignatureGateway, including its ERC-5267 eip712Domain, leaving out admin calls, multicall and permitReserveUnderlying.
// Any relayer can send its WithSig calls, since only the signature authorizes them, and each needs the gateway approved as the signer's position manager on the Spoke.
type ISignatureGateway interface {
	erc5267.IERC5267
	ISignatureGatewayReader
	ISignatureGatewayWriter
}

// SignatureGateway calls an Aave V4 SignatureGateway over a Client, so build it with NewSignatureGateway and do not replace its embedded clients.
type SignatureGateway struct {
	*erc5267.ERC5267
	*SignatureGatewayReader
	*SignatureGatewayWriter
}

// NewSignatureGateway returns a SignatureGateway calling contracts via c.
func NewSignatureGateway(c rpc.Client) *SignatureGateway {
	return &SignatureGateway{
		ERC5267:                erc5267.New(c),
		SignatureGatewayReader: NewSignatureGatewayReader(c),
		SignatureGatewayWriter: NewSignatureGatewayWriter(c),
	}
}
