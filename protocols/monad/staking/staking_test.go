package staking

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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type StakingSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	StakingHex          string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	DelegateAmount      *big.Int
	SimulateAmount      *big.Int
	WithdrawIDScan      uint8

	ctx    context.Context
	cancel context.CancelFunc

	client      rpc.Client
	key         *types.PrivateKey
	actor       *types.Address
	stakingAddr *types.Address
	validatorID uint64
	startMON    *big.Int

	staking *Staking
}

func TestStakingSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Monad.Staking == "" {
		t.Skip("testenv: no Monad staking precompile configured for this network")
	}

	suite.Run(t, &StakingSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		StakingHex:          c.Addresses.Protocol.Monad.Staking,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      2 * time.Minute,
		LimitBuffer:         110,
		DelegateAmount:      big.NewInt(1_000_000_000_000_000_000),
		SimulateAmount:      big.NewInt(5_000_000_000_000_000_000),
		WithdrawIDScan:      8,
	})
}

func (s *StakingSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.staking = NewStaking(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.stakingAddr, err = types.NewAddressFromHex(s.StakingHex)
	s.Require().NoError(err)

	delegations, err := s.staking.Delegations(s.ctx, nil, NewDelegationsRequest(s.stakingAddr, s.actor, 0))
	s.Require().NoError(err)
	if len(delegations.ValidatorIDs) > 0 {
		s.validatorID = delegations.ValidatorIDs[0]
	} else {
		set, err := s.staking.ConsensusValidatorSet(s.ctx, nil, NewValidatorSetRequest(s.stakingAddr, 0))
		s.Require().NoError(err)
		s.Require().NotEmpty(set.ValidatorIDs)
		s.validatorID = set.ValidatorIDs[0]
	}

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startMON, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *StakingSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startMON == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var balance string
	if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)); err != nil {
		s.T().Logf("Staking TearDownSuite: actor balance: %v", err)
		return
	}
	endMON, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("Staking TearDownSuite: actor balance: %v", err)
		return
	}
	position, err := s.staking.Delegator(ctx, nil, NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	if err != nil {
		s.T().Logf("Staking TearDownSuite: delegator: %v", err)
		return
	}
	s.T().Logf("Staking TearDownSuite: actor %s with validator %d: stake %s, pending %s at %d and %s at %d, unclaimed %s", s.actor, s.validatorID, position.Stake, position.DeltaStake, position.DeltaEpoch, position.NextDeltaStake, position.NextDeltaEpoch, position.UnclaimedRewards)
	s.T().Logf("Staking TearDownSuite: actor MON %s -> %s (change %s wei)", s.startMON, endMON, ops.BigSub(endMON, s.startMON))
}

