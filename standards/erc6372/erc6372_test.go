package erc6372

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC6372Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	MulticallHex        string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	Salt                string
	ClockByteCode       string
	ClockConstructor    *abi.Function

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	key        *types.PrivateKey
	from       *types.Address
	multicall  *types.Address
	caip2      string
	clocks     [4]*types.Address
	deployedAt [4]uint64
	erc6372    *ERC6372
	totalFee   *big.Int
}

func TestERC6372Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC6372Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		Salt:                "go-evmkit-erc6372",
		ClockByteCode:       testenv.ERC6372ClockMockByteCodeHex,
		ClockConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.Uint8, abi.String), nil),
	})
}

func (s *ERC6372Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc6372 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	chainID, err := encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)
	s.caip2 = "eip155:" + chainID.String()

	code, err := encoding.Hex.Decode(s.ClockByteCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	for mode := range s.clocks {
		deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.ClockConstructor.Inputs, []any{uint8(mode), s.caip2}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", runtime, mode)).Bytes()))
		_, hash, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "clock mode %d deploy reverted", mode)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		s.clocks[mode], err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		s.deployedAt[mode] = receipt.BlockNumber
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.clocks[mode].String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed clock %s", s.clocks[mode])
		s.T().Logf("SetupSuite: deployed ERC6372ClockMock mode %d at %s (tx %s, block %d, gas %d)", mode, s.clocks[mode], hash, receipt.BlockNumber, receipt.GasUsed)
	}
}

func (s *ERC6372Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC6372Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC6372Suite) Test01BlockNumberClockIsTheBlockItIsReadAt() {
	var latestHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("latest", &latestHex)))
	latest, err := encoding.Hex.DecodeUint64(latestHex)
	s.Require().NoError(err)

	atLatest := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest))
	clock, err := s.erc6372.Clock(s.ctx, atLatest, NewClockRequest(s.clocks[0]))
	s.Require().NoError(err)
	s.Require().Equal(latest, clock)

	raw, err := s.erc6372.ClockMode(s.ctx, atLatest, NewClockModeRequest(s.clocks[0]))
	s.Require().NoError(err)
	s.Require().Equal("mode=blocknumber&from=default", raw)
	mode, err := ParseClockMode(raw)
	s.Require().NoError(err)
	s.Require().True(mode.IsBlockNumber())
	s.Require().False(mode.IsTimestamp())

	s.T().Logf("ERC6372 Test01BlockNumberClockIsTheBlockItIsReadAt Result")
	s.T().Logf("\tclock %s at block %d -> %d, CLOCK_MODE %q", s.clocks[0], latest, clock, raw)
}

func (s *ERC6372Suite) Test02BlockNumberClockFollowsPinnedBlocks() {
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[0]))
	atDeployClock, err := s.erc6372.Clock(s.ctx, atDeploy, NewClockRequest(s.clocks[0]))
	s.Require().NoError(err)
	s.Require().Equal(s.deployedAt[0], atDeployClock)

	atLastDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[3]))
	atLastDeployClock, err := s.erc6372.Clock(s.ctx, atLastDeploy, NewClockRequest(s.clocks[0]))
	s.Require().NoError(err)
	s.Require().Equal(s.deployedAt[3], atLastDeployClock)
	s.Require().Greater(atLastDeployClock, atDeployClock, "clock MUST be non-decreasing, and four deployments span several blocks")

	s.T().Logf("ERC6372 Test02BlockNumberClockFollowsPinnedBlocks Result")
	s.T().Logf("\tblock %d -> clock %d, block %d -> clock %d", s.deployedAt[0], atDeployClock, s.deployedAt[3], atLastDeployClock)
}

func (s *ERC6372Suite) Test03ClockBeforeDeploymentHasNoCode() {
	beforeDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[0] - 1))
	clock, err := s.erc6372.Clock(s.ctx, beforeDeploy, NewClockRequest(s.clocks[0]))
	s.Require().ErrorContains(err, "erc6372: clock: erc6372: decodeClock: ")
	s.Require().Zero(clock)

	s.T().Logf("ERC6372 Test03ClockBeforeDeploymentHasNoCode Result")
	s.T().Logf("\tblock %d: %v", s.deployedAt[0]-1, err)
}

func (s *ERC6372Suite) Test04TimestampClockIsTheBlockTimestamp() {
	block := map[string]any{}
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(s.deployedAt[1]), false, &block)))
	timestamp, err := encoding.Hex.DecodeUint64(block["timestamp"].(string))
	s.Require().NoError(err)

	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[1]))
	clock, err := s.erc6372.Clock(s.ctx, atDeploy, NewClockRequest(s.clocks[1]))
	s.Require().NoError(err)
	s.Require().Equal(timestamp, clock)
	s.Require().NotEqual(s.deployedAt[1], clock)

	raw, err := s.erc6372.ClockMode(s.ctx, atDeploy, NewClockModeRequest(s.clocks[1]))
	s.Require().NoError(err)
	s.Require().Equal("mode=timestamp", raw)
	mode, err := ParseClockMode(raw)
	s.Require().NoError(err)
	s.Require().True(mode.IsTimestamp())
	s.Require().False(mode.IsBlockNumber())
	s.Require().Empty(mode.From)

	s.T().Logf("ERC6372 Test04TimestampClockIsTheBlockTimestamp Result")
	s.T().Logf("\tclock %s at block %d -> %d (block timestamp %d), CLOCK_MODE %q", s.clocks[1], s.deployedAt[1], clock, timestamp, raw)
}

