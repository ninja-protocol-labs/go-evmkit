package kelp

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/protocols/lido"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type KelpSuite struct {
	suite.Suite

	RPCURL               string
	PrivateKeyHex        string
	DepositPoolHex       string
	WithdrawalManagerHex string
	OracleHex            string
	ConfigHex            string
	RSETHHex             string
	StETHHex             string
	ETHHex               string
	ReferralID           string
	ChainID              int
	Timeout              time.Duration
	ReceiptPollInterval  time.Duration
	ReceiptTimeout       time.Duration
	LimitBuffer          uint64
	DepositAmount        *big.Int
	SimulateAmount       *big.Int
	GasReserve           *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	actor     *types.Address
	poolAddr  *types.Address
	wmAddr    *types.Address
	oracleAdr *types.Address
	cfgAddr   *types.Address
	rsethAddr *types.Address
	eth       *types.Address
	steth     *types.Address
	startETH  *big.Int

	pool    *DepositPool
	manager *WithdrawalManager
	oracle  *Oracle
	config  *Config
	rseth   *RSETH
	lido    *lido.Lido
}

func TestKelpSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Kelp.DepositPool == "" || c.Addresses.Protocol.Lido.StETH == "" {
		t.Skip("testenv: no Kelp rsETH configured for this network")
	}

	suite.Run(t, &KelpSuite{
		RPCURL:               c.RPCURL,
		PrivateKeyHex:        c.ActorPrivateKeyHex,
		DepositPoolHex:       c.Addresses.Protocol.Kelp.DepositPool,
		WithdrawalManagerHex: c.Addresses.Protocol.Kelp.WithdrawalManager,
		OracleHex:            c.Addresses.Protocol.Kelp.Oracle,
		ConfigHex:            c.Addresses.Protocol.Kelp.Config,
		RSETHHex:             c.Addresses.Protocol.Kelp.RSETH,
		StETHHex:             c.Addresses.Protocol.Lido.StETH,
		ETHHex:               "0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE",
		ReferralID:           "go-evmkit",
		ChainID:              c.Constant.ChainID,
		Timeout:              10 * time.Minute,
		ReceiptPollInterval:  c.Constant.ReceiptPollInterval,
		ReceiptTimeout:       3 * time.Minute,
		LimitBuffer:          150,
		DepositAmount:        big.NewInt(1_500_000_000_000_000),
		SimulateAmount:       big.NewInt(1_000_000_000_000_000_000),
		GasReserve:           big.NewInt(1_000_000_000_000_000),
	})
}

func (s *KelpSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.pool = NewDepositPool(s.client)
	s.manager = NewWithdrawalManager(s.client)
	s.oracle = NewOracle(s.client)
	s.config = NewConfig(s.client)
	s.rseth = NewRSETH(s.client)
	s.lido = lido.NewLido(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.poolAddr, err = types.NewAddressFromHex(s.DepositPoolHex)
	s.Require().NoError(err)
	s.wmAddr, err = types.NewAddressFromHex(s.WithdrawalManagerHex)
	s.Require().NoError(err)
	s.oracleAdr, err = types.NewAddressFromHex(s.OracleHex)
	s.Require().NoError(err)
	s.cfgAddr, err = types.NewAddressFromHex(s.ConfigHex)
	s.Require().NoError(err)
	s.rsethAddr, err = types.NewAddressFromHex(s.RSETHHex)
	s.Require().NoError(err)
	s.eth, err = types.NewAddressFromHex(s.ETHHex)
	s.Require().NoError(err)
	s.steth, err = types.NewAddressFromHex(s.StETHHex)
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *KelpSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startETH == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var balance string
	if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)); err != nil {
		s.T().Logf("Kelp TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("Kelp TearDownSuite: actor balance: %v", err)
		return
	}
	held, err := s.rseth.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	if err != nil {
		s.T().Logf("Kelp TearDownSuite: rsETH balance: %v", err)
		return
	}
	queue, err := s.manager.UserAssociatedNonces(ctx, nil, NewUserAssetRequest(s.wmAddr, s.eth, s.actor))
	if err != nil {
		s.T().Logf("Kelp TearDownSuite: withdrawals: %v", err)
		return
	}
	s.T().Logf("Kelp TearDownSuite: actor %s rsETH %s, %s ETH withdrawals open", s.actor, held, ops.BigSub(queue.End, queue.Begin))
	s.T().Logf("Kelp TearDownSuite: actor ETH %s -> %s (change %s wei)", s.startETH, endETH, ops.BigSub(endETH, s.startETH))
}

