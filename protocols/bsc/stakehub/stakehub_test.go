package stakehub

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
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type StakeHubSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	StakeHubHex         string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	DelegateAmount      *big.Int
	RedelegateAmount    *big.Int
	SimulateAmount      *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	actor    *types.Address
	hubAddr  *types.Address
	src      *types.Address
	dst      *types.Address
	srcCred  *types.Address
	dstCred  *types.Address
	jailed   *types.Address
	startBNB *big.Int

	hub    *StakeHub
	credit *StakeCredit
}

func TestStakeHubSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.BSC.StakeHub == "" {
		t.Skip("testenv: no BSC StakeHub configured for this network")
	}

	suite.Run(t, &StakeHubSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		StakeHubHex:         c.Addresses.Protocol.BSC.StakeHub,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      3 * time.Minute,
		LimitBuffer:         200,
		DelegateAmount:      big.NewInt(2_200_000_000_000_000_000),
		RedelegateAmount:    big.NewInt(1_100_000_000_000_000_000),
		SimulateAmount:      big.NewInt(5_000_000_000_000_000_000),
	})
}

func (s *StakeHubSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.hub = NewStakeHub(s.client)
	s.credit = NewStakeCredit(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.hubAddr, err = types.NewAddressFromHex(s.StakeHubHex)
	s.Require().NoError(err)

	page, err := s.hub.Validators(s.ctx, nil, NewPageRequest(s.hubAddr, big.NewInt(0), big.NewInt(0)))
	s.Require().NoError(err)
	for i := range page.Operators {
		info, err := s.hub.ValidatorBasicInfo(s.ctx, nil, NewValidatorRequest(s.hubAddr, &page.Operators[i]))
		s.Require().NoError(err)
		if info.Jailed {
			if s.jailed == nil {
				s.jailed = &page.Operators[i]
			}
			continue
		}
		pooled, err := s.credit.TotalPooledBNB(s.ctx, nil, NewStakeCreditRequest(&page.Credits[i]))
		s.Require().NoError(err)
		if pooled.Sign() == 0 {
			continue
		}
		if s.src == nil {
			s.src, s.srcCred = &page.Operators[i], &page.Credits[i]
		} else if s.dst == nil {
			s.dst, s.dstCred = &page.Operators[i], &page.Credits[i]
		}
	}
	s.Require().NotNil(s.dst, "fewer than two unjailed validators with stake among %d", len(page.Operators))

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startBNB, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *StakeHubSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startBNB == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var balance string
	if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)); err != nil {
		s.T().Logf("StakeHub TearDownSuite: actor balance: %v", err)
		return
	}
	endBNB, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("StakeHub TearDownSuite: actor balance: %v", err)
		return
	}
	for _, credit := range []*types.Address{s.srcCred, s.dstCred} {
		shares, err := s.credit.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(credit, s.actor))
		if err != nil {
			s.T().Logf("StakeHub TearDownSuite: credit %s: %v", credit, err)
			return
		}
		pending, err := s.credit.PendingUnbondRequest(ctx, nil, NewDelegatorRequest(credit, s.actor))
		if err != nil {
			s.T().Logf("StakeHub TearDownSuite: credit %s: %v", credit, err)
			return
		}
		locked, err := s.credit.LockedBNBs(ctx, nil, NewLockedBNBsRequest(credit, s.actor, big.NewInt(0)))
		if err != nil {
			s.T().Logf("StakeHub TearDownSuite: credit %s: %v", credit, err)
			return
		}
		s.T().Logf("StakeHub TearDownSuite: credit %s shares %s, %s unbond requests locking %s wei", credit, shares, pending, locked)
	}
	s.T().Logf("StakeHub TearDownSuite: actor %s BNB %s -> %s (change %s wei)", s.actor, s.startBNB, endBNB, ops.BigSub(endBNB, s.startBNB))
}