func (s *ERC6372Suite) Test05TimestampClockIsNonDecreasing() {
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[1]))
	atDeployClock, err := s.erc6372.Clock(s.ctx, atDeploy, NewClockRequest(s.clocks[1]))
	s.Require().NoError(err)

	block := map[string]any{}
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", rpc.BlockTagLatest, false, &block)))
	number, err := encoding.Hex.DecodeUint64(block["number"].(string))
	s.Require().NoError(err)
	timestamp, err := encoding.Hex.DecodeUint64(block["timestamp"].(string))
	s.Require().NoError(err)

	latestClock, err := s.erc6372.Clock(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(number)), NewClockRequest(s.clocks[1]))
	s.Require().NoError(err)
	s.Require().Equal(timestamp, latestClock)
	s.Require().GreaterOrEqual(latestClock, atDeployClock)

	s.T().Logf("ERC6372 Test05TimestampClockIsNonDecreasing Result")
	s.T().Logf("\tblock %d -> %d, block %d -> %d", s.deployedAt[1], atDeployClock, number, latestClock)
}

func (s *ERC6372Suite) Test06ClockModeNamesACAIP2Source() {
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[2]))
	raw, err := s.erc6372.ClockMode(s.ctx, atDeploy, NewClockModeRequest(s.clocks[2]))
	s.Require().NoError(err)
	s.Require().Equal("mode=blocknumber&from="+s.caip2, raw)

	mode, err := ParseClockMode(raw)
	s.Require().NoError(err)
	s.Require().Equal(ModeBlockNumber, mode.Mode)
	s.Require().Equal(s.caip2, mode.From)
	s.Require().False(mode.IsBlockNumber(), "a CAIP-2 source is not the NUMBER opcode")
	s.Require().False(mode.IsTimestamp())

	clock, err := s.erc6372.Clock(s.ctx, atDeploy, NewClockRequest(s.clocks[2]))
	s.Require().NoError(err)
	s.Require().Equal(s.deployedAt[2], clock)

	s.T().Logf("ERC6372 Test06ClockModeNamesACAIP2Source Result")
	s.T().Logf("\tCLOCK_MODE %q -> mode %q from %q, clock %d", raw, mode.Mode, mode.From, clock)
}

func (s *ERC6372Suite) Test07InconsistentClockModeReverts() {
	atDeploy := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(s.deployedAt[3]))
	raw, err := s.erc6372.ClockMode(s.ctx, atDeploy, NewClockModeRequest(s.clocks[3]))
	s.Require().ErrorIs(err, ErrInconsistentClock)
	s.Require().Empty(raw)

	clock, err := s.erc6372.Clock(s.ctx, atDeploy, NewClockRequest(s.clocks[3]))
	s.Require().NoError(err)
	s.Require().NotEqual(s.deployedAt[3], clock, "this clock reads timestamps while claiming block numbers")

	s.T().Logf("ERC6372 Test07InconsistentClockModeReverts Result")
	s.T().Logf("\tclock %d at block %d; CLOCK_MODE: %v", clock, s.deployedAt[3], err)
}

func (s *ERC6372Suite) Test08AccountWithoutCodeFailsToDecode() {
	clock, err := s.erc6372.Clock(s.ctx, nil, NewClockRequest(s.from))
	s.Require().ErrorContains(err, "erc6372: clock: erc6372: decodeClock: ")
	s.Require().NotErrorIs(err, ErrUnknown)
	s.Require().Zero(clock)

	raw, err := s.erc6372.ClockMode(s.ctx, nil, NewClockModeRequest(s.from))
	s.Require().ErrorContains(err, "erc6372: clockMode: erc6372: decodeClockMode: ")
	s.Require().Empty(raw)

	s.T().Logf("ERC6372 Test08AccountWithoutCodeFailsToDecode Result")
	s.T().Logf("\t%s: %v", s.from, err)
}

func (s *ERC6372Suite) Test09ContractWithoutERC6372Reverts() {
	clock, err := s.erc6372.Clock(s.ctx, nil, NewClockRequest(s.multicall))
	s.Require().ErrorContains(err, "erc6372: clock: ")
	s.Require().NotErrorIs(err, ErrUnknown, "an empty revert carries no selector to map")
	s.Require().Zero(clock)

	raw, err := s.erc6372.ClockMode(s.ctx, nil, NewClockModeRequest(s.multicall))
	s.Require().ErrorContains(err, "erc6372: clockMode: ")
	s.Require().NotErrorIs(err, ErrUnknown)
	s.Require().Empty(raw)

	s.T().Logf("ERC6372 Test09ContractWithoutERC6372Reverts Result")
	s.T().Logf("\tMulticall3 %s: %v", s.multicall, err)
}
