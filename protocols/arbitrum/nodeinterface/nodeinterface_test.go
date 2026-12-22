package nodeinterface

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/multicall3"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type NodeInterfaceSuite struct {
	suite.Suite

	RPCURL           string
	PrivateKeyHex    string
	NodeInterfaceHex string
	MulticallHex     string
	Timeout          time.Duration
	AuthorityCount   int

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	nodeInterface *types.Address
	ni            *NodeInterface
	signerKey     *types.PrivateKey
	from          *types.Address
	recipient     *types.Address
	chainID       *big.Int
}

func TestNodeInterfaceSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Arbitrum.NodeInterface == "" {
		t.Skip("testenv: no Arbitrum NodeInterface configured for this network")
	}

	suite.Run(t, &NodeInterfaceSuite{
		RPCURL:           c.RPCURL,
		PrivateKeyHex:    c.ActorPrivateKeyHex,
		NodeInterfaceHex: c.Addresses.Protocol.Arbitrum.NodeInterface,
		MulticallHex:     c.Addresses.Standard.Multicall,
		Timeout:          10 * time.Minute,
		AuthorityCount:   3,
	})
}

func (s *NodeInterfaceSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))

	var err error
	s.nodeInterface, err = types.NewAddressFromHex(s.NodeInterfaceHex)
	s.Require().NoError(err)
	s.ni = New(s.client)
	s.signerKey, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.signerKey.PublicKey())
	recipientKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.recipient = core.PubkeyToAddress(recipientKey.PublicKey())

	var chainIDHex, blockHex, balanceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	s.chainID, err = encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &blockHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.from.String(), rpc.BlockTagLatest, &balanceHex)))

	var arbOSHex string
	arbOSData := abi.NewFunction("arbOSVersion", nil, abi.NewTypes(abi.Uint256)).SelectorBytes()
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHCall("arbOS", rpc.NewCallArgs("", "", encoding.Hex.EncodePrefixed(arbOSData)).WithTo("0x0000000000000000000000000000000000000064"), rpc.BlockTagLatest, nil, &arbOSHex)))
	arbOS, err := encoding.Hex.DecodeBig(arbOSHex)
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: chainId %s, latest block %s, ArbOS %d (arbOSVersion %s)", s.chainID, blockHex, arbOS.Int64()-55, arbOS)
	s.T().Logf("SetupSuite: NodeInterface %s, sender %s holds %s wei, recipient %s", s.nodeInterface, s.from, balanceHex, s.recipient)
}

func (s *NodeInterfaceSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *NodeInterfaceSuite) Test01NitroGenesisBlock() {
	genesis, err := s.ni.NitroGenesisBlock(s.ctx, nil, NewNitroGenesisBlockRequest(s.nodeInterface))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(genesis.Sign(), 0)
	pinned, err := bind.PinBlock(s.ctx, s.client, nil)
	s.Require().NoError(err)
	latest, err := encoding.Hex.DecodeBig(pinned.Block)
	s.Require().NoError(err)
	s.Require().LessOrEqual(genesis.Cmp(latest), 0)

	again, err := s.ni.NitroGenesisBlock(s.ctx, pinned, NewNitroGenesisBlockRequest(s.nodeInterface))
	s.Require().NoError(err)
	s.Require().Zero(genesis.Cmp(again))

	s.T().Logf("NodeInterface Test01NitroGenesisBlock Result")
	s.T().Logf("\tFirst Nitro block %s of latest %s (0 means no classic history)", genesis, latest)
}