func (s *KelpSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	cfg := NewConfigRequest(s.cfgAddr)

	token, err := s.config.RSETH(s.ctx, opts, cfg)
	s.Require().NoError(err)
	assets, err := s.config.SupportedAssetList(s.ctx, opts, cfg)
	s.Require().NoError(err)
	fee, err := s.config.ProtocolFeeInBPS(s.ctx, opts, cfg)
	s.Require().NoError(err)
	oracle, err := s.config.Contract(s.ctx, opts, NewContractKeyRequest(s.cfgAddr, core.Keccak256([]byte("LRT_ORACLE"))))
	s.Require().NoError(err)
	pool, err := s.config.Contract(s.ctx, opts, NewContractKeyRequest(s.cfgAddr, core.Keccak256([]byte("LRT_DEPOSIT_POOL"))))
	s.Require().NoError(err)
	manager, err := s.config.Contract(s.ctx, opts, NewContractKeyRequest(s.cfgAddr, core.Keccak256([]byte("LRT_WITHDRAW_MANAGER"))))
	s.Require().NoError(err)
	_, missing := s.config.Contract(s.ctx, opts, NewContractKeyRequest(s.cfgAddr, core.Keccak256([]byte("NOT_A_CONTRACT"))))
	s.Require().ErrorIs(missing, ErrZeroAddressNotAllowed)
	name, err := s.rseth.Name(s.ctx, opts, erc20.NewNameRequest(s.rsethAddr))
	s.Require().NoError(err)
	supply, err := s.rseth.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.rsethAddr))
	s.Require().NoError(err)
	mintCap, err := s.rseth.MaxMintAmountPerDay(s.ctx, opts, NewRSETHRequest(s.rsethAddr))
	s.Require().NoError(err)
	mintLeft, err := s.rseth.RemainingDailyMintLimit(s.ctx, opts, NewRSETHRequest(s.rsethAddr))
	s.Require().NoError(err)
	blocked, err := s.rseth.TransfersBlockedUntil(s.ctx, opts, NewUserRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	rsethPaused, err := s.rseth.Paused(s.ctx, opts, NewRSETHRequest(s.rsethAddr))
	s.Require().NoError(err)
	minDeposit, err := s.pool.MinAmountToDeposit(s.ctx, opts, NewDepositPoolRequest(s.poolAddr))
	s.Require().NoError(err)
	poolPaused, err := s.pool.Paused(s.ctx, opts, NewDepositPoolRequest(s.poolAddr))
	s.Require().NoError(err)
	spread, err := s.pool.ETHDistributionData(s.ctx, opts, NewDepositPoolRequest(s.poolAddr))
	s.Require().NoError(err)
	price, err := s.oracle.RSETHPrice(s.ctx, opts, NewOracleRequest(s.oracleAdr))
	s.Require().NoError(err)
	peak, err := s.oracle.HighestRSETHPrice(s.ctx, opts, NewOracleRequest(s.oracleAdr))
	s.Require().NoError(err)
	delay, err := s.manager.WithdrawalDelayBlocks(s.ctx, opts, NewWithdrawalManagerRequest(s.wmAddr))
	s.Require().NoError(err)
	instantFee, err := s.manager.InstantWithdrawalFee(s.ctx, opts, NewWithdrawalManagerRequest(s.wmAddr))
	s.Require().NoError(err)
	wmPaused, err := s.manager.Paused(s.ctx, opts, NewWithdrawalManagerRequest(s.wmAddr))
	s.Require().NoError(err)

	s.Require().True(token.Equal(s.rsethAddr))
	s.Require().True(oracle.Equal(s.oracleAdr))
	s.Require().True(pool.Equal(s.poolAddr))
	s.Require().True(manager.Equal(s.wmAddr))
	s.Require().Contains(assets, *s.eth)
	s.Require().Positive(supply.Sign())
	s.Require().LessOrEqual(mintLeft.Cmp(mintCap), 0)
	s.Require().GreaterOrEqual(peak.Cmp(price), 0)
	s.Require().False(poolPaused)
	s.Require().False(wmPaused)

	s.T().Logf("Kelp Test01ReadMethods Result from block %d", latest.Number)
	s.T().Logf("\t%s %s supply %s, mint %s of %s left today, paused %t, actor blocked until %s", name, token, supply, mintLeft, mintCap, rsethPaused, blocked)
	s.T().Logf("\tprice %s (peak %s), protocol fee %s bps, min deposit %s, withdrawal delay %s blocks, instant fee %s bps", price, peak, fee, minDeposit, delay, instantFee)
	s.T().Logf("\tETH pool %s, NDCs %s, EigenLayer %s (+%s unstaking), converter %s, vault %s; missing key: %v", spread.InDepositPool, spread.InNodeDelegators, spread.StakedInEigenLayer, spread.UnstakingFromEigenLayer, spread.InConverter, spread.InUnstakingVault, missing)
	for i := range assets {
		req := NewAssetRequest(s.cfgAddr, &assets[i])
		limit, err := s.pool.AssetCurrentLimit(s.ctx, opts, NewAssetRequest(s.poolAddr, &assets[i]))
		s.Require().NoError(err)
		assetPrice, err := s.oracle.AssetPrice(s.ctx, opts, NewAssetRequest(s.oracleAdr, &assets[i]))
		s.Require().NoError(err)
		strategy, err := s.config.AssetStrategy(s.ctx, opts, req)
		s.Require().NoError(err)
		minOut, err := s.manager.MinRSETHAmountToWithdraw(s.ctx, opts, NewAssetRequest(s.wmAddr, &assets[i]))
		s.Require().NoError(err)
		unused, err := s.manager.NextUnusedNonce(s.ctx, opts, NewAssetRequest(s.wmAddr, &assets[i]))
		s.Require().NoError(err)
		locked, err := s.manager.NextLockedNonce(s.ctx, opts, NewAssetRequest(s.wmAddr, &assets[i]))
		s.Require().NoError(err)
		available, err := s.manager.AvailableAssetAmount(s.ctx, opts, NewAssetRequest(s.wmAddr, &assets[i]))
		s.Require().NoError(err)
		instant, err := s.manager.IsInstantWithdrawalEnabled(s.ctx, opts, NewAssetRequest(s.wmAddr, &assets[i]))
		s.Require().NoError(err)
		s.Require().LessOrEqual(locked.Cmp(unused), 0)
		s.T().Logf("\t%s: price %s, deposit room %s, strategy %s, min withdrawal %s rsETH, queue %s..%s open, available %s, instant %t", &assets[i], assetPrice, limit, strategy, minOut, locked, unused, available, instant)
	}
}