func (s *StakeHubSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewStakeHubRequest(s.hubAddr)
	val := NewValidatorRequest(s.hubAddr, s.src)

	interval, err := s.hub.BreatheBlockInterval(s.ctx, opts, req)
	s.Require().NoError(err)
	dead, err := s.hub.DeadAddress(s.ctx, opts, req)
	s.Require().NoError(err)
	lock, err := s.hub.LockAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	feeBase, err := s.hub.RedelegateFeeRateBase(s.ctx, opts, req)
	s.Require().NoError(err)
	feeRate, err := s.hub.RedelegateFeeRate(s.ctx, opts, req)
	s.Require().NoError(err)
	minChange, err := s.hub.MinDelegationBNBChange(s.ctx, opts, req)
	s.Require().NoError(err)
	minSelf, err := s.hub.MinSelfDelegationBNB(s.ctx, opts, req)
	s.Require().NoError(err)
	unbond, err := s.hub.UnbondPeriod(s.ctx, opts, req)
	s.Require().NoError(err)
	maxElected, err := s.hub.MaxElectedValidators(s.ctx, opts, req)
	s.Require().NoError(err)
	jailedCount, err := s.hub.NumOfJailed(s.ctx, opts, req)
	s.Require().NoError(err)
	gasLimit, err := s.hub.TransferGasLimit(s.ctx, opts, req)
	s.Require().NoError(err)
	paused, err := s.hub.IsPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	protector, err := s.hub.Protector(s.ctx, opts, req)
	s.Require().NoError(err)
	blacklisted, err := s.hub.IsBlackListed(s.ctx, opts, NewBlackListRequest(s.hubAddr, s.actor))
	s.Require().NoError(err)
	page, err := s.hub.Validators(s.ctx, opts, NewPageRequest(s.hubAddr, big.NewInt(0), big.NewInt(0)))
	s.Require().NoError(err)
	election, err := s.hub.ValidatorElectionInfo(s.ctx, opts, NewPageRequest(s.hubAddr, big.NewInt(0), big.NewInt(0)))
	s.Require().NoError(err)
	past, err := s.hub.Validators(s.ctx, opts, NewPageRequest(s.hubAddr, page.Total, big.NewInt(1)))
	s.Require().NoError(err)

	info, err := s.hub.ValidatorBasicInfo(s.ctx, opts, val)
	s.Require().NoError(err)
	commission, err := s.hub.ValidatorCommission(s.ctx, opts, val)
	s.Require().NoError(err)
	description, err := s.hub.ValidatorDescription(s.ctx, opts, val)
	s.Require().NoError(err)
	consensus, err := s.hub.ValidatorConsensusAddress(s.ctx, opts, val)
	s.Require().NoError(err)
	vote, err := s.hub.ValidatorVoteAddress(s.ctx, opts, val)
	s.Require().NoError(err)
	creditAddr, err := s.hub.ValidatorCreditContract(s.ctx, opts, val)
	s.Require().NoError(err)
	agent, err := s.hub.ValidatorAgent(s.ctx, opts, val)
	s.Require().NoError(err)
	updated, err := s.hub.ValidatorUpdateTime(s.ctx, opts, val)
	s.Require().NoError(err)
	byConsensus, err := s.hub.ConsensusToOperator(s.ctx, opts, NewConsensusRequest(s.hubAddr, consensus))
	s.Require().NoError(err)
	byVote, err := s.hub.VoteToOperator(s.ctx, opts, NewVoteAddressRequest(s.hubAddr, vote))
	s.Require().NoError(err)
	nodes, err := s.hub.NodeIDs(s.ctx, opts, NewNodeIDsRequest(s.hubAddr, []*types.Address{s.src, s.dst}))
	s.Require().NoError(err)
	yesterday := new(big.Int).Sub(new(big.Int).Div(new(big.Int).SetUint64(latest.Timestamp), interval), big.NewInt(1))
	reward, err := s.hub.ValidatorRewardRecord(s.ctx, opts, NewValidatorRecordRequest(s.hubAddr, s.src, yesterday))
	s.Require().NoError(err)
	pooledRecord, err := s.hub.ValidatorTotalPooledBNBRecord(s.ctx, opts, NewValidatorRecordRequest(s.hubAddr, s.src, yesterday))
	s.Require().NoError(err)
	creditRecord, err := s.credit.RewardRecord(s.ctx, opts, NewRecordRequest(s.srcCred, yesterday))
	s.Require().NoError(err)

	s.Require().Equal("86400", interval.String())
	s.Require().True(dead.Equal(types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD")))
	s.Require().Equal("100000", feeBase.String())
	s.Require().Less(feeRate.Cmp(feeBase), 0)
	s.Require().Positive(minChange.Sign())
	s.Require().Greater(minSelf.Cmp(lock), 0)
	s.Require().Positive(unbond.Sign())
	s.Require().Positive(gasLimit.Sign())
	s.Require().False(paused)
	s.Require().False(protector.IsZero())
	s.Require().False(blacklisted)
	s.Require().Equal(uint64(len(page.Operators)), page.Total.Uint64())
	s.Require().Len(page.Credits, len(page.Operators))
	s.Require().Zero(page.Total.Cmp(election.Total))
	s.Require().Len(election.ConsensusAddresses, len(page.Operators))
	s.Require().Empty(past.Operators)
	s.Require().Zero(past.Total.Cmp(page.Total))
	s.Require().False(info.Jailed)
	s.Require().LessOrEqual(info.CreatedTime.Uint64(), latest.Timestamp)
	s.Require().LessOrEqual(commission.Rate, commission.MaxRate)
	s.Require().NotEmpty(description.Moniker)
	s.Require().True(creditAddr.Equal(s.srcCred))
	s.Require().True(byConsensus.Equal(s.src))
	s.Require().True(byVote.Equal(s.src))
	s.Require().LessOrEqual(updated.Uint64(), latest.Timestamp)
	s.Require().Len(nodes.ConsensusAddresses, 2)
	s.Require().True((&nodes.ConsensusAddresses[0]).Equal(consensus))
	s.Require().Zero(reward.Cmp(creditRecord))
	for i := range page.Operators {
		if (&page.Operators[i]).Equal(s.src) {
			pooled, err := s.credit.TotalPooledBNB(s.ctx, opts, NewStakeCreditRequest(s.srcCred))
			s.Require().NoError(err)
			s.Require().True((&election.ConsensusAddresses[i]).Equal(consensus))
			s.Require().Zero(election.VotingPowers[i].Cmp(pooled))
			s.Require().Equal(vote, election.VoteAddresses[i])
		}
	}

	s.T().Logf("StakeHub Test01ReadMethods Result at block %d", latest.Number)
	s.T().Logf("\tbreathe %ss, unbond %ss, min delegation change %s, min self-delegation %s, lock %s, redelegate fee %s/%s", interval, unbond, minChange, minSelf, lock, feeRate, feeBase)
	s.T().Logf("\t%s validators, %s jailed, max elected %s, paused %t, protector %s, claim gas limit %s", page.Total, jailedCount, maxElected, paused, protector, gasLimit)
	s.T().Logf("\tsource %s %q: credit %s, consensus %s, agent %s, commission %d/%d/%d, created %s, updated %s", s.src, description.Moniker, creditAddr, consensus, agent, commission.Rate, commission.MaxRate, commission.MaxChangeRate, info.CreatedTime, updated)
	s.T().Logf("\tday %s: reward %s over pooled %s, node IDs %d and %d, destination %s, jailed sample %v", yesterday, reward, pooledRecord, len(nodes.NodeIDs[0]), len(nodes.NodeIDs[1]), s.dst, s.jailed)
}

func (s *StakeHubSuite) Test02StakeCreditReads() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewStakeCreditRequest(s.srcCred)

	validator, err := s.credit.Validator(s.ctx, opts, req)
	s.Require().NoError(err)
	name, err := s.credit.Name(s.ctx, opts, erc20.NewNameRequest(s.srcCred))
	s.Require().NoError(err)
	symbol, err := s.credit.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.srcCred))
	s.Require().NoError(err)
	decimals, err := s.credit.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.srcCred))
	s.Require().NoError(err)
	supply, err := s.credit.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.srcCred))
	s.Require().NoError(err)
	pooled, err := s.credit.TotalPooledBNB(s.ctx, opts, req)
	s.Require().NoError(err)
	all, err := s.credit.PooledBNBByShares(s.ctx, opts, NewSharesRequest(s.srcCred, supply))
	s.Require().NoError(err)
	oneBNB := big.NewInt(1_000_000_000_000_000_000)
	shares, err := s.credit.SharesByPooledBNB(s.ctx, opts, NewPooledBNBRequest(s.srcCred, oneBNB))
	s.Require().NoError(err)
	back, err := s.credit.PooledBNBByShares(s.ctx, opts, NewSharesRequest(s.srcCred, shares))
	s.Require().NoError(err)
	selfPooled, err := s.credit.PooledBNB(s.ctx, opts, NewDelegatorRequest(s.srcCred, s.src))
	s.Require().NoError(err)
	pending, err := s.credit.PendingUnbondRequest(s.ctx, opts, NewDelegatorRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	claimable, err := s.credit.ClaimableUnbondRequest(s.ctx, opts, NewDelegatorRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	sequence, err := s.credit.UnbondSequence(s.ctx, opts, NewDelegatorRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	locked, err := s.credit.LockedBNBs(s.ctx, opts, NewLockedBNBsRequest(s.srcCred, s.actor, big.NewInt(0)))
	s.Require().NoError(err)

	s.Require().True(validator.Equal(s.src))
	s.Require().Equal(uint8(18), decimals)
	s.Require().Zero(all.Cmp(pooled))
	s.Require().GreaterOrEqual(pooled.Cmp(supply), 0)
	s.Require().LessOrEqual(back.Cmp(oneBNB), 0)
	s.Require().LessOrEqual(ops.BigSub(oneBNB, back).Cmp(big.NewInt(2)), 0)
	s.Require().LessOrEqual(claimable.Cmp(pending), 0)
	s.Require().GreaterOrEqual(sequence.Cmp(pending), 0)

	s.T().Logf("StakeHub Test02StakeCreditReads Result for %s %q (%s) at block %d", s.srcCred, name, symbol, latest.Number)
	s.T().Logf("\t%s shares over %s BNB, 1 BNB buys %s shares worth %s, operator self-pooled %s", supply, pooled, shares, back, selfPooled)
	s.T().Logf("\tactor unbond queue %s pending, %s claimable, sequence %s, locked %s", pending, claimable, sequence, locked)
}

func (s *StakeHubSuite) Test03CallsMapReverts() {
	rich := rpc.NewStateOverride().WithBalance(s.actor, s.SimulateAmount)
	from := bind.NewCallOptions().WithFrom(s.actor).WithStateOverride(rich)
	shares, err := s.credit.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.dstCred, s.actor))
	s.Require().NoError(err)
	pending, err := s.credit.PendingUnbondRequest(s.ctx, nil, NewDelegatorRequest(s.dstCred, s.actor))
	s.Require().NoError(err)

	small := s.hub.CallDelegate(s.ctx, from, NewDelegateRequest(s.hubAddr, s.src, big.NewInt(1), false))
	zero := s.hub.CallUndelegate(s.ctx, from, NewUndelegateRequest(s.hubAddr, s.src, big.NewInt(0)))
	same := s.hub.CallRedelegate(s.ctx, from, NewRedelegateRequest(s.hubAddr, s.src, s.src, big.NewInt(1), false))
	missing := s.hub.CallDelegate(s.ctx, from, NewDelegateRequest(s.hubAddr, s.actor, s.RedelegateAmount, false))
	over := s.hub.CallUndelegate(s.ctx, from, NewUndelegateRequest(s.hubAddr, s.dst, ops.BigAdd(shares, big.NewInt(1))))
	batch := s.hub.CallClaimBatch(s.ctx, from, NewClaimBatchRequest(s.hubAddr, []*types.Address{s.actor, s.src}, []*big.Int{big.NewInt(0), big.NewInt(0)}))
	_, bounds := s.credit.UnbondRequest(s.ctx, nil, NewUnbondRequestAtRequest(s.dstCred, s.actor, pending))
	_, transfer := s.credit.CallApprove(s.ctx, bind.NewCallOptions().WithFrom(s.actor), erc20.NewApproveRequest(s.srcCred, s.dst, big.NewInt(1)))

	s.Require().ErrorIs(small, ErrDelegationAmountTooSmall)
	s.Require().ErrorIs(zero, ErrZeroShares)
	s.Require().ErrorIs(same, ErrSameValidator)
	s.Require().ErrorIs(missing, ErrValidatorNotExisted)
	s.Require().ErrorIs(over, ErrInsufficientBalance)
	s.Require().ErrorIs(batch, ErrValidatorNotExisted)
	s.Require().ErrorIs(bounds, ErrIndexOutOfRange)
	s.Require().ErrorIs(MapRevertError(transfer), ErrNotTransferable)
	if pending.Sign() == 0 {
		none := s.hub.CallClaim(s.ctx, from, NewClaimRequest(s.hubAddr, s.dst, big.NewInt(0)))
		s.Require().ErrorIs(none, ErrNoUnbondRequest)
		s.T().Logf("\tclaim with an empty queue: %v", none)
	}
	if s.jailed != nil {
		jailed := s.hub.CallDelegate(s.ctx, from, NewDelegateRequest(s.hubAddr, s.jailed, s.RedelegateAmount, false))
		s.Require().ErrorIs(jailed, ErrValidatorJailed)
		s.T().Logf("\tdelegate to jailed %s: %v", s.jailed, jailed)
	}

	s.T().Logf("StakeHub Test03CallsMapReverts Result from %s", s.actor)
	s.T().Logf("\tdelegate 1 wei: %v", small)
	s.T().Logf("\tundelegate 0 shares: %v", zero)
	s.T().Logf("\tredelegate to the same validator: %v", same)
	s.T().Logf("\tdelegate to a non-validator: %v", missing)
	s.T().Logf("\tundelegate %s shares over the %s held: %v", ops.BigAdd(shares, big.NewInt(1)), shares, over)
	s.T().Logf("\tclaimBatch with a non-validator: %v", batch)
	s.T().Logf("\tunbondRequest at index %s: %v", pending, bounds)
	s.T().Logf("\tapprove shares: %v", transfer)
}

