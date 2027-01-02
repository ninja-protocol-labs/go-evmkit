package stakemanager

import (
	"context"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type StakeManagerSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	StakeManagerHex     string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	FirstValidatorID    int64
	POLPermitName       string
	POLPermitVersion    string
	DelegateAmount      *big.Int
	SellAmount          *big.Int
	SimulateAmount      *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client      rpc.Client
	key         *types.PrivateKey
	actor       *types.Address
	chainID     *big.Int
	managerAddr *types.Address
	pol         *types.Address
	logger      *types.Address
	eventsHub   *types.Address
	validatorID *big.Int
	shareAddr   *types.Address
	startPOL    *big.Int

	manager *StakeManager
	share   *ValidatorShare
	token   *erc20.ERC20
	permit  *erc2612.ERC2612
}

func TestStakeManagerSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Polygon.StakeManager == "" {
		t.Skip("testenv: no Polygon StakeManager configured for this network")
	}

	suite.Run(t, &StakeManagerSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		StakeManagerHex:     c.Addresses.Protocol.Polygon.StakeManager,
		ChainID:             c.Constant.ChainID,
		Timeout:             20 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      5 * time.Minute,
		LimitBuffer:         200,
		FirstValidatorID:    8,
		POLPermitName:       "Polygon Ecosystem Token",
		POLPermitVersion:    "1",
		DelegateAmount:      big.NewInt(2_000_000_000_000_000_000),
		SellAmount:          big.NewInt(1_000_000_000_000_000_000),
		SimulateAmount:      big.NewInt(5_000_000_000_000_000_000),
	})
}

func (s *StakeManagerSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.manager = NewStakeManager(s.client)
	s.share = NewValidatorShare(s.client)
	s.token = erc20.New(s.client)
	s.permit = erc2612.New(s.client)
	s.chainID = big.NewInt(int64(s.ChainID))

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.managerAddr, err = types.NewAddressFromHex(s.StakeManagerHex)
	s.Require().NoError(err)
	req := NewStakeManagerRequest(s.managerAddr)
	s.pol, err = s.manager.Token(s.ctx, nil, req)
	s.Require().NoError(err)
	s.logger, err = s.manager.Logger(s.ctx, nil, req)
	s.Require().NoError(err)
	s.eventsHub, err = s.manager.EventsHub(s.ctx, nil, req)
	s.Require().NoError(err)

	counter, err := s.manager.NFTCounter(s.ctx, nil, req)
	s.Require().NoError(err)
	for id := s.FirstValidatorID; id < counter.Int64(); id++ {
		v, err := s.manager.Validator(s.ctx, nil, NewValidatorIDRequest(s.managerAddr, big.NewInt(id)))
		s.Require().NoError(err)
		if v.Status != ValidatorActive || v.DeactivationEpoch.Sign() != 0 || v.ContractAddress.IsZero() {
			continue
		}
		locked, err := s.share.IsLocked(s.ctx, nil, NewValidatorShareRequest(v.ContractAddress))
		s.Require().NoError(err)
		delegation, err := s.share.Delegation(s.ctx, nil, NewValidatorShareRequest(v.ContractAddress))
		s.Require().NoError(err)
		if locked || !delegation {
			continue
		}
		s.validatorID, s.shareAddr = big.NewInt(id), v.ContractAddress
		break
	}
	s.Require().NotNil(s.shareAddr, "no active, unlocked validator accepting delegation from ID %d to %s", s.FirstValidatorID, counter)

	s.startPOL, err = s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pol, s.actor))
	s.Require().NoError(err)
}

func (s *StakeManagerSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startPOL == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	endPOL, err := s.token.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.pol, s.actor))
	if err != nil {
		s.T().Logf("StakeManager TearDownSuite: actor POL: %v", err)
		return
	}
	stake, err := s.share.StakeAndRewards(ctx, nil, NewDelegatorRequest(s.shareAddr, s.actor))
	if err != nil {
		s.T().Logf("StakeManager TearDownSuite: validator %s: %v", s.validatorID, err)
		return
	}
	nonce, err := s.share.UnbondNonce(ctx, nil, NewDelegatorRequest(s.shareAddr, s.actor))
	if err != nil {
		s.T().Logf("StakeManager TearDownSuite: validator %s: %v", s.validatorID, err)
		return
	}
	s.T().Logf("StakeManager TearDownSuite: validator %s stake %s wei, reward %s wei, unbond nonce %s", s.validatorID, stake.Stake, stake.LiquidRewards, nonce)
	s.T().Logf("StakeManager TearDownSuite: actor %s POL %s -> %s (change %s wei)", s.actor, s.startPOL, endPOL, ops.BigSub(endPOL, s.startPOL))
}