func (s *KelpSuite) Test02Quotes() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))

	price, err := s.oracle.RSETHPrice(s.ctx, opts, NewOracleRequest(s.oracleAdr))
	s.Require().NoError(err)
	ethPrice, err := s.oracle.AssetPrice(s.ctx, opts, NewAssetRequest(s.oracleAdr, s.eth))
	s.Require().NoError(err)
	minted, err := s.pool.RSETHAmountToMint(s.ctx, opts, NewAssetAmountRequest(s.poolAddr, s.eth, s.DepositAmount))
	s.Require().NoError(err)
	back, err := s.manager.ExpectedAssetAmount(s.ctx, opts, NewAssetAmountRequest(s.wmAddr, s.eth, minted))
	s.Require().NoError(err)
	locked, err := s.manager.NextLockedNonce(s.ctx, opts, NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)
	unused, err := s.manager.NextUnusedNonce(s.ctx, opts, NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)

	s.Require().Zero(new(big.Int).Div(ops.BigMul(s.DepositAmount, ethPrice), price).Cmp(minted))
	s.Require().Zero(new(big.Int).Div(ops.BigMul(minted, price), ethPrice).Cmp(back))
	s.Require().LessOrEqual(ops.BigSub(s.DepositAmount, back).Cmp(big.NewInt(2)), 0)
	if locked.Cmp(unused) < 0 {
		id, err := RequestID(s.eth, locked)
		s.Require().NoError(err)
		head, err := s.manager.Withdrawal(s.ctx, opts, NewRequestIDRequest(s.wmAddr, id))
		s.Require().NoError(err)
		s.Require().Positive(head.RSETHUnstaked.Sign())
		s.T().Logf("\toldest locked ETH withdrawal %s (%s): %s rsETH for %s wei from block %d, %d blocks ago", locked, id, head.RSETHUnstaked, head.ExpectedAssetAmount, head.WithdrawalStartBlock, latest.Number-head.WithdrawalStartBlock.Uint64())
	}

	s.T().Logf("Kelp Test02Quotes Result from block %d", latest.Number)
	s.T().Logf("\t%s wei ETH mints %s rsETH at %s, which withdraws %s wei", s.DepositAmount, minted, price, back)
}