func (s *NodeInterfaceSuite) Test02BlockL1NumFallsInsideItsL2Range() {
	var latestHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &latestHex)))
	latest, err := encoding.Hex.DecodeUint64(latestHex)
	s.Require().NoError(err)
	l2Block := latest - 1_000

	l1Block, err := s.ni.BlockL1Num(s.ctx, nil, NewBlockL1NumRequest(s.nodeInterface, l2Block))
	s.Require().NoError(err)
	s.Require().Positive(l1Block)
	blockRange, err := s.ni.L2BlockRangeForL1(s.ctx, nil, NewL2BlockRangeForL1Request(s.nodeInterface, l1Block))
	s.Require().NoError(err)
	s.Require().LessOrEqual(blockRange.FirstBlock, l2Block)
	s.Require().GreaterOrEqual(blockRange.LastBlock, l2Block)
	s.Require().LessOrEqual(blockRange.FirstBlock, blockRange.LastBlock)

	firstL1, err := s.ni.BlockL1Num(s.ctx, nil, NewBlockL1NumRequest(s.nodeInterface, blockRange.FirstBlock))
	s.Require().NoError(err)
	s.Require().Equal(l1Block, firstL1)
	lastL1, err := s.ni.BlockL1Num(s.ctx, nil, NewBlockL1NumRequest(s.nodeInterface, blockRange.LastBlock))
	s.Require().NoError(err)
	s.Require().Equal(l1Block, lastL1)
	beforeL1, err := s.ni.BlockL1Num(s.ctx, nil, NewBlockL1NumRequest(s.nodeInterface, blockRange.FirstBlock-1))
	s.Require().NoError(err)
	s.Require().Less(beforeL1, l1Block)
	afterL1, err := s.ni.BlockL1Num(s.ctx, nil, NewBlockL1NumRequest(s.nodeInterface, blockRange.LastBlock+1))
	s.Require().NoError(err)
	s.Require().Greater(afterL1, l1Block)

	s.T().Logf("NodeInterface Test02BlockL1NumFallsInsideItsL2Range Result")
	s.T().Logf("\tL2 block %d -> parent block %d; its L2 range [%d, %d] (%d blocks); neighbours report %d and %d", l2Block, l1Block, blockRange.FirstBlock, blockRange.LastBlock, blockRange.LastBlock-blockRange.FirstBlock+1, beforeL1, afterL1)
}

func (s *NodeInterfaceSuite) Test03PostedBlocksHaveBatchesAndConfirmations() {
	var latestHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &latestHex)))
	latest, err := encoding.Hex.DecodeUint64(latestHex)
	s.Require().NoError(err)
	older := latest / 4
	newer := latest / 2

	var olderBlock, newerBlock map[string]any
	s.Require().NoError(s.client.Call(s.ctx, rpc.Element{ID: "older", Method: "eth_getBlockByNumber", Params: []any{encoding.Hex.EncodeUint64(older), false}, Result: &olderBlock}))
	s.Require().NoError(s.client.Call(s.ctx, rpc.Element{ID: "newer", Method: "eth_getBlockByNumber", Params: []any{encoding.Hex.EncodeUint64(newer), false}, Result: &newerBlock}))
	olderHash, err := types.NewHashFromHex(olderBlock["hash"].(string))
	s.Require().NoError(err)
	newerHash, err := types.NewHashFromHex(newerBlock["hash"].(string))
	s.Require().NoError(err)

	olderBatch, err := s.ni.FindBatchContainingBlock(s.ctx, nil, NewFindBatchContainingBlockRequest(s.nodeInterface, older))
	s.Require().NoError(err)
	newerBatch, err := s.ni.FindBatchContainingBlock(s.ctx, nil, NewFindBatchContainingBlockRequest(s.nodeInterface, newer))
	s.Require().NoError(err)
	s.Require().LessOrEqual(olderBatch, newerBatch)
	olderConfirmations, err := s.ni.GetL1Confirmations(s.ctx, nil, NewGetL1ConfirmationsRequest(s.nodeInterface, olderHash))
	s.Require().NoError(err)
	newerConfirmations, err := s.ni.GetL1Confirmations(s.ctx, nil, NewGetL1ConfirmationsRequest(s.nodeInterface, newerHash))
	s.Require().NoError(err)
	s.Require().Positive(newerConfirmations)
	s.Require().GreaterOrEqual(olderConfirmations, newerConfirmations)

	unknown, err := s.ni.GetL1Confirmations(s.ctx, nil, NewGetL1ConfirmationsRequest(s.nodeInterface, core.Keccak256([]byte("no such block"))))
	s.T().Logf("Test03: confirmations for an unknown hash: %d, error %v", unknown, err)

	s.T().Logf("NodeInterface Test03PostedBlocksHaveBatchesAndConfirmations Result")
	s.T().Logf("\tBlock %d: batch %d, %d confirmations; block %d: batch %d, %d confirmations", older, olderBatch, olderConfirmations, newer, newerBatch, newerConfirmations)
}