func (s *StakeManagerSuite) Test01StakeManagerReads() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewStakeManagerRequest(s.managerAddr)
	id := NewValidatorIDRequest(s.managerAddr, s.validatorID)

	epoch, err := s.manager.Epoch(s.ctx, opts, req)
	s.Require().NoError(err)
	delay, err := s.manager.WithdrawalDelay(s.ctx, opts, req)
	s.Require().NoError(err)
	dynasty, err := s.manager.Dynasty(s.ctx, opts, req)
	s.Require().NoError(err)
	interval, err := s.manager.CheckpointBlockInterval(s.ctx, opts, req)
	s.Require().NoError(err)
	reward, err := s.manager.CheckpointReward(s.ctx, opts, req)
	s.Require().NoError(err)
	size, err := s.manager.CurrentValidatorSetSize(s.ctx, opts, req)
	s.Require().NoError(err)
	setStake, err := s.manager.CurrentValidatorSetTotalStake(s.ctx, opts, req)
	s.Require().NoError(err)
	threshold, err := s.manager.ValidatorThreshold(s.ctx, opts, req)
	s.Require().NoError(err)
	state, err := s.manager.ValidatorState(s.ctx, opts, req)
	s.Require().NoError(err)
	total, err := s.manager.TotalStaked(s.ctx, opts, req)
	s.Require().NoError(err)
	rewards, err := s.manager.TotalRewards(s.ctx, opts, req)
	s.Require().NoError(err)
	liquidated, err := s.manager.TotalRewardsLiquidated(s.ctx, opts, req)
	s.Require().NoError(err)
	minDeposit, err := s.manager.MinDeposit(s.ctx, opts, req)
	s.Require().NoError(err)
	enabled, err := s.manager.DelegationEnabled(s.ctx, opts, req)
	s.Require().NoError(err)
	matic, err := s.manager.TokenMatic(s.ctx, opts, req)
	s.Require().NoError(err)
	registry, err := s.manager.Registry(s.ctx, opts, req)
	s.Require().NoError(err)
	nft, err := s.manager.NFTContract(s.ctx, opts, req)
	s.Require().NoError(err)
	factory, err := s.manager.ValidatorShareFactory(s.ctx, opts, req)
	s.Require().NoError(err)
	counter, err := s.manager.NFTCounter(s.ctx, opts, req)
	s.Require().NoError(err)

	validator, err := s.manager.Validator(s.ctx, opts, id)
	s.Require().NoError(err)
	contract, err := s.manager.ValidatorContract(s.ctx, opts, id)
	s.Require().NoError(err)
	isValidator, err := s.manager.IsValidator(s.ctx, opts, id)
	s.Require().NoError(err)
	stake, err := s.manager.ValidatorStake(s.ctx, opts, id)
	s.Require().NoError(err)
	ownReward, err := s.manager.ValidatorReward(s.ctx, opts, id)
	s.Require().NoError(err)
	delegated, err := s.manager.DelegatedAmount(s.ctx, opts, id)
	s.Require().NoError(err)
	delegatorsReward, err := s.manager.DelegatorsReward(s.ctx, opts, id)
	s.Require().NoError(err)
	owner, err := s.manager.OwnerOf(s.ctx, opts, id)
	s.Require().NoError(err)
	ownerID, err := s.manager.ValidatorIDOf(s.ctx, opts, NewValidatorOwnerRequest(s.managerAddr, owner))
	s.Require().NoError(err)
	signerID, err := s.manager.SignerToValidator(s.ctx, opts, NewSignerRequest(s.managerAddr, validator.Signer))
	s.Require().NoError(err)

	s.Require().True(enabled)
	s.Require().Positive(epoch.Sign())
	s.Require().Positive(delay.Sign())
	s.Require().False(matic.IsZero())
	s.Require().False(registry.IsZero())
	s.Require().False(factory.IsZero())
	s.Require().LessOrEqual(size.Cmp(threshold), 0)
	s.Require().Zero(setStake.Cmp(state.Amount))
	s.Require().Negative(s.validatorID.Cmp(counter))
	s.Require().True(isValidator)
	s.Require().True(contract.Equal(s.shareAddr))
	s.Require().True(validator.ContractAddress.Equal(s.shareAddr))
	s.Require().Zero(stake.Cmp(validator.Amount))
	s.Require().GreaterOrEqual(ownReward.Cmp(validator.Reward), 0)
	s.Require().Zero(delegated.Cmp(validator.DelegatedAmount))
	s.Require().GreaterOrEqual(delegatorsReward.Cmp(validator.DelegatorsReward), 0)
	s.Require().Zero(ownerID.Cmp(s.validatorID))
	s.Require().Zero(signerID.Cmp(s.validatorID))

	s.T().Logf("StakeManager Test01StakeManagerReads Result from block %d", latest.Number)
	s.T().Logf("\tepoch %s, withdrawalDelay %s, dynasty %s, checkpoint interval %s blocks, reward %s wei", epoch, delay, dynasty, interval, reward)
	s.T().Logf("\tvalidators %s/%s (stakers %s), set stake %s of %s wei, min deposit %s, rewards %s liquidated %s", size, threshold, state.StakerCount, setStake, total, minDeposit, rewards, liquidated)
	s.T().Logf("\tPOL %s, MATIC %s, registry %s, logger %s, eventsHub %s, NFT %s (next ID %s), factory %s", s.pol, matic, registry, s.logger, s.eventsHub, nft, counter, factory)
	s.T().Logf("\tvalidator %s: share %s, owner %s, signer %s, stake %s, delegated %s, commission %s%%, delegators reward %s", s.validatorID, s.shareAddr, owner, validator.Signer, stake, delegated, validator.CommissionRate, delegatorsReward)
}