func (s *KelpSuite) Test03CallsMapReverts() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head)
	funded := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2))))
	minDeposit, err := s.pool.MinAmountToDeposit(s.ctx, opts, NewDepositPoolRequest(s.poolAddr))
	s.Require().NoError(err)
	minted, err := s.pool.RSETHAmountToMint(s.ctx, opts, NewAssetAmountRequest(s.poolAddr, s.eth, s.SimulateAmount))
	s.Require().NoError(err)
	minOut, err := s.manager.MinRSETHAmountToWithdraw(s.ctx, opts, NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)
	queue, err := s.manager.UserAssociatedNonces(s.ctx, opts, NewUserAssetRequest(s.wmAddr, s.eth, s.actor))
	s.Require().NoError(err)

	small := s.pool.CallDepositETH(s.ctx, funded, NewDepositETHRequest(s.poolAddr, ops.BigSub(minDeposit, big.NewInt(1)), big.NewInt(0), s.ReferralID))
	s.Require().ErrorIs(small, ErrInvalidAmountToDeposit)
	greedy := s.pool.CallDepositETH(s.ctx, funded, NewDepositETHRequest(s.poolAddr, s.SimulateAmount, ops.BigAdd(minted, big.NewInt(1)), s.ReferralID))
	s.Require().ErrorIs(greedy, ErrMinimumAmountToReceiveNotMet)
	tiny := s.manager.CallInitiateWithdrawal(s.ctx, opts, NewWithdrawRequest(s.wmAddr, s.eth, ops.BigSub(minOut, big.NewInt(1)), s.ReferralID))
	s.Require().ErrorIs(tiny, ErrInvalidAmountToWithdraw)
	unfunded := s.manager.CallInitiateWithdrawal(s.ctx, opts, NewWithdrawRequest(s.wmAddr, s.eth, s.SimulateAmount, s.ReferralID))
	s.Require().ErrorIs(unfunded, erc20.ErrInsufficientAllowance)
	instant := s.manager.CallInstantWithdrawal(s.ctx, opts, NewWithdrawRequest(s.wmAddr, s.eth, minOut, s.ReferralID))
	enabled, err := s.manager.IsInstantWithdrawalEnabled(s.ctx, opts, NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)
	if !enabled {
		s.Require().ErrorIs(instant, ErrInstantWithdrawalNotEnabled)
	}
	if queue.End.Cmp(queue.Begin) == 0 {
		none := s.manager.CallCompleteWithdrawal(s.ctx, opts, NewCompleteWithdrawalRequest(s.wmAddr, s.eth, s.ReferralID))
		s.Require().ErrorIs(none, ErrNoWithdrawalRequests)
		s.T().Logf("\tcompleteWithdrawal with no request: %v", none)
	}

	s.T().Logf("Kelp Test03CallsMapReverts Result from block %d", latest.Number)
	s.T().Logf("\tdepositETH one wei under the minimum: %v", small)
	s.T().Logf("\tdepositETH expecting one rsETH wei over the quote: %v", greedy)
	s.T().Logf("\tinitiateWithdrawal one wei under the minimum: %v", tiny)
	s.T().Logf("\tinitiateWithdrawal without an allowance: %v", unfunded)
	s.T().Logf("\tinstantWithdrawal to ETH (enabled %t): %v", enabled, instant)
}