func (s *NodeInterfaceSuite) Test04GasEstimateComponentsMatchesEstimateGas() {
	pinned, err := bind.PinBlock(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from).WithValue(big.NewInt(1)))
	s.Require().NoError(err)
	latestHex := pinned.Block
	components, err := s.ni.GasEstimateComponents(s.ctx, pinned, NewGasEstimateComponentsRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)
	var estimateHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHEstimateGas("estimate", rpc.NewCallArgs(s.from.String(), "0x1", "").WithTo(s.recipient.String()), latestHex, nil, &estimateHex)))
	estimate, err := encoding.Hex.DecodeUint64(estimateHex)
	s.Require().NoError(err)
	l1, err := s.ni.GasEstimateL1Component(s.ctx, pinned, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)

	s.Require().GreaterOrEqual(components.GasEstimate, uint64(21_000))
	s.Require().Less(components.GasEstimateForL1, components.GasEstimate)
	s.Require().GreaterOrEqual(components.GasEstimate-components.GasEstimateForL1, uint64(21_000))
	s.Require().Positive(components.BaseFee.Sign())
	s.Require().GreaterOrEqual(components.L1BaseFeeEstimate.Sign(), 0)
	if components.L1BaseFeeEstimate.Sign() == 0 {
		s.Require().Zero(components.GasEstimateForL1)
		s.Require().Zero(l1.GasEstimateForL1)
	} else {
		s.Require().Positive(components.GasEstimateForL1)
		s.Require().Positive(l1.GasEstimateForL1)
	}
	s.Require().InDelta(float64(estimate), float64(components.GasEstimate), float64(estimate)/10)
	s.Require().Zero(components.BaseFee.Cmp(l1.BaseFee))
	s.Require().Zero(components.L1BaseFeeEstimate.Cmp(l1.L1BaseFeeEstimate))

	s.T().Logf("NodeInterface Test04GasEstimateComponentsMatchesEstimateGas Result")
	s.T().Logf("\tBlock %s transfer: components %d (L1 %d, L2 %d), eth_estimateGas %d, L1Component %d; base fee %s, L1 base fee %s", latestHex, components.GasEstimate, components.GasEstimateForL1, components.GasEstimate-components.GasEstimateForL1, estimate, l1.GasEstimateForL1, components.BaseFee, components.L1BaseFeeEstimate)
}

func (s *NodeInterfaceSuite) Test05GasEstimateComponentsForContractCreation() {
	pinned, err := bind.PinBlock(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from))
	s.Require().NoError(err)
	initCode := []byte{0x60, 0x00, 0x60, 0x00, 0xf3}
	components, err := s.ni.GasEstimateComponents(s.ctx, pinned, NewGasEstimateComponentsRequest(s.nodeInterface, nil, true, initCode))
	s.Require().NoError(err)
	transfer, err := s.ni.GasEstimateComponents(s.ctx, pinned, NewGasEstimateComponentsRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)

	s.Require().Greater(components.GasEstimate-components.GasEstimateForL1, transfer.GasEstimate-transfer.GasEstimateForL1)
	s.Require().GreaterOrEqual(components.GasEstimate-components.GasEstimateForL1, uint64(53_000))

	s.T().Logf("NodeInterface Test05GasEstimateComponentsForContractCreation Result")
	s.T().Logf("\tCreate %d-byte init code: total %d, L1 %d; transfer: total %d, L1 %d", len(initCode), components.GasEstimate, components.GasEstimateForL1, transfer.GasEstimate, transfer.GasEstimateForL1)
}