func (s *StakeManagerSuite) Test02ValidatorShareReads() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewValidatorShareRequest(s.shareAddr)
	who := NewDelegatorRequest(s.shareAddr, s.actor)

	name, err := s.share.Name(s.ctx, opts, erc20.NewNameRequest(s.shareAddr))
	s.Require().NoError(err)
	symbol, err := s.share.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.shareAddr))
	s.Require().NoError(err)
	decimals, err := s.share.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.shareAddr))
	s.Require().NoError(err)
	supply, err := s.share.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.shareAddr))
	s.Require().NoError(err)
	shares, err := s.share.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.shareAddr, s.actor))
	s.Require().NoError(err)
	id, err := s.share.ValidatorID(s.ctx, opts, req)
	s.Require().NoError(err)
	manager, err := s.share.StakeManager(s.ctx, opts, req)
	s.Require().NoError(err)
	logger, err := s.share.StakingLogger(s.ctx, opts, req)
	s.Require().NoError(err)
	rate, err := s.share.ExchangeRate(s.ctx, opts, req)
	s.Require().NoError(err)
	withdrawRate, err := s.share.WithdrawExchangeRate(s.ctx, opts, req)
	s.Require().NoError(err)
	active, err := s.share.ActiveAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	pool, err := s.share.WithdrawPool(s.ctx, opts, req)
	s.Require().NoError(err)
	poolShares, err := s.share.WithdrawShares(s.ctx, opts, req)
	s.Require().NoError(err)
	minAmount, err := s.share.MinAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	rewardPerShare, err := s.share.RewardPerShare(s.ctx, opts, req)
	s.Require().NoError(err)
	lastRewardPerShare, err := s.share.LastRewardPerShare(s.ctx, opts, req)
	s.Require().NoError(err)
	total, err := s.share.TotalStake(s.ctx, opts, who)
	s.Require().NoError(err)
	stake, err := s.share.StakeAndRewards(s.ctx, opts, who)
	s.Require().NoError(err)
	liquid, err := s.share.LiquidRewards(s.ctx, opts, who)
	s.Require().NoError(err)
	initial, err := s.share.InitialRewardPerShare(s.ctx, opts, who)
	s.Require().NoError(err)
	nonce, err := s.share.UnbondNonce(s.ctx, opts, who)
	s.Require().NoError(err)
	legacy, err := s.share.LegacyUnbond(s.ctx, opts, who)
	s.Require().NoError(err)
	delegated, err := s.manager.DelegatedAmount(s.ctx, opts, NewValidatorIDRequest(s.managerAddr, s.validatorID))
	s.Require().NoError(err)

	precision := ExchangeRatePrecision(s.validatorID)
	s.Require().Equal(uint8(18), decimals)
	s.Require().Zero(id.Cmp(s.validatorID))
	s.Require().True(manager.Equal(s.managerAddr))
	s.Require().True(logger.Equal(s.logger))
	s.Require().Positive(rate.Sign())
	s.Require().Zero(active.Cmp(delegated))
	s.Require().GreaterOrEqual(rewardPerShare.Cmp(lastRewardPerShare), 0)
	s.Require().Zero(total.Amount.Cmp(stake.Stake))
	s.Require().Zero(total.ExchangeRate.Cmp(rate))
	s.Require().Zero(liquid.Cmp(stake.LiquidRewards))
	s.Require().Zero(new(big.Int).Div(ops.BigMul(shares, rate), precision).Cmp(total.Amount))
	s.Require().Zero(legacy.Shares.Sign(), "a legacy unbond blocks buyVoucher")
	if nonce.Sign() > 0 {
		last, err := s.share.Unbond(s.ctx, opts, NewUnbondRequest(s.shareAddr, s.actor, nonce))
		s.Require().NoError(err)
		s.T().Logf("\tlast unbond %s: %s shares, withdrawEpoch %s", nonce, last.Shares, last.WithdrawEpoch)
	}

	s.T().Logf("StakeManager Test02ValidatorShareReads Result from block %d", latest.Number)
	s.T().Logf("\t%s (%s), supply %s, exchange rate %s / %s, withdraw rate %s, active %s wei", name, symbol, supply, rate, precision, withdrawRate, active)
	s.T().Logf("\twithdraw pool %s wei over %s shares, min reward %s, reward per share %s (synced %s)", pool, poolShares, minAmount, rewardPerShare, lastRewardPerShare)
	s.T().Logf("\tactor %s: %s shares worth %s wei, reward %s wei, initial reward per share %s, unbond nonce %s", s.actor, shares, total.Amount, liquid, initial, nonce)
}