func (s *StakingSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	req := NewStakingRequest(s.stakingAddr)

	epoch, err := s.staking.Epoch(s.ctx, opts, req)
	s.Require().NoError(err)
	proposer, err := s.staking.ProposerValidatorID(s.ctx, opts, req)
	s.Require().NoError(err)
	consensus, err := s.staking.ConsensusValidatorSet(s.ctx, opts, NewValidatorSetRequest(s.stakingAddr, 0))
	s.Require().NoError(err)
	ids := consensus.ValidatorIDs
	for next := consensus; !next.IsDone; {
		next, err = s.staking.ConsensusValidatorSet(s.ctx, opts, NewValidatorSetRequest(s.stakingAddr, next.NextIndex))
		s.Require().NoError(err)
		ids = append(ids, next.ValidatorIDs...)
	}
	snapshot, err := s.staking.SnapshotValidatorSet(s.ctx, opts, NewValidatorSetRequest(s.stakingAddr, 0))
	s.Require().NoError(err)
	execution, err := s.staking.ExecutionValidatorSet(s.ctx, opts, NewValidatorSetRequest(s.stakingAddr, 0))
	s.Require().NoError(err)
	validator, err := s.staking.Validator(s.ctx, opts, NewValidatorRequest(s.stakingAddr, s.validatorID))
	s.Require().NoError(err)
	unknown, err := s.staking.Validator(s.ctx, opts, NewValidatorRequest(s.stakingAddr, 1<<40))
	s.Require().NoError(err)
	delegators, err := s.staking.Delegators(s.ctx, opts, NewDelegatorsRequest(s.stakingAddr, s.validatorID, types.ZeroAddress()))
	s.Require().NoError(err)
	first, err := s.staking.Delegator(s.ctx, opts, NewDelegatorRequest(s.stakingAddr, s.validatorID, delegators.Delegators[0]))
	s.Require().NoError(err)
	position, err := s.staking.Delegator(s.ctx, opts, NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	s.Require().NoError(err)
	delegations, err := s.staking.Delegations(s.ctx, opts, NewDelegationsRequest(s.stakingAddr, s.actor, 0))
	s.Require().NoError(err)

	s.Require().Positive(epoch.Epoch)
	s.Require().NotEmpty(consensus.ValidatorIDs)
	s.Require().Contains(ids, proposer)
	s.Require().NotEmpty(snapshot.ValidatorIDs)
	s.Require().NotEmpty(execution.ValidatorIDs)
	s.Require().False(validator.AuthAddress.IsZero())
	s.Require().Positive(validator.Stake.Sign())
	s.Require().LessOrEqual(validator.Commission.Cmp(big.NewInt(1_000_000_000_000_000_000)), 0)
	s.Require().Len(validator.SecpPubkey, 33)
	s.Require().Len(validator.BlsPubkey, 48)
	s.Require().True(unknown.AuthAddress.IsZero())
	s.Require().Zero(unknown.Stake.Sign())
	s.Require().NotEmpty(delegators.Delegators)
	s.Require().LessOrEqual(first.Stake.Cmp(validator.Stake), 0)
	if delegations.IsDone && len(delegations.ValidatorIDs) == 0 {
		s.Require().Zero(position.Stake.Sign())
	}
	for id := range s.WithdrawIDScan {
		withdrawal, err := s.staking.Withdrawal(s.ctx, opts, NewWithdrawalIDRequest(s.stakingAddr, s.validatorID, s.actor, id))
		s.Require().NoError(err)
		if withdrawal.Amount.Sign() > 0 {
			s.T().Logf("\twithdrawal %d: %s wei after epoch %d", id, withdrawal.Amount, withdrawal.WithdrawEpoch)
		}
	}

	s.T().Logf("Staking Test01ReadMethods Result from block %d", latest.Number)
	s.T().Logf("\tepoch %d (delay period %t), proposer %d", epoch.Epoch, epoch.InEpochDelayPeriod, proposer)
	s.T().Logf("\tconsensus %d validators over pages of %d, snapshot %d, execution %d (done %t, next %d)", len(ids), len(consensus.ValidatorIDs), len(snapshot.ValidatorIDs), len(execution.ValidatorIDs), execution.IsDone, execution.NextIndex)
	s.T().Logf("\tvalidator %d: auth %s flags %d stake %s consensus %s snapshot %s commission %s unclaimed %s", s.validatorID, validator.AuthAddress, validator.Flags, validator.Stake, validator.ConsensusStake, validator.SnapshotStake, validator.Commission, validator.UnclaimedRewards)
	s.T().Logf("\t%d delegators on the first page (done %t), %s stakes %s", len(delegators.Delegators), delegators.IsDone, delegators.Delegators[0], first.Stake)
	s.T().Logf("\tactor %s: %d delegations %v, stake %s, pending %s at %d and %s at %d, unclaimed %s", s.actor, len(delegations.ValidatorIDs), delegations.ValidatorIDs, position.Stake, position.DeltaStake, position.DeltaEpoch, position.NextDeltaStake, position.NextDeltaEpoch, position.UnclaimedRewards)
}

func (s *StakingSuite) Test02CallsMapReverts() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	stranger := bind.NewCallOptions().WithFrom(s.stakingAddr).WithBlock(encoding.Hex.EncodeUint64(latest.Number)).WithStateOverride(rpc.NewStateOverride().WithBalance(s.stakingAddr, s.SimulateAmount))

	short := s.staking.CallUndelegate(s.ctx, stranger, NewUndelegateRequest(s.stakingAddr, s.validatorID, big.NewInt(1), 0))
	s.Require().ErrorIs(short, ErrInsufficientStake)
	missing := s.staking.CallWithdraw(s.ctx, stranger, NewWithdrawRequest(s.stakingAddr, s.validatorID, 0))
	s.Require().ErrorIs(missing, ErrUnknownWithdrawalID)
	dust := s.staking.CallDelegate(s.ctx, stranger, NewDelegateRequest(s.stakingAddr, s.validatorID, big.NewInt(1)))
	s.Require().ErrorIs(dust, ErrDelegationTooSmall)
	s.Require().NoError(s.staking.CallClaimRewards(s.ctx, stranger, NewValidatorRequest(s.stakingAddr, s.validatorID)))
	s.Require().NoError(s.staking.CallCompound(s.ctx, stranger, NewValidatorRequest(s.stakingAddr, s.validatorID)))

	s.T().Logf("Staking Test02CallsMapReverts Result from block %d", latest.Number)
	s.T().Logf("\tundelegate 1 wei with no stake: %v", short)
	s.T().Logf("\twithdraw an unused slot: %v", missing)
	s.T().Logf("\tdelegate 1 wei: %v", dust)
	s.T().Logf("\tclaimRewards and compound with nothing to claim: ok")
}

