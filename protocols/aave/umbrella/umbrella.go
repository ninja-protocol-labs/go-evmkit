package umbrella

import (
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ IUmbrella = (*Umbrella)(nil)

// IUmbrella mirrors the views of the Umbrella core; its slashing, coverage and admin calls are governance-only.
type IUmbrella interface {
	IUmbrellaReader
}

// Umbrella calls the Umbrella core over a Client.
type Umbrella struct {
	*UmbrellaReader
}

// NewUmbrella returns an Umbrella calling contracts via c.
func NewUmbrella(c rpc.Client) *Umbrella {
	return &Umbrella{
		UmbrellaReader: NewUmbrellaReader(c),
	}
}