func (s *StakeHubSuite) Test04SimulateDelegateUndelegateClaim() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	unbond, err := s.hub.UnbondPeriod(s.ctx, bind.NewCallOptions().WithBlock(head), NewStakeHubRequest(s.hubAddr))
	s.Require().NoError(err)
	held, err := s.credit.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(head), erc20.NewBalanceOfRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	expected, err := s.credit.SharesByPooledBNB(s.ctx, bind.NewCallOptions().WithBlock(head), NewPooledBNBRequest(s.srcCred, s.SimulateAmount))
	s.Require().NoError(err)
	locked, err := s.credit.LockedBNBs(s.ctx, bind.NewCallOptions().WithBlock(head), NewLockedBNBsRequest(s.srcCred, s.actor, big.NewInt(0)))
	s.Require().NoError(err)

	delegate, err := EncodeDelegate(s.src, false)
	s.Require().NoError(err)
	undelegate, err := EncodeUndelegate(s.src, ops.BigAdd(held, expected))
	s.Require().NoError(err)
	claim, err := EncodeClaim(s.src, big.NewInt(0))
	s.Require().NoError(err)
	value, err := encoding.Hex.EncodeBig(s.SimulateAmount)
	s.Require().NoError(err)
	from := s.actor.String()
	hubHex := s.hubAddr.String()
	unlockAt := latest.Timestamp + 3 + unbond.Uint64() + 1
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(delegate)).WithTo(hubHex),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(undelegate)).WithTo(hubHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(latest.Timestamp + 3)).WithStateOverrides(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2)))),
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(claim)).WithTo(hubHex),
		).WithBlockOverrides(rpc.NewBlockOverrides().WithTime(unlockAt)),
	)
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 2)
	s.Require().True(blocks[0].Calls[0].Status, "delegate: %v", blocks[0].Calls[0].Error)
	s.Require().True(blocks[0].Calls[1].Status, "undelegate: %v", blocks[0].Calls[1].Error)
	s.Require().True(blocks[1].Calls[0].Status, "claim: %v", blocks[1].Calls[0].Error)

	delegated, err := ExtractDelegated(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(delegated, 1)
	s.Require().True(delegated[0].Operator.Equal(s.src))
	s.Require().True(delegated[0].Delegator.Equal(s.actor))
	s.Require().Zero(delegated[0].BNBAmount.Cmp(s.SimulateAmount))
	s.Require().Zero(delegated[0].Shares.Cmp(expected))
	undelegated, err := ExtractUndelegated(blocks[0].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(undelegated, 1)
	claimed, err := ExtractClaimed(blocks[1].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, 1)
	s.Require().Zero(claimed[0].BNBAmount.Cmp(ops.BigAdd(locked, undelegated[0].BNBAmount)))
	s.Require().LessOrEqual(ops.BigSub(s.SimulateAmount, undelegated[0].BNBAmount).Cmp(big.NewInt(2)), 0)

	s.T().Logf("StakeHub Test04SimulateDelegateUndelegateClaim Result from block %d", latest.Number)
	s.T().Logf("\tBlock %d: delegate %s wei -> %s shares gas %d, undelegate %s shares -> %s wei gas %d", blocks[0].Number, s.SimulateAmount, delegated[0].Shares, blocks[0].Calls[0].GasUsed, undelegated[0].Shares, undelegated[0].BNBAmount, blocks[0].Calls[1].GasUsed)
	s.T().Logf("\tBlock %d at +%ss: claim %s wei (%s already locked) gas %d", blocks[1].Number, unbond, claimed[0].BNBAmount, locked, blocks[1].Calls[0].GasUsed)
}

func (s *StakeHubSuite) Test05SimulateRedelegate() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	feeRate, err := s.hub.RedelegateFeeRate(s.ctx, opts, NewStakeHubRequest(s.hubAddr))
	s.Require().NoError(err)
	feeBase, err := s.hub.RedelegateFeeRateBase(s.ctx, opts, NewStakeHubRequest(s.hubAddr))
	s.Require().NoError(err)
	shares, err := s.credit.SharesByPooledBNB(s.ctx, opts, NewPooledBNBRequest(s.srcCred, s.SimulateAmount))
	s.Require().NoError(err)

	delegate, err := EncodeDelegate(s.src, false)
	s.Require().NoError(err)
	redelegate, err := EncodeRedelegate(s.src, s.dst, shares, true)
	s.Require().NoError(err)
	value, err := encoding.Hex.EncodeBig(s.SimulateAmount)
	s.Require().NoError(err)
	from := s.actor.String()
	payload := rpc.NewSimulateRequest(*rpc.NewSimulateBlock(
		*rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(delegate)).WithTo(s.hubAddr.String()),
		*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(redelegate)).WithTo(s.hubAddr.String()),
	).WithStateOverrides(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2)))))
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().True(blocks[0].Calls[0].Status, "delegate: %v", blocks[0].Calls[0].Error)
	s.Require().True(blocks[0].Calls[1].Status, "redelegate: %v", blocks[0].Calls[1].Error)

	redelegated, err := ExtractRedelegated(blocks[0].Calls[1].Logs)
	s.Require().NoError(err)
	s.Require().Len(redelegated, 1)
	s.Require().True(redelegated[0].Source.Equal(s.src))
	s.Require().True(redelegated[0].Destination.Equal(s.dst))
	s.Require().Zero(redelegated[0].OldShares.Cmp(shares))
	gross := ops.BigAdd(redelegated[0].BNBAmount, new(big.Int).Div(ops.BigMul(redelegated[0].BNBAmount, feeRate), ops.BigSub(feeBase, feeRate)))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(gross, s.SimulateAmount)).Cmp(big.NewInt(3)), 0, "gross %s, delegated %s", gross, s.SimulateAmount)

	s.T().Logf("StakeHub Test05SimulateRedelegate Result from block %d", latest.Number)
	s.T().Logf("\tredelegate %s shares %s -> %s: %s new shares worth %s wei after the %s/%s fee, gas %d", shares, s.src, s.dst, redelegated[0].NewShares, redelegated[0].BNBAmount, feeRate, feeBase, blocks[0].Calls[1].GasUsed)
}