func (s *KelpSuite) Test04SimulateDepositAndWithdraw() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	minted, err := s.pool.RSETHAmountToMint(s.ctx, bind.NewCallOptions().WithBlock(head), NewAssetAmountRequest(s.poolAddr, s.eth, s.SimulateAmount))
	s.Require().NoError(err)
	expected, err := s.manager.ExpectedAssetAmount(s.ctx, bind.NewCallOptions().WithBlock(head), NewAssetAmountRequest(s.wmAddr, s.eth, minted))
	s.Require().NoError(err)
	unused, err := s.manager.NextUnusedNonce(s.ctx, bind.NewCallOptions().WithBlock(head), NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)

	deposit, err := EncodeDepositETH(minted, s.ReferralID)
	s.Require().NoError(err)
	approve, err := erc20.EncodeApprove(s.wmAddr, minted)
	s.Require().NoError(err)
	initiate, err := EncodeInitiateWithdrawal(s.eth, minted, s.ReferralID)
	s.Require().NoError(err)
	value, err := encoding.Hex.EncodeBig(s.SimulateAmount)
	s.Require().NoError(err)
	from := s.actor.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(deposit)).WithTo(s.poolAddr.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approve)).WithTo(s.rsethAddr.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(initiate)).WithTo(s.wmAddr.String()),
		).WithStateOverrides(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2)))),
	)
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().Len(blocks[0].Calls, 3)
	s.Require().True(blocks[0].Calls[0].Status, "depositETH: %v", blocks[0].Calls[0].Error)
	s.Require().True(blocks[0].Calls[1].Status, "approve: %v", blocks[0].Calls[1].Error)
	s.Require().True(blocks[0].Calls[2].Status, "initiateWithdrawal: %v", blocks[0].Calls[2].Error)

	deposits, err := ExtractETHDeposit(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Depositor.Equal(s.actor))
	s.Require().Zero(deposits[0].DepositAmount.Cmp(s.SimulateAmount))
	s.Require().Zero(deposits[0].RSETHMintAmount.Cmp(minted))
	s.Require().Equal(s.ReferralID, deposits[0].ReferralID)
	queued, err := ExtractAssetWithdrawalQueued(blocks[0].Calls[2].Logs)
	s.Require().NoError(err)
	s.Require().Len(queued, 1)
	s.Require().True(queued[0].Withdrawer.Equal(s.actor))
	s.Require().True(queued[0].Asset.Equal(s.eth))
	s.Require().Zero(queued[0].RSETHUnstaked.Cmp(minted))
	s.Require().Zero(queued[0].UserNonce.Cmp(unused))
	referrals, err := ExtractReferralIDEmitted(blocks[0].Calls[2].Logs)
	s.Require().NoError(err)
	s.Require().Len(referrals, 1)
	s.Require().Equal(s.ReferralID, referrals[0].ReferralID)

	s.T().Logf("Kelp Test04SimulateDepositAndWithdraw Result from block %d", latest.Number)
	s.T().Logf("\tBlock %d: depositETH %s wei -> %s rsETH gas %d, approve gas %d, initiateWithdrawal nonce %s for %s wei gas %d", blocks[0].Number, s.SimulateAmount, minted, blocks[0].Calls[0].GasUsed, blocks[0].Calls[1].GasUsed, queued[0].UserNonce, expected, blocks[0].Calls[2].GasUsed)
}