func (s *StakingSuite) Test03SimulateDelegate() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	epoch, err := s.staking.Epoch(s.ctx, bind.NewCallOptions().WithBlock(head), NewStakingRequest(s.stakingAddr))
	s.Require().NoError(err)
	before, err := s.staking.Delegator(s.ctx, bind.NewCallOptions().WithBlock(head), NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	s.Require().NoError(err)
	value, err := encoding.Hex.EncodeBig(s.SimulateAmount)
	s.Require().NoError(err)
	delegate, err := EncodeDelegate(s.validatorID)
	s.Require().NoError(err)
	read, err := EncodeDelegator(s.validatorID, s.actor)
	s.Require().NoError(err)
	from := s.actor.String()
	to := s.stakingAddr.String()
	payload := rpc.NewSimulateRequest(
		*rpc.NewSimulateBlock(
			*rpc.NewCallArgs(from, value, encoding.Hex.EncodePrefixed(delegate)).WithTo(to),
			*rpc.NewCallArgs(from, "", encoding.Hex.EncodePrefixed(read)).WithTo(to),
		).WithStateOverrides(rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2)))),
	)
	var blocks []rpc.SimulatedBlock
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHSimulateV1("simulate", payload, head, &blocks)))
	s.Require().Len(blocks, 1)
	s.Require().True(blocks[0].Calls[0].Status, "delegate: %v", blocks[0].Calls[0].Error)
	s.Require().True(blocks[0].Calls[1].Status, "getDelegator: %v", blocks[0].Calls[1].Error)

	delegated, err := ExtractDelegate(blocks[0].Calls[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(delegated, 1)
	s.Require().True(delegated[0].Delegator.Equal(s.actor))
	s.Require().Equal(s.validatorID, delegated[0].ValidatorID)
	s.Require().Zero(delegated[0].Amount.Cmp(s.SimulateAmount))
	s.Require().Greater(delegated[0].ActivationEpoch, epoch.Epoch)
	after, err := DecodeDelegator(blocks[0].Calls[1].ReturnData)
	s.Require().NoError(err)
	s.Require().Zero(after.Stake.Cmp(before.Stake))
	s.Require().Zero(ops.BigSub(ops.BigAdd(after.DeltaStake, after.NextDeltaStake), ops.BigAdd(before.DeltaStake, before.NextDeltaStake)).Cmp(s.SimulateAmount))

	s.T().Logf("Staking Test03SimulateDelegate Result from block %d (epoch %d, delay period %t)", latest.Number, epoch.Epoch, epoch.InEpochDelayPeriod)
	s.T().Logf("\tdelegate %s wei to validator %d: active from epoch %d, gas %d", s.SimulateAmount, s.validatorID, delegated[0].ActivationEpoch, blocks[0].Calls[0].GasUsed)
	s.T().Logf("\tpending stake %s at %d and %s at %d, active %s", after.DeltaStake, after.DeltaEpoch, after.NextDeltaStake, after.NextDeltaEpoch, after.Stake)
}

func (s *StakingSuite) Test04Delegate() {
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	held, err := encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
	if held.Cmp(ops.BigAdd(s.DelegateAmount, big.NewInt(100_000_000_000_000_000))) < 0 {
		s.T().Skipf("actor %s holds %s wei, delegate needs %s plus gas", s.actor, held, s.DelegateAmount)
	}
	req := NewDelegateRequest(s.stakingAddr, s.validatorID, s.DelegateAmount)
	s.Require().NoError(s.staking.CallDelegate(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.staking.Delegate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegate reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	delegated, err := ExtractDelegate(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(delegated, 1)
	s.Require().True(delegated[0].Delegator.Equal(s.actor))
	s.Require().Equal(s.validatorID, delegated[0].ValidatorID)
	s.Require().Zero(delegated[0].Amount.Cmp(s.DelegateAmount))
	epoch, err := s.staking.Epoch(s.ctx, after, NewStakingRequest(s.stakingAddr))
	s.Require().NoError(err)
	s.Require().Greater(delegated[0].ActivationEpoch, epoch.Epoch)
	position, err := s.staking.Delegator(s.ctx, after, NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	s.Require().NoError(err)
	delegations, err := s.staking.Delegations(s.ctx, after, NewDelegationsRequest(s.stakingAddr, s.actor, 0))
	s.Require().NoError(err)
	s.Require().Contains(delegations.ValidatorIDs, s.validatorID)

	s.T().Logf("Staking Test04Delegate Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tdelegated %s wei to validator %d in epoch %d, active from %d; stake %s, pending %s at %d and %s at %d", s.DelegateAmount, s.validatorID, epoch.Epoch, delegated[0].ActivationEpoch, position.Stake, position.DeltaStake, position.DeltaEpoch, position.NextDeltaStake, position.NextDeltaEpoch)
}

func (s *StakingSuite) Test05ClaimRewards() {
	position, err := s.staking.Delegator(s.ctx, nil, NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	s.Require().NoError(err)
	if position.UnclaimedRewards.Sign() == 0 {
		s.T().Skipf("actor %s has no unclaimed rewards with validator %d (stake %s)", s.actor, s.validatorID, position.Stake)
	}
	req := NewValidatorRequest(s.stakingAddr, s.validatorID)
	s.Require().NoError(s.staking.CallClaimRewards(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.staking.ClaimRewards(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimRewards reverted")

	claimed, err := ExtractClaimRewards(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, 1)
	s.Require().True(claimed[0].Delegator.Equal(s.actor))
	s.Require().GreaterOrEqual(claimed[0].Amount.Cmp(position.UnclaimedRewards), 0)
	left, err := s.staking.Delegator(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.UnclaimedRewards.Sign())

	s.T().Logf("Staking Test05ClaimRewards Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tclaimed %s wei from validator %d in epoch %d (read %s before)", claimed[0].Amount, s.validatorID, claimed[0].Epoch, position.UnclaimedRewards)
}

func (s *StakingSuite) Test06Undelegate() {
	position, err := s.staking.Delegator(s.ctx, nil, NewDelegatorRequest(s.stakingAddr, s.validatorID, s.actor))
	s.Require().NoError(err)
	if position.Stake.Sign() == 0 {
		s.T().Skipf("actor %s has no active stake with validator %d yet, pending %s at %d and %s at %d", s.actor, s.validatorID, position.DeltaStake, position.DeltaEpoch, position.NextDeltaStake, position.NextDeltaEpoch)
	}
	free := -1
	for id := range s.WithdrawIDScan {
		withdrawal, err := s.staking.Withdrawal(s.ctx, nil, NewWithdrawalIDRequest(s.stakingAddr, s.validatorID, s.actor, id))
		s.Require().NoError(err)
		if withdrawal.Amount.Sign() == 0 {
			free = int(id)
			break
		}
	}
	s.Require().GreaterOrEqual(free, 0, "withdrawal slots 0 through %d are in use", s.WithdrawIDScan-1)
	req := NewUndelegateRequest(s.stakingAddr, s.validatorID, position.Stake, uint8(free))
	s.Require().NoError(s.staking.CallUndelegate(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.staking.Undelegate(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "undelegate reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	undelegated, err := ExtractUndelegate(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(undelegated, 1)
	s.Require().Equal(uint8(free), undelegated[0].WithdrawID)
	s.Require().Zero(undelegated[0].Amount.Cmp(position.Stake))
	withdrawal, err := s.staking.Withdrawal(s.ctx, after, NewWithdrawalIDRequest(s.stakingAddr, s.validatorID, s.actor, uint8(free)))
	s.Require().NoError(err)
	s.Require().Zero(withdrawal.Amount.Cmp(position.Stake))
	epoch, err := s.staking.Epoch(s.ctx, after, NewStakingRequest(s.stakingAddr))
	s.Require().NoError(err)
	s.Require().Greater(withdrawal.WithdrawEpoch, epoch.Epoch-1)
	reused := s.staking.CallUndelegate(s.ctx, after.Clone().WithFrom(s.actor), NewUndelegateRequest(s.stakingAddr, s.validatorID, big.NewInt(0), uint8(free)))

	s.T().Logf("Staking Test06Undelegate Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tundelegated %s wei from validator %d into slot %d in epoch %d, withdrawable after epoch %d", withdrawal.Amount, s.validatorID, free, epoch.Epoch, withdrawal.WithdrawEpoch)
	s.T().Logf("\tslot %d again: %v", free, reused)
}

func (s *StakingSuite) Test07Withdraw() {
	epoch, err := s.staking.Epoch(s.ctx, nil, NewStakingRequest(s.stakingAddr))
	s.Require().NoError(err)
	ready := -1
	var pending *Withdrawal
	for id := range s.WithdrawIDScan {
		withdrawal, err := s.staking.Withdrawal(s.ctx, nil, NewWithdrawalIDRequest(s.stakingAddr, s.validatorID, s.actor, id))
		s.Require().NoError(err)
		if withdrawal.Amount.Sign() == 0 {
			continue
		}
		if withdrawal.WithdrawEpoch < epoch.Epoch {
			ready = int(id)
			pending = withdrawal
			break
		}
		early := s.staking.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewWithdrawRequest(s.stakingAddr, s.validatorID, id))
		s.Require().ErrorIs(early, ErrWithdrawalNotReady)
		s.T().Logf("\tslot %d: %s wei after epoch %d (now %d): %v", id, withdrawal.Amount, withdrawal.WithdrawEpoch, epoch.Epoch, early)
	}
	if ready < 0 {
		s.T().Skipf("no withdrawal of actor %s with validator %d is past its epoch (now %d)", s.actor, s.validatorID, epoch.Epoch)
	}
	req := NewWithdrawRequest(s.stakingAddr, s.validatorID, uint8(ready))
	s.Require().NoError(s.staking.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.staking.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")

	withdrawn, err := ExtractWithdraw(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawn, 1)
	s.Require().Equal(uint8(ready), withdrawn[0].WithdrawID)
	s.Require().Zero(withdrawn[0].Amount.Cmp(pending.Amount))
	slot, err := s.staking.Withdrawal(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewWithdrawalIDRequest(s.stakingAddr, s.validatorID, s.actor, uint8(ready)))
	s.Require().NoError(err)
	s.Require().Zero(slot.Amount.Sign())

	s.T().Logf("Staking Test07Withdraw Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\twithdrew %s wei from slot %d of validator %d in epoch %d", withdrawn[0].Amount, ready, s.validatorID, withdrawn[0].Epoch)
}