func (s *StakeManagerSuite) Test03CallsMapReverts() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	stranger := bind.NewCallOptions().WithFrom(s.shareAddr).WithBlock(head)

	_, noAllowance := s.share.CallBuyVoucherPOL(s.ctx, stranger, NewBuyVoucherRequest(s.shareAddr, s.SimulateAmount, big.NewInt(0)))
	s.Require().ErrorIs(noAllowance, erc20.ErrInsufficientAllowance)
	tooMuch := s.share.CallSellVoucherNewPOL(s.ctx, stranger, NewSellVoucherRequest(s.shareAddr, big.NewInt(1), big.NewInt(1)))
	s.Require().ErrorIs(tooMuch, ErrTooMuchRequested)

	nonce, err := s.permit.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.pol, s.actor))
	s.Require().NoError(err)
	past := new(big.Int).SetUint64(latest.Timestamp - 60)
	expired, err := erc2612.NewPermit(s.actor, s.managerAddr, s.SimulateAmount, nonce, past).Sign(eip712.NewDomain(s.POLPermitName, s.POLPermitVersion, s.chainID, s.pol, nil), s.key)
	s.Require().NoError(err)
	_, late := s.share.CallBuyVoucherWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(head), NewBuyVoucherWithPermitRequest(s.shareAddr, s.SimulateAmount, big.NewInt(0), past, expired))
	s.Require().ErrorIs(late, ErrPermitExpired)

	rate, err := s.share.ExchangeRate(s.ctx, bind.NewCallOptions().WithBlock(head), NewValidatorShareRequest(s.shareAddr))
	s.Require().NoError(err)
	_, notOne := s.share.CallRestakeAndStakePOL(s.ctx, stranger, NewRestakeAndStakeRequest(s.shareAddr, big.NewInt(1)))
	if rate.Cmp(ExchangeRatePrecision(s.validatorID)) != 0 {
		s.Require().ErrorIs(notOne, ErrExchangeRateNotOne)
	}

	s.T().Logf("StakeManager Test03CallsMapReverts Result from block %d", latest.Number)
	s.T().Logf("\tbuyVoucherPOL without allowance: %v", noAllowance)
	s.T().Logf("\tsellVoucher_newPOL from a non-delegator: %v", tooMuch)
	s.T().Logf("\tbuyVoucherWithPermit past its deadline: %v", late)
	s.T().Logf("\trestakeAndStakePOL at exchange rate %s: %v", rate, notOne)
}

