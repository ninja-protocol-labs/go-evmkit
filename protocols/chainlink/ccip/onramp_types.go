package ccip

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// OnRampStaticConfig is OnRamp.StaticConfig.
type OnRampStaticConfig struct {
	ChainSelector         uint64
	RMNRemote             types.Address
	MaxUSDCentsPerMessage uint32
	TokenAdminRegistry    types.Address
}

// OnRampDynamicConfig is OnRamp.DynamicConfig.
type OnRampDynamicConfig struct {
	FeeQuoter              types.Address
	ReentrancyGuardEntered bool
	FeeAggregator          types.Address
}

// DestChainConfig is OnRamp.DestChainConfig, where OffRamp is the destination OffRamp in that chain's address bytes.
type DestChainConfig struct {
	Router                    types.Address
	MessageNumber             uint64
	AddressBytesLength        uint8
	TokenReceiverAllowed      bool
	MessageNetworkFeeUSDCents uint16
	TokenNetworkFeeUSDCents   uint16
	BaseExecutionGasCost      uint32
	DefaultExecutor           types.Address
	LaneMandatedCCVs          []types.Address
	DefaultCCVs               []types.Address
	OffRamp                   []byte
}

// PoolBySourceTokenRequest asks the OnRamp at Contract for the pool sending Token to DestChainSelector.
type PoolBySourceTokenRequest struct {
	Contract          *types.Address
	DestChainSelector uint64
	Token             *types.Address
}

func NewPoolBySourceTokenRequest(contract *types.Address, destChainSelector uint64, token *types.Address) *PoolBySourceTokenRequest {
	return &PoolBySourceTokenRequest{
		Contract:          contract,
		DestChainSelector: destChainSelector,
		Token:             token,
	}
}

func (r *PoolBySourceTokenRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Contract.IsZero() {
		return fmt.Errorf("%w: contract is the zero address", bind.ErrInvalidRequest)
	}

	if r.Token == nil {
		return fmt.Errorf("%w: token is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// Receipt is OnRamp.Receipt, one fee line of a sent message for a verifier, executor, pool or the network.
type Receipt struct {
	Issuer            types.Address
	DestGasLimit      uint32
	DestBytesOverhead uint32
	FeeTokenAmount    *big.Int
	ExtraArgs         []byte
}

// CCIPMessageSentEvent is the OnRamp's CCIPMessageSent as logged; check MessageID(EncodedMessage) against MessageID and the decoded message's selectors before relying on it.
type CCIPMessageSentEvent struct {
	Contract                       *types.Address
	DestChainSelector              uint64
	Sender                         types.Address
	MessageID                      types.Hash
	FeeToken                       types.Address
	TokenAmountBeforeTokenPoolFees *big.Int
	EncodedMessage                 []byte
	Receipts                       []Receipt
	// VerifierBlobs go to the off-chain verifiers; they are not the VerifierResults OffRamp execute needs.
	VerifierBlobs [][]byte
}