func (s *StakeHubSuite) Test06Delegate() {
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	held, err := encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
	if held.Cmp(ops.BigAdd(s.DelegateAmount, big.NewInt(10_000_000_000_000_000))) < 0 {
		s.T().Skipf("actor %s holds %s wei, delegate needs %s plus gas", s.actor, held, s.DelegateAmount)
	}
	req := NewDelegateRequest(s.hubAddr, s.src, s.DelegateAmount, false)
	s.Require().NoError(s.hub.CallDelegate(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))
	expected, err := s.credit.SharesByPooledBNB(s.ctx, nil, NewPooledBNBRequest(s.srcCred, s.DelegateAmount))
	s.Require().NoError(err)

	signed, err := s.hub.Delegate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegate reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	sharesBefore, err := s.credit.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.credit.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	pooled, err := s.credit.PooledBNB(s.ctx, after, NewDelegatorRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	delegated, err := ExtractDelegated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(delegated, 1)
	s.Require().True(delegated[0].Delegator.Equal(s.actor))
	s.Require().Zero(delegated[0].BNBAmount.Cmp(s.DelegateAmount))
	s.Require().Zero(ops.BigSub(sharesAfter, sharesBefore).Cmp(delegated[0].Shares))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(delegated[0].Shares, expected)).Cmp(big.NewInt(1)), 0)

	s.T().Logf("StakeHub Test06Delegate Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tDelegated %s wei to %s for %s shares (quoted %s), shares %s -> %s worth %s wei", delegated[0].BNBAmount, s.src, delegated[0].Shares, expected, sharesBefore, sharesAfter, pooled)
}