func (s *NodeInterfaceSuite) Test06GasEstimateL1ComponentTracksCompression() {
	opts, err := bind.PinBlock(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from))
	s.Require().NoError(err)
	latestHex := opts.Block
	empty, err := s.ni.GasEstimateL1Component(s.ctx, opts, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)
	zeros, err := s.ni.GasEstimateL1Component(s.ctx, opts, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, make([]byte, 1024)))
	s.Require().NoError(err)
	random := make([]byte, 1024)
	for i := 0; i < len(random); i += 32 {
		copy(random[i:], core.Keccak256([]byte{byte(i), byte(i >> 8)}).Bytes())
	}
	randomGas, err := s.ni.GasEstimateL1Component(s.ctx, opts, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, random))
	s.Require().NoError(err)
	creation, err := s.ni.GasEstimateL1Component(s.ctx, opts, NewGasEstimateL1ComponentRequest(s.nodeInterface, nil, true, random))
	s.Require().NoError(err)

	if empty.L1BaseFeeEstimate.Sign() == 0 {
		s.Require().Zero(empty.GasEstimateForL1)
		s.Require().Zero(zeros.GasEstimateForL1)
		s.Require().Zero(randomGas.GasEstimateForL1)
		s.Require().Zero(creation.GasEstimateForL1)
		s.T().Logf("Test06: L1 price per unit is 0 at block %s, so every L1 component is 0", latestHex)
	} else {
		s.Require().GreaterOrEqual(zeros.GasEstimateForL1, empty.GasEstimateForL1)
		s.Require().Greater(randomGas.GasEstimateForL1, zeros.GasEstimateForL1)
		s.Require().Greater(randomGas.GasEstimateForL1-empty.GasEstimateForL1, 4*(zeros.GasEstimateForL1-empty.GasEstimateForL1))
		s.Require().InDelta(float64(randomGas.GasEstimateForL1), float64(creation.GasEstimateForL1), float64(randomGas.GasEstimateForL1)/10)
	}

	s.T().Logf("NodeInterface Test06GasEstimateL1ComponentTracksCompression Result")
	s.T().Logf("\tL1 price per unit %s; L1 gas: empty %d, 1 KiB zeros %d (+%d), 1 KiB random %d (+%d), same bytes as creation %d", empty.L1BaseFeeEstimate, empty.GasEstimateForL1, zeros.GasEstimateForL1, zeros.GasEstimateForL1-empty.GasEstimateForL1, randomGas.GasEstimateForL1, randomGas.GasEstimateForL1-empty.GasEstimateForL1, creation.GasEstimateForL1)
}

func (s *NodeInterfaceSuite) Test07L1ComponentElementBatchesAtAPinnedBlock() {
	pinned, err := bind.PinBlock(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from))
	s.Require().NoError(err)
	latestHex := pinned.Block

	var first, second GasEstimateL1Component
	firstElem, err := GasEstimateL1ComponentElement("first", pinned, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, []byte{0x01, 0x02}), &first)
	s.Require().NoError(err)
	secondElem, err := GasEstimateL1ComponentElement("second", pinned, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, []byte{0x01, 0x02}), &second)
	s.Require().NoError(err)
	var chainIDHex string
	elems := rpc.Elements{}
	elems.With(firstElem)
	elems.With(rpc.ETHChainID("chainId", &chainIDHex))
	elems.With(secondElem)
	s.Require().NoError(s.client.Batch(s.ctx, elems))
	single, err := s.ni.GasEstimateL1Component(s.ctx, pinned, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, []byte{0x01, 0x02}))
	s.Require().NoError(err)

	if single.L1BaseFeeEstimate.Sign() == 0 {
		s.Require().Zero(first.GasEstimateForL1)
	} else {
		s.Require().Positive(first.GasEstimateForL1)
	}
	s.Require().Zero(first.L1BaseFeeEstimate.Cmp(single.L1BaseFeeEstimate))
	s.Require().Equal(first.GasEstimateForL1, second.GasEstimateForL1)
	s.Require().Equal(first.GasEstimateForL1, single.GasEstimateForL1)
	s.Require().Zero(first.BaseFee.Cmp(single.BaseFee))
	s.Require().NotEmpty(chainIDHex)

	s.T().Logf("NodeInterface Test07L1ComponentElementBatchesAtAPinnedBlock Result")
	s.T().Logf("\tBlock %s: batched %d and %d, single call %d (base fee %s), chainId %s in the same batch", latestHex, first.GasEstimateForL1, second.GasEstimateForL1, single.GasEstimateForL1, single.BaseFee, chainIDHex)
}

func (s *NodeInterfaceSuite) Test08WrongNodeInterfaceAddressFails() {
	wrong := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C9")

	components, componentsErr := s.ni.GasEstimateComponents(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewGasEstimateComponentsRequest(wrong, s.recipient, false, nil))
	s.Require().Error(componentsErr)
	s.Require().Nil(components)
	key, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	auth, err := eip7702.NewRevocation(s.chainID, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(key))
	posterGas, posterErr := s.ni.AuthorizationPosterGas(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAuthorizationPosterGasRequest(wrong, s.recipient, nil, []core.Authorization{*auth}))
	s.Require().Error(posterErr)
	s.Require().Zero(posterGas)

	s.T().Logf("NodeInterface Test08WrongNodeInterfaceAddressFails Result")
	s.T().Logf("\tgasEstimateComponents at %s: %v; authorizationPosterGas: %v", wrong, componentsErr, posterErr)
}