func (s *KelpSuite) Test05SimulateLidoRestake() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	amount := ops.BigSub(s.SimulateAmount, big.NewInt(2))
	minted, err := s.pool.RSETHAmountToMint(s.ctx, bind.NewCallOptions().WithBlock(head), NewAssetAmountRequest(s.poolAddr, s.steth, amount))
	s.Require().NoError(err)

	submit, err := lido.EncodeSubmit(types.ZeroAddress())
	s.Require().NoError(err)
	approve, err := erc20.EncodeApprove(s.poolAddr, amount)
	s.Require().NoError(err)
	deposit, err := EncodeDepositAsset(s.steth, amount, minted, s.ReferralID)
	s.Require().NoError(err)
	value, err := encoding.Hex.EncodeBig(s.SimulateAmount)
	s.Require().NoError(err)
	from := s.actor.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(submit)).WithTo(s.steth.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approve)).WithTo(s.steth.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(deposit)).WithTo(s.poolAddr.String()),
		).WithStateOverrides(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2)))),
	)
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().Len(blocks[0].Calls, 3)
	s.Require().True(blocks[0].Calls[0].Status, "submit: %v", blocks[0].Calls[0].Error)
	s.Require().True(blocks[0].Calls[1].Status, "approve: %v", blocks[0].Calls[1].Error)
	s.Require().True(blocks[0].Calls[2].Status, "depositAsset: %v", blocks[0].Calls[2].Error)

	submitted, err := lido.ExtractSubmitted(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(submitted, 1)
	s.Require().Zero(submitted[0].Amount.Cmp(s.SimulateAmount))
	deposits, err := ExtractAssetDeposit(blocks[0].Calls[2].Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Depositor.Equal(s.actor))
	s.Require().True(deposits[0].Asset.Equal(s.steth))
	s.Require().Zero(deposits[0].DepositAmount.Cmp(amount))
	s.Require().Zero(deposits[0].RSETHMintAmount.Cmp(minted))
	s.Require().Equal(s.ReferralID, deposits[0].ReferralID)

	s.T().Logf("Kelp Test05SimulateLidoRestake Result from block %d", latest.Number)
	s.T().Logf("\tBlock %d: Lido submit %s wei gas %d, stETH approve gas %d, depositAsset %s stETH -> %s rsETH gas %d", blocks[0].Number, s.SimulateAmount, blocks[0].Calls[0].GasUsed, blocks[0].Calls[1].GasUsed, amount, minted, blocks[0].Calls[2].GasUsed)
}