func (s *StakeManagerSuite) Test04SimulateDelegateUnbondClaim() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	epoch, err := s.manager.Epoch(s.ctx, opts, NewStakeManagerRequest(s.managerAddr))
	s.Require().NoError(err)
	delay, err := s.manager.WithdrawalDelay(s.ctx, opts, NewStakeManagerRequest(s.managerAddr))
	s.Require().NoError(err)
	nonce, err := s.share.UnbondNonce(s.ctx, opts, NewDelegatorRequest(s.shareAddr, s.actor))
	s.Require().NoError(err)
	next := ops.BigAdd(nonce, big.NewInt(1))
	sell := new(big.Int).Rsh(s.SimulateAmount, 1)

	approve, err := erc20.EncodeApprove(s.managerAddr, s.SimulateAmount)
	s.Require().NoError(err)
	buy, err := EncodeBuyVoucherPOL(s.SimulateAmount, big.NewInt(0))
	s.Require().NoError(err)
	unbond, err := EncodeSellVoucherNewPOL(sell, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)))
	s.Require().NoError(err)
	claim, err := EncodeUnstakeClaimTokensNewPOL(next)
	s.Require().NoError(err)
	balanceSlot := core.Keccak256(slices.Concat(make([]byte, 12), s.actor.Bytes(), make([]byte, 32))).Array()
	epochSlot := [32]byte{31: 9}
	from := s.actor.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(approve)).WithTo(s.pol.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(buy)).WithTo(s.shareAddr.String()),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(unbond)).WithTo(s.shareAddr.String()),
		).WithStateOverrides(rpc.NewStateOverride().WithStateDiff(s.pol, balanceSlot, [32]byte(s.SimulateAmount.FillBytes(make([]byte, 32))))),
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(claim)).WithTo(s.shareAddr.String()),
		).WithStateOverrides(rpc.NewStateOverride().WithStateDiff(s.managerAddr, epochSlot, [32]byte(ops.BigAdd(epoch, delay).FillBytes(make([]byte, 32))))),
	)
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 2)
	s.Require().True(blocks[0].Calls[0].Status, "approve: %v", blocks[0].Calls[0].Error)
	s.Require().True(blocks[0].Calls[1].Status, "buyVoucherPOL: %v", blocks[0].Calls[1].Error)
	s.Require().True(blocks[0].Calls[2].Status, "sellVoucher_newPOL: %v", blocks[0].Calls[2].Error)
	s.Require().True(blocks[1].Calls[0].Status, "unstakeClaimTokens_newPOL: %v", blocks[1].Calls[0].Error)

	deposited, err := DecodeBuyVoucherPOL(blocks[0].Calls[1].ReturnData)
	s.Require().NoError(err)
	minted, err := ExtractShareMinted(blocks[0].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().True(minted[0].Contract.Equal(s.logger))
	s.Require().True(minted[0].User.Equal(s.actor))
	s.Require().Zero(minted[0].ValidatorID.Cmp(s.validatorID))
	s.Require().Zero(minted[0].Amount.Cmp(deposited))
	s.Require().LessOrEqual(ops.BigSub(s.SimulateAmount, deposited).Cmp(ExchangeRatePrecision(s.validatorID)), 0)
	burned, err := ExtractShareBurnedWithID(blocks[0].Calls[2].Logs)
	s.Require().NoError(err)
	s.Require().Len(burned, 1)
	s.Require().True(burned[0].Contract.Equal(s.eventsHub))
	s.Require().Zero(burned[0].Nonce.Cmp(next))
	s.Require().Zero(burned[0].Amount.Cmp(sell))
	unstaked, err := ExtractDelegatorUnstakeWithID(blocks[1].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(unstaked, 1)
	s.Require().Zero(unstaked[0].Nonce.Cmp(next))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(unstaked[0].Amount, sell)).Cmp(big.NewInt(1)), 0)
	transfers, err := erc20.ExtractTransfers(blocks[1].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.pol))
	s.Require().True(transfers[0].From.Equal(s.managerAddr))
	s.Require().True(transfers[0].To.Equal(s.actor))
	s.Require().Zero(transfers[0].Value.Cmp(unstaked[0].Amount))

	s.T().Logf("StakeManager Test04SimulateDelegateUnbondClaim Result from block %d (epoch %s, claim at %s)", latest.Number, epoch, ops.BigAdd(epoch, delay))
	s.T().Logf("\tbuyVoucherPOL %s wei: deposited %s for %s shares, gas %d", s.SimulateAmount, deposited, minted[0].Tokens, blocks[0].Calls[1].GasUsed)
	s.T().Logf("\tsellVoucher_newPOL %s wei: nonce %s burned %s shares, gas %d", sell, burned[0].Nonce, burned[0].Tokens, blocks[0].Calls[2].GasUsed)
	s.T().Logf("\tunstakeClaimTokens_newPOL %s: paid %s wei, gas %d", next, transfers[0].Value, blocks[1].Calls[0].GasUsed)
}