func (s *StakeHubSuite) Test07Redelegate() {
	held, err := s.credit.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	shares, err := s.credit.SharesByPooledBNB(s.ctx, nil, NewPooledBNBRequest(s.srcCred, s.RedelegateAmount))
	s.Require().NoError(err)
	if held.Cmp(shares) < 0 {
		s.T().Skipf("actor holds %s shares at %s, redelegate needs %s", held, s.src, shares)
	}
	req := NewRedelegateRequest(s.hubAddr, s.src, s.dst, shares, false)
	s.Require().NoError(s.hub.CallRedelegate(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.hub.Redelegate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redelegate reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	srcAfter, err := s.credit.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.srcCred, s.actor))
	s.Require().NoError(err)
	dstBefore, err := s.credit.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.dstCred, s.actor))
	s.Require().NoError(err)
	dstAfter, err := s.credit.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.dstCred, s.actor))
	s.Require().NoError(err)
	redelegated, err := ExtractRedelegated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(redelegated, 1)
	s.Require().True(redelegated[0].Delegator.Equal(s.actor))
	s.Require().Zero(redelegated[0].OldShares.Cmp(shares))
	s.Require().Zero(ops.BigSub(held, srcAfter).Cmp(shares))
	s.Require().Zero(ops.BigSub(dstAfter, dstBefore).Cmp(redelegated[0].NewShares))

	s.T().Logf("StakeHub Test07Redelegate Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tMoved %s shares of %s to %s shares of %s worth %s wei, source shares %s -> %s", shares, s.src, redelegated[0].NewShares, s.dst, redelegated[0].BNBAmount, held, srcAfter)
}

