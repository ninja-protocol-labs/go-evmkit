// Package calibur is a client for Uniswap Calibur v1.1.0, the EIP-7702 delegation wallet whose signed batches let a fee payer submit an account's calls.
package calibur

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc1271"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
)

var _ ICalibur = (*Calibur)(nil)

// ICalibur is implemented by *Calibur, including Calibur's ERC-1271, ERC-5267 and ERC-7821 (batch mode only) surfaces.
type ICalibur interface {
	erc1271.IERC1271
	erc5267.IERC5267
	erc7821.IERC7821
	ICaliburReader
	ICaliburWriter
}

// Calibur calls Calibur-delegated accounts over a Client, promoting the standard surfaces from the embedded clients.
type Calibur struct {
	*erc1271.ERC1271
	*erc5267.ERC5267
	*erc7821.ERC7821
	*CaliburReader
	*CaliburWriter
}

// New returns a Calibur calling accounts via c.
func New(c rpc.Client) *Calibur {
	return &Calibur{
		ERC1271:       erc1271.New(c),
		ERC5267:       erc5267.New(c),
		ERC7821:       erc7821.New(c),
		CaliburReader: NewCaliburReader(c),
		CaliburWriter: NewCaliburWriter(c),
	}
}