func (s *StakeManagerSuite) Test05SimulateBuyVoucherWithPermit() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	nonce, err := s.permit.Nonces(s.ctx, bind.NewCallOptions().WithBlock(head), erc2612.NewNoncesRequest(s.pol, s.actor))
	s.Require().NoError(err)
	deadline := new(big.Int).SetUint64(latest.Timestamp + 3600)
	sig, err := erc2612.NewPermit(s.actor, s.managerAddr, s.SimulateAmount, nonce, deadline).Sign(eip712.NewDomain(s.POLPermitName, s.POLPermitVersion, s.chainID, s.pol, nil), s.key)
	s.Require().NoError(err)
	req := NewBuyVoucherWithPermitRequest(s.shareAddr, s.SimulateAmount, big.NewInt(0), deadline, sig)
	balanceSlot := core.Keccak256(slices.Concat(make([]byte, 12), s.actor.Bytes(), make([]byte, 32))).Array()
	override := rpc.NewStateOverride().WithStateDiff(s.pol, balanceSlot, [32]byte(s.SimulateAmount.FillBytes(make([]byte, 32))))

	quoted, err := s.share.CallBuyVoucherWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(override), req)
	s.Require().NoError(err)
	calldata, err := EncodeBuyVoucherWithPermit(s.SimulateAmount, big.NewInt(0), deadline, sig)
	s.Require().NoError(err)
	payload := rpc.NewSimulateRequest(*rpc.NewSimulateBlock(
		*rpc.NewCallArgs(s.actor.String(), "", encoding.Hex.EncodePrefixed(calldata)).WithTo(s.shareAddr.String()),
	).WithStateOverrides(override))
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().True(blocks[0].Calls[0].Status, "buyVoucherWithPermit: %v", blocks[0].Calls[0].Error)

	deposited, err := DecodeBuyVoucherWithPermit(blocks[0].Calls[0].ReturnData)
	s.Require().NoError(err)
	s.Require().Zero(deposited.Cmp(quoted))
	minted, err := ExtractShareMinted(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().Zero(minted[0].Amount.Cmp(deposited))
	transfers, err := erc20.ExtractTransfers(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().NotEmpty(transfers)
	last := transfers[len(transfers)-1]
	s.Require().True(last.From.Equal(s.actor))
	s.Require().True(last.To.Equal(s.managerAddr))
	s.Require().Zero(last.Value.Cmp(deposited))

	s.T().Logf("StakeManager Test05SimulateBuyVoucherWithPermit Result from block %d", latest.Number)
	s.T().Logf("\tpermit nonce %s until %s: deposited %s wei for %s shares, gas %d", nonce, deadline, deposited, minted[0].Tokens, blocks[0].Calls[0].GasUsed)
}

func (s *StakeManagerSuite) Test06Delegate() {
	held, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.pol, s.actor))
	s.Require().NoError(err)
	if held.Cmp(s.DelegateAmount) < 0 {
		s.T().Skipf("actor %s holds %s POL wei, delegate needs %s", s.actor, held, s.DelegateAmount)
	}
	cfg := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)

	allowance, err := s.token.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.pol, s.actor, s.managerAddr))
	s.Require().NoError(err)
	if allowance.Cmp(s.DelegateAmount) < 0 {
		signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, cfg), erc20.NewApproveRequest(s.pol, s.managerAddr, s.DelegateAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "approve reverted")
		s.T().Logf("\tapprove Tx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	}

	req := NewBuyVoucherRequest(s.shareAddr, s.DelegateAmount, big.NewInt(0))
	quoted, err := s.share.CallBuyVoucherPOL(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)
	signed, err := s.share.BuyVoucherPOL(s.ctx, bind.NewTransactOptions(s.key, cfg), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "buyVoucherPOL reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	sharesBefore, err := s.share.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.shareAddr, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.share.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.shareAddr, s.actor))
	s.Require().NoError(err)
	stake, err := s.share.TotalStake(s.ctx, after, NewDelegatorRequest(s.shareAddr, s.actor))
	s.Require().NoError(err)
	minted, err := ExtractShareMinted(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().True(minted[0].User.Equal(s.actor))
	s.Require().Zero(minted[0].Amount.Cmp(quoted))
	s.Require().Zero(ops.BigSub(sharesAfter, sharesBefore).Cmp(minted[0].Tokens))

	s.T().Logf("StakeManager Test06Delegate Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tdelegated %s wei (quoted %s) to validator %s for %s shares, shares %s -> %s worth %s wei", minted[0].Amount, quoted, s.validatorID, minted[0].Tokens, sharesBefore, sharesAfter, stake.Amount)
}

func (s *StakeManagerSuite) Test07WithdrawRewards() {
	req := NewValidatorShareRequest(s.shareAddr)
	reward, err := s.share.LiquidRewards(s.ctx, nil, NewDelegatorRequest(s.shareAddr, s.actor))
	s.Require().NoError(err)
	minAmount, err := s.share.MinAmount(s.ctx, nil, req)
	s.Require().NoError(err)
	if reward.Cmp(minAmount) < 0 {
		s.T().Skipf("actor reward %s wei is below the %s wei minimum, rewards arrive with checkpoints", reward, minAmount)
	}
	s.Require().NoError(s.share.CallWithdrawRewardsPOL(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.share.WithdrawRewardsPOL(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdrawRewardsPOL reverted")

	claimed, err := ExtractDelegatorClaimedRewards(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, 1)
	s.Require().True(claimed[0].User.Equal(s.actor))
	s.Require().GreaterOrEqual(claimed[0].Rewards.Cmp(reward), 0)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.pol))
	s.Require().Zero(transfers[0].Value.Cmp(claimed[0].Rewards))

	s.T().Logf("StakeManager Test07WithdrawRewards Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tclaimed %s POL wei (read %s before the tx)", claimed[0].Rewards, reward)
}

func (s *StakeManagerSuite) Test08SellVoucher() {
	who := NewDelegatorRequest(s.shareAddr, s.actor)
	stake, err := s.share.TotalStake(s.ctx, nil, who)
	s.Require().NoError(err)
	if stake.Amount.Cmp(s.SellAmount) < 0 {
		s.T().Skipf("actor stake %s wei is below the %s wei to unbond", stake.Amount, s.SellAmount)
	}
	nonce, err := s.share.UnbondNonce(s.ctx, nil, who)
	s.Require().NoError(err)
	req := NewSellVoucherRequest(s.shareAddr, s.SellAmount, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)))
	s.Require().NoError(s.share.CallSellVoucherNewPOL(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.share.SellVoucherNewPOL(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "sellVoucher_newPOL reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	next, err := s.share.UnbondNonce(s.ctx, after, who)
	s.Require().NoError(err)
	unbond, err := s.share.Unbond(s.ctx, after, NewUnbondRequest(s.shareAddr, s.actor, next))
	s.Require().NoError(err)
	epoch, err := s.manager.Epoch(s.ctx, after, NewStakeManagerRequest(s.managerAddr))
	s.Require().NoError(err)
	delay, err := s.manager.WithdrawalDelay(s.ctx, after, NewStakeManagerRequest(s.managerAddr))
	s.Require().NoError(err)
	burned, err := ExtractShareBurnedWithID(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burned, 1)
	s.Require().Zero(next.Cmp(ops.BigAdd(nonce, big.NewInt(1))))
	s.Require().Zero(burned[0].Nonce.Cmp(next))
	s.Require().Zero(burned[0].Amount.Cmp(s.SellAmount))
	s.Require().Zero(unbond.Shares.Cmp(burned[0].Tokens))
	s.Require().Zero(unbond.WithdrawEpoch.Cmp(epoch))

	s.T().Logf("StakeManager Test08SellVoucher Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tunbond %s: %s wei for %s withdraw shares at epoch %s, claimable from epoch %s", next, burned[0].Amount, unbond.Shares, unbond.WithdrawEpoch, ops.BigAdd(unbond.WithdrawEpoch, delay))
}

func (s *StakeManagerSuite) Test09ClaimUnbond() {
	who := NewDelegatorRequest(s.shareAddr, s.actor)
	epoch, err := s.manager.Epoch(s.ctx, nil, NewStakeManagerRequest(s.managerAddr))
	s.Require().NoError(err)
	delay, err := s.manager.WithdrawalDelay(s.ctx, nil, NewStakeManagerRequest(s.managerAddr))
	s.Require().NoError(err)
	last, err := s.share.UnbondNonce(s.ctx, nil, who)
	s.Require().NoError(err)
	var ready, pending *big.Int
	var waiting *Unbond
	for n := int64(1); n <= last.Int64(); n++ {
		unbond, err := s.share.Unbond(s.ctx, nil, NewUnbondRequest(s.shareAddr, s.actor, big.NewInt(n)))
		s.Require().NoError(err)
		if unbond.Shares.Sign() == 0 {
			continue
		}
		if ops.BigAdd(unbond.WithdrawEpoch, delay).Cmp(epoch) <= 0 {
			ready = big.NewInt(n)
			break
		}
		if pending == nil {
			pending, waiting = big.NewInt(n), unbond
		}
	}
	if ready == nil {
		if pending != nil {
			s.Require().ErrorIs(s.share.CallUnstakeClaimTokensNewPOL(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewUnstakeClaimRequest(s.shareAddr, pending)), ErrWithdrawalPending)
			s.T().Skipf("unbond %s unlocks at epoch %s, now %s", pending, ops.BigAdd(waiting.WithdrawEpoch, delay), epoch)
		}
		s.T().Skipf("no open unbond among %s nonces", last)
	}
	req := NewUnstakeClaimRequest(s.shareAddr, ready)
	s.Require().NoError(s.share.CallUnstakeClaimTokensNewPOL(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.share.UnstakeClaimTokensNewPOL(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unstakeClaimTokens_newPOL reverted")

	unstaked, err := ExtractDelegatorUnstakeWithID(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(unstaked, 1)
	s.Require().Zero(unstaked[0].Nonce.Cmp(ready))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(s.actor))
	s.Require().Zero(transfers[0].Value.Cmp(unstaked[0].Amount))
	cleared, err := s.share.Unbond(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewUnbondRequest(s.shareAddr, s.actor, ready))
	s.Require().NoError(err)
	s.Require().Zero(cleared.Shares.Sign())

	s.T().Logf("StakeManager Test09ClaimUnbond Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tclaimed unbond %s: %s POL wei at epoch %s", ready, unstaked[0].Amount, epoch)
}