func (s *StakeHubSuite) Test08UndelegateAll() {
	unbond, err := s.hub.UnbondPeriod(s.ctx, nil, NewStakeHubRequest(s.hubAddr))
	s.Require().NoError(err)
	undelegated := 0
	for _, pair := range [][2]*types.Address{{s.src, s.srcCred}, {s.dst, s.dstCred}} {
		shares, err := s.credit.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(pair[1], s.actor))
		s.Require().NoError(err)
		if shares.Sign() == 0 {
			continue
		}
		req := NewUndelegateRequest(s.hubAddr, pair[0], shares)
		s.Require().NoError(s.hub.CallUndelegate(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

		signed, err := s.hub.Undelegate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "undelegate reverted")
		after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

		var block core.Block
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
		events, err := ExtractUndelegated(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(events, 1)
		s.Require().Zero(events[0].Shares.Cmp(shares))
		pending, err := s.credit.PendingUnbondRequest(s.ctx, after, NewDelegatorRequest(pair[1], s.actor))
		s.Require().NoError(err)
		s.Require().Positive(pending.Sign())
		last, err := s.credit.UnbondRequest(s.ctx, after, NewUnbondRequestAtRequest(pair[1], s.actor, ops.BigSub(pending, big.NewInt(1))))
		s.Require().NoError(err)
		s.Require().Zero(last.Shares.Cmp(shares))
		s.Require().Zero(last.BNBAmount.Cmp(events[0].BNBAmount))
		s.Require().Equal(block.Timestamp+unbond.Uint64(), last.UnlockTime.Uint64())
		left, err := s.credit.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(pair[1], s.actor))
		s.Require().NoError(err)
		s.Require().Zero(left.Sign())
		undelegated++

		s.T().Logf("StakeHub Test08UndelegateAll Tx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		s.T().Logf("\tUndelegated %s shares of %s for %s wei, unlocking at %s, %s requests queued", shares, pair[0], events[0].BNBAmount, last.UnlockTime, pending)
	}
	if undelegated == 0 {
		s.T().Skip("actor holds no shares at the source or destination validator")
	}
}

func (s *StakeHubSuite) Test09ClaimUnlocked() {
	var operators []*types.Address
	var numbers []*big.Int
	var nextUnlock *big.Int
	for _, pair := range [][2]*types.Address{{s.src, s.srcCred}, {s.dst, s.dstCred}} {
		claimable, err := s.credit.ClaimableUnbondRequest(s.ctx, nil, NewDelegatorRequest(pair[1], s.actor))
		s.Require().NoError(err)
		if claimable.Sign() > 0 {
			operators = append(operators, pair[0])
			numbers = append(numbers, claimable)
			continue
		}
		pending, err := s.credit.PendingUnbondRequest(s.ctx, nil, NewDelegatorRequest(pair[1], s.actor))
		s.Require().NoError(err)
		if pending.Sign() > 0 {
			first, err := s.credit.UnbondRequest(s.ctx, nil, NewUnbondRequestAtRequest(pair[1], s.actor, big.NewInt(0)))
			s.Require().NoError(err)
			if nextUnlock == nil || first.UnlockTime.Cmp(nextUnlock) < 0 {
				nextUnlock = first.UnlockTime
			}
		}
	}
	if len(operators) == 0 {
		s.T().Skipf("no unlocked unbond request yet, the next unlocks at %v", nextUnlock)
	}
	req := NewClaimBatchRequest(s.hubAddr, operators, numbers)
	s.Require().NoError(s.hub.CallClaimBatch(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.hub.ClaimBatch(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimBatch reverted")
	claimed, err := ExtractClaimed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, len(operators))
	total := new(big.Int)
	for i := range claimed {
		s.Require().True((&claimed[i]).Delegator.Equal(s.actor))
		total.Add(total, (&claimed[i]).BNBAmount)
	}

	s.T().Logf("StakeHub Test09ClaimUnlocked Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tClaimed %s wei over %d operators %v with request numbers %v", total, len(claimed), operators, numbers)
}