func (s *KelpSuite) Test06DepositETH() {
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	held, err := encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
	if held.Cmp(ops.BigAdd(s.DepositAmount, s.GasReserve)) < 0 {
		s.T().Skipf("actor %s holds %s wei, deposit needs %s plus gas", s.actor, held, s.DepositAmount)
	}
	quoted, err := s.pool.RSETHAmountToMint(s.ctx, nil, NewAssetAmountRequest(s.poolAddr, s.eth, s.DepositAmount))
	s.Require().NoError(err)
	req := NewDepositETHRequest(s.poolAddr, s.DepositAmount, quoted, s.ReferralID)
	s.Require().NoError(s.pool.CallDepositETH(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.pool.DepositETH(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "depositETH reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	rsethBefore, err := s.rseth.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	rsethAfter, err := s.rseth.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	deposits, err := ExtractETHDeposit(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Depositor.Equal(s.actor))
	s.Require().Zero(deposits[0].DepositAmount.Cmp(s.DepositAmount))
	s.Require().Equal(s.ReferralID, deposits[0].ReferralID)
	s.Require().GreaterOrEqual(deposits[0].RSETHMintAmount.Cmp(quoted), 0)
	s.Require().Zero(ops.BigSub(rsethAfter, rsethBefore).Cmp(deposits[0].RSETHMintAmount))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.IsZero())

	s.T().Logf("Kelp Test06DepositETH Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tdeposited %s wei for %s rsETH (quoted %s), rsETH %s -> %s", s.DepositAmount, deposits[0].RSETHMintAmount, quoted, rsethBefore, rsethAfter)
}

func (s *KelpSuite) Test07StakeLidoAndRestake() {
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	held, err := encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
	if held.Cmp(ops.BigAdd(s.DepositAmount, s.GasReserve)) < 0 {
		s.T().Skipf("actor %s holds %s wei, staking needs %s plus gas", s.actor, held, s.DepositAmount)
	}
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))

	staked, err := s.lido.Submit(s.ctx, opts, lido.NewSubmitRequest(s.steth, types.ZeroAddress(), s.DepositAmount))
	s.Require().NoError(err)
	stakeHash, err := staked.Hash()
	s.Require().NoError(err)
	stakeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, stakeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(stakeReceipt.Status, "submit reverted")
	submitted, err := lido.ExtractSubmitted(stakeReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(submitted, 1)
	s.Require().Zero(submitted[0].Amount.Cmp(s.DepositAmount))
	stethBefore, err := s.lido.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(stakeReceipt.BlockNumber-1)), erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	stethAfter, err := s.lido.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(stakeReceipt.BlockNumber)), erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	amount := ops.BigSub(stethAfter, stethBefore)
	s.Require().LessOrEqual(ops.BigSub(s.DepositAmount, amount).Cmp(big.NewInt(2)), 0)
	s.T().Logf("\tLido submit Tx %s (block %d, gas used %d, fee %s wei): %s wei -> %s stETH", stakeHash, stakeReceipt.BlockNumber, stakeReceipt.GasUsed, ops.BigMul(stakeReceipt.EffectiveGasPrice, new(big.Int).SetUint64(stakeReceipt.GasUsed)), s.DepositAmount, amount)

	approve, err := s.lido.Approve(s.ctx, opts, erc20.NewApproveRequest(s.steth, s.poolAddr, amount))
	s.Require().NoError(err)
	approveHash, err := approve.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "stETH approve reverted")
	s.T().Logf("\tstETH approve Tx %s (block %d, gas used %d, fee %s wei)", approveHash, approveReceipt.BlockNumber, approveReceipt.GasUsed, ops.BigMul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	quoted, err := s.pool.RSETHAmountToMint(s.ctx, nil, NewAssetAmountRequest(s.poolAddr, s.steth, amount))
	s.Require().NoError(err)
	req := NewDepositAssetRequest(s.poolAddr, s.steth, amount, quoted, s.ReferralID)
	s.Require().NoError(s.pool.CallDepositAsset(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))
	signed, err := s.pool.DepositAsset(s.ctx, opts, req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "depositAsset reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	rsethBefore, err := s.rseth.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	rsethAfter, err := s.rseth.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	left, err := s.lido.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	deposits, err := ExtractAssetDeposit(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Depositor.Equal(s.actor))
	s.Require().True(deposits[0].Asset.Equal(s.steth))
	s.Require().Zero(deposits[0].DepositAmount.Cmp(amount))
	s.Require().Equal(s.ReferralID, deposits[0].ReferralID)
	s.Require().GreaterOrEqual(deposits[0].RSETHMintAmount.Cmp(quoted), 0)
	s.Require().Zero(ops.BigSub(rsethAfter, rsethBefore).Cmp(deposits[0].RSETHMintAmount))
	s.Require().LessOrEqual(ops.BigSub(left, stethBefore).Cmp(big.NewInt(2)), 0)

	s.T().Logf("Kelp Test07StakeLidoAndRestake Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\trestaked %s stETH for %s rsETH (quoted %s), rsETH %s -> %s, stETH left %s", amount, deposits[0].RSETHMintAmount, quoted, rsethBefore, rsethAfter, left)
}

func (s *KelpSuite) Test08InitiateWithdrawal() {
	held, err := s.rseth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	minOut, err := s.manager.MinRSETHAmountToWithdraw(s.ctx, nil, NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)
	if held.Cmp(minOut) < 0 {
		s.T().Skipf("actor %s holds %s rsETH, a withdrawal needs %s", s.actor, held, minOut)
	}
	opts := bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer))
	allowance, err := s.rseth.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.rsethAddr, s.actor, s.wmAddr))
	s.Require().NoError(err)
	if allowance.Cmp(held) < 0 {
		approve, err := s.rseth.Approve(s.ctx, opts, erc20.NewApproveRequest(s.rsethAddr, s.wmAddr, held))
		s.Require().NoError(err)
		approveHash, err := approve.Hash()
		s.Require().NoError(err)
		approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(approveReceipt.Status, "approve reverted")
		s.T().Logf("\tapprove Tx %s (block %d, gas used %d, fee %s wei)", approveHash, approveReceipt.BlockNumber, approveReceipt.GasUsed, ops.BigMul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))
	}
	expected, err := s.manager.ExpectedAssetAmount(s.ctx, nil, NewAssetAmountRequest(s.wmAddr, s.eth, held))
	s.Require().NoError(err)
	req := NewWithdrawRequest(s.wmAddr, s.eth, held, s.ReferralID)
	s.Require().NoError(s.manager.CallInitiateWithdrawal(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.manager.InitiateWithdrawal(s.ctx, opts, req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "initiateWithdrawal reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	queued, err := ExtractAssetWithdrawalQueued(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(queued, 1)
	s.Require().True(queued[0].Withdrawer.Equal(s.actor))
	s.Require().Zero(queued[0].RSETHUnstaked.Cmp(held))
	queue, err := s.manager.UserAssociatedNonces(s.ctx, after, NewUserAssetRequest(s.wmAddr, s.eth, s.actor))
	s.Require().NoError(err)
	last, err := s.manager.UserWithdrawal(s.ctx, after, NewUserWithdrawalIndexRequest(s.wmAddr, s.eth, s.actor, ops.BigSub(ops.BigSub(queue.End, queue.Begin), big.NewInt(1))))
	s.Require().NoError(err)
	s.Require().Zero(last.UserNonce.Cmp(queued[0].UserNonce))
	s.Require().Zero(last.RSETHAmount.Cmp(held))
	s.Require().Equal(receipt.BlockNumber, last.WithdrawalStartBlock.Uint64())
	remaining, err := s.rseth.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.rsethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(remaining.Sign())

	s.T().Logf("Kelp Test08InitiateWithdrawal Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\twithdrawal nonce %s: %s rsETH for %s wei (quoted %s)", queued[0].UserNonce, held, last.ExpectedAssetAmount, expected)
}

func (s *KelpSuite) Test09CompleteWithdrawal() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	queue, err := s.manager.UserAssociatedNonces(s.ctx, opts, NewUserAssetRequest(s.wmAddr, s.eth, s.actor))
	s.Require().NoError(err)
	if queue.End.Cmp(queue.Begin) == 0 {
		s.T().Skipf("actor %s has no open ETH withdrawal", s.actor)
	}
	oldest, err := s.manager.UserWithdrawal(s.ctx, opts, NewUserWithdrawalIndexRequest(s.wmAddr, s.eth, s.actor, big.NewInt(0)))
	s.Require().NoError(err)
	locked, err := s.manager.NextLockedNonce(s.ctx, opts, NewAssetRequest(s.wmAddr, s.eth))
	s.Require().NoError(err)
	req := NewCompleteWithdrawalRequest(s.wmAddr, s.eth, s.ReferralID)
	if oldest.UserNonce.Cmp(locked) >= 0 {
		early := s.manager.CallCompleteWithdrawal(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
		s.Require().ErrorIs(early, ErrWithdrawalLocked)
		s.T().Skipf("withdrawal nonce %s from block %d waits for the operator, who has unlocked up to %s (%d blocks ago): %v", oldest.UserNonce, oldest.WithdrawalStartBlock, locked, latest.Number-oldest.WithdrawalStartBlock.Uint64(), early)
	}
	s.Require().NoError(s.manager.CallCompleteWithdrawal(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.manager.CompleteWithdrawal(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "completeWithdrawal reverted")

	finalized, err := ExtractAssetWithdrawalFinalized(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(finalized, 1)
	s.Require().True(finalized[0].Withdrawer.Equal(s.actor))
	s.Require().Zero(finalized[0].AmountBurned.Cmp(oldest.RSETHAmount))
	s.Require().Zero(finalized[0].AmountReceived.Cmp(oldest.ExpectedAssetAmount))
	left, err := s.manager.UserAssociatedNonces(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewUserAssetRequest(s.wmAddr, s.eth, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(left.End, left.Begin).Cmp(ops.BigSub(ops.BigSub(queue.End, queue.Begin), big.NewInt(1))))

	s.T().Logf("Kelp Test09CompleteWithdrawal Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tclaimed nonce %s: %s wei for %s rsETH, queued at block %d", oldest.UserNonce, finalized[0].AmountReceived, finalized[0].AmountBurned, oldest.WithdrawalStartBlock)
}