func (s *NodeInterfaceSuite) Test09ConstructOutboxProofMatchesSendMerkleRoot() {
	stateFn := abi.NewFunction("sendMerkleTreeState", nil, abi.NewTypes(abi.Uint256, abi.Bytes32, abi.Slice(abi.Bytes32)))
	atLatest, err := bind.PinBlock(s.ctx, s.client, bind.NewCallOptions())
	s.Require().NoError(err)
	latestHex := atLatest.Block
	state, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(types.NewAddressFromBytes(nil)).WithBlock(latestHex), types.MustNewAddressFromHex("0x0000000000000000000000000000000000000064"), stateFn.SelectorBytes())
	s.Require().NoError(err)
	vals, err := stateFn.DecodeReturn(state)
	s.Require().NoError(err)
	size := vals[0].(*big.Int)
	root := types.NewHashFromBytes(vals[1].([]byte))
	if size.Sign() == 0 {
		s.T().Skip("no L2→L1 sends on this chain yet")
	}

	last, err := s.ni.ConstructOutboxProof(s.ctx, atLatest, NewConstructOutboxProofRequest(s.nodeInterface, size.Uint64(), size.Uint64()-1))
	s.Require().NoError(err)
	s.Require().True(last.Root.Equal(root), "proof root %s, ArbSys root %s", last.Root, root)
	s.Require().False(last.Send.IsZero())
	first, err := s.ni.ConstructOutboxProof(s.ctx, atLatest, NewConstructOutboxProofRequest(s.nodeInterface, size.Uint64(), 0))
	s.Require().NoError(err)
	s.Require().True(first.Root.Equal(root))
	if size.Uint64() > 1 {
		s.Require().False(first.Send.Equal(last.Send))
	}
	_, futureErr := s.ni.ConstructOutboxProof(s.ctx, atLatest, NewConstructOutboxProofRequest(s.nodeInterface, size.Uint64()+1_000_000, 0))
	s.Require().Error(futureErr)

	s.T().Logf("NodeInterface Test09ConstructOutboxProofMatchesSendMerkleRoot Result")
	s.T().Logf("\t%s sends at block %s, root %s; first send %s (%d branches), last send %s (%d branches); future size: %v", size, latestHex, root, first.Send, len(first.Proof), last.Send, len(last.Proof), futureErr)
}

func (s *NodeInterfaceSuite) Test10EstimateRetryableTicket() {
	deposit := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)

	transfer, err := s.ni.EstimateRetryableTicket(s.ctx, nil, NewEstimateRetryableTicketRequest(s.nodeInterface, s.from, deposit, s.recipient, big.NewInt(1), s.from, s.from, nil))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(transfer, uint64(21_000))
	call, err := s.ni.EstimateRetryableTicket(s.ctx, nil, NewEstimateRetryableTicketRequest(s.nodeInterface, s.from, deposit, s.recipient, big.NewInt(0), s.from, s.from, make([]byte, 256)))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(call, transfer)
	creation, err := s.ni.EstimateRetryableTicket(s.ctx, nil, NewEstimateRetryableTicketRequest(s.nodeInterface, s.from, deposit, nil, big.NewInt(0), s.from, s.from, []byte{0x60, 0x00, 0x60, 0x00, 0xf3}))
	s.Require().NoError(err)
	s.Require().Greater(creation, transfer)

	s.T().Logf("NodeInterface Test10EstimateRetryableTicket Result")
	s.T().Logf("\tRetryable to %s: value transfer %d gas, 256-byte call %d gas, contract creation %d gas", s.recipient, transfer, call, creation)
}

func (s *NodeInterfaceSuite) Test11LegacyLookupMessageBatchProof() {
	genesis, err := s.ni.NitroGenesisBlock(s.ctx, nil, NewNitroGenesisBlockRequest(s.nodeInterface))
	s.Require().NoError(err)

	proof, err := s.ni.LegacyLookupMessageBatchProof(s.ctx, nil, NewLegacyLookupMessageBatchProofRequest(s.nodeInterface, big.NewInt(0), 0))
	if genesis.Sign() == 0 {
		s.Require().Error(err)
		s.Require().Nil(proof)
	}

	s.T().Logf("NodeInterface Test11LegacyLookupMessageBatchProof Result")
	s.T().Logf("\tNitro genesis %s; classic batch 0 index 0: proof %v, error %v", genesis, proof, err)
}

func (s *NodeInterfaceSuite) Test12AuthorizationPosterGasGrowsPerAuthorization() {
	pinned, err := bind.PinBlock(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from))
	s.Require().NoError(err)
	latestHex := pinned.Block
	pricing, err := s.ni.GasEstimateL1Component(s.ctx, pinned, NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)
	priced := pricing.L1BaseFeeEstimate.Sign() > 0
	var previous, perAuthorization uint64
	for count := 1; count <= s.AuthorityCount; count++ {
		auths := make([]core.Authorization, count)
		for i := range auths {
			key, err := types.GeneratePrivateKey()
			s.Require().NoError(err)
			auth, err := eip7702.NewRevocation(s.chainID, 0)
			s.Require().NoError(err)
			s.Require().NoError(auth.Sign(key))
			auths[i] = *auth
		}
		authBytes, err := core.EncodeAuthorizationList(auths)
		s.Require().NoError(err)

		posterGas, err := s.ni.AuthorizationPosterGas(s.ctx, pinned, NewAuthorizationPosterGasRequest(s.nodeInterface, s.recipient, nil, auths))
		s.Require().NoError(err)
		again, err := s.ni.AuthorizationPosterGas(s.ctx, pinned, NewAuthorizationPosterGasRequest(s.nodeInterface, s.recipient, nil, auths))
		s.Require().NoError(err)
		withData, err := s.ni.AuthorizationPosterGas(s.ctx, pinned, NewAuthorizationPosterGasRequest(s.nodeInterface, s.recipient, make([]byte, 200), auths))
		s.Require().NoError(err)
		s.Require().Equal(posterGas, again)
		if priced {
			s.Require().Positive(posterGas)
			s.Require().Greater(posterGas, previous)
			if count == 1 {
				perAuthorization = posterGas
			}
			s.Require().InDelta(float64(perAuthorization*uint64(count)), float64(posterGas), float64(perAuthorization*uint64(count))/2)
		} else {
			s.Require().Zero(posterGas)
			s.Require().Zero(withData)
		}
		previous = posterGas

		s.T().Logf("Test12: %d authorization(s), %d RLP bytes -> poster gas %d (repeat %d, behind 200 zero bytes %d)", count, len(authBytes), posterGas, again, withData)
	}

	s.T().Logf("NodeInterface Test12AuthorizationPosterGasGrowsPerAuthorization Result")
	s.T().Logf("\tBlock %s, L1 price per unit %s: one authorization %d poster gas, %d authorizations %d", latestHex, pricing.L1BaseFeeEstimate, perAuthorization, s.AuthorityCount, previous)
}

func (s *NodeInterfaceSuite) Test13MulticallBlockNumberIsTheL1Block() {
	if s.MulticallHex == "" {
		s.T().Skip("testenv: no Multicall3 configured for this network")
	}
	multicall, err := types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	pinned, err := bind.PinBlock(s.ctx, s.client, nil)
	s.Require().NoError(err)
	l2Block, err := encoding.Hex.DecodeUint64(pinned.Block)
	s.Require().NoError(err)

	data, err := bind.Call(s.ctx, s.client, pinned, multicall, multicall3.EncodeGetBlockNumber())
	s.Require().NoError(err)
	seen, err := multicall3.DecodeGetBlockNumber(data)
	s.Require().NoError(err)
	l1Block, err := s.ni.BlockL1Num(s.ctx, pinned, NewBlockL1NumRequest(s.nodeInterface, l2Block))
	s.Require().NoError(err)

	s.Require().NotEqual(l2Block, seen.Uint64())
	s.Require().Equal(l1Block, seen.Uint64())

	s.T().Logf("NodeInterface Test13MulticallBlockNumberIsTheL1Block Result")
	s.T().Logf("\tPinned L2 block %d: Multicall3 getBlockNumber %s, NodeInterface blockL1Num %d", l2Block, seen, l1Block)
}
