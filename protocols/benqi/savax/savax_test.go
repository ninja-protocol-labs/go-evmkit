package savax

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type StakedAvaxSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	SAVAXHex            string
	ImplementationHex   string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	SharesSlot          uint64
	SubmitAmount        *big.Int
	SimulateAmount      *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	actor     *types.Address
	savaxAddr *types.Address
	startAVAX *big.Int

	savax *StakedAvax
}

func TestStakedAvaxSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Benqi.SAVAX == "" {
		t.Skip("testenv: no Benqi sAVAX configured for this network")
	}

	suite.Run(t, &StakedAvaxSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		SAVAXHex:            c.Addresses.Protocol.Benqi.SAVAX,
		ImplementationHex:   "0x97F85201c422Fb5A4f229279B95FeB5057666c82",
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      2 * time.Minute,
		LimitBuffer:         200,
		SharesSlot:          203,
		SubmitAmount:        big.NewInt(200_000_000_000_000_000),
		SimulateAmount:      big.NewInt(5_000_000_000_000_000_000),
	})
}

func (s *StakedAvaxSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.savax = NewStakedAvax(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.savaxAddr, err = types.NewAddressFromHex(s.SAVAXHex)
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startAVAX, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *StakedAvaxSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.client == nil || s.startAVAX == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var balance string
	if err := s.client.Call(ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)); err != nil {
		s.T().Logf("StakedAvax TearDownSuite: actor balance: %v", err)
		return
	}
	endAVAX, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("StakedAvax TearDownSuite: actor balance: %v", err)
		return
	}
	shares, err := s.savax.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	if err != nil {
		s.T().Logf("StakedAvax TearDownSuite: sAVAX balance: %v", err)
		return
	}
	count, err := s.savax.UnlockRequestCount(ctx, nil, NewUserRequest(s.savaxAddr, s.actor))
	if err != nil {
		s.T().Logf("StakedAvax TearDownSuite: unlock requests: %v", err)
		return
	}
	s.T().Logf("StakedAvax TearDownSuite: actor %s sAVAX %s, %s unlock requests open", s.actor, shares, count)
	s.T().Logf("StakedAvax TearDownSuite: actor AVAX %s -> %s (change %s wei)", s.startAVAX, endAVAX, ops.BigSub(endAVAX, s.startAVAX))
}

func (s *StakedAvaxSuite) Test01ReadMethods() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	opts := bind.NewCallOptions().WithBlock(head)
	req := NewStakedAvaxRequest(s.savaxAddr)
	one := big.NewInt(1_000_000_000_000_000_000)

	name, err := s.savax.Name(s.ctx, opts, erc20.NewNameRequest(s.savaxAddr))
	s.Require().NoError(err)
	symbol, err := s.savax.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.savaxAddr))
	s.Require().NoError(err)
	decimals, err := s.savax.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.savaxAddr))
	s.Require().NoError(err)
	supply, err := s.savax.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.savaxAddr))
	s.Require().NoError(err)
	pooled, err := s.savax.TotalPooledAvax(s.ctx, opts, req)
	s.Require().NoError(err)
	shares, err := s.savax.TotalShares(s.ctx, opts, req)
	s.Require().NoError(err)
	capAvax, err := s.savax.TotalPooledAvaxCap(s.ctx, opts, req)
	s.Require().NoError(err)
	cooldown, err := s.savax.CooldownPeriod(s.ctx, opts, req)
	s.Require().NoError(err)
	mintingPaused, err := s.savax.MintingPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	paused, err := s.savax.IsPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	stakers, err := s.savax.StakerCount(s.ctx, opts, req)
	s.Require().NoError(err)
	rewardShare, err := s.savax.ProtocolRewardShare(s.ctx, opts, req)
	s.Require().NoError(err)
	recipient, err := s.savax.ProtocolRewardShareRecipient(s.ctx, opts, req)
	s.Require().NoError(err)
	requested, err := s.savax.TotalWithdrawalAvaxRequested(s.ctx, opts, req)
	s.Require().NoError(err)
	claimed, err := s.savax.TotalWithdrawalAvaxClaimed(s.ctx, opts, req)
	s.Require().NoError(err)
	outstanding, err := s.savax.OutstandingWithdrawalAvax(s.ctx, opts, req)
	s.Require().NoError(err)
	funded, err := s.savax.FundedWithdrawalAvax(s.ctx, opts, req)
	s.Require().NoError(err)
	withdrawable, err := s.savax.WithdrawableAvax(s.ctx, opts, req)
	s.Require().NoError(err)
	threshold, err := s.savax.LegacyExpiryThreshold(s.ctx, opts, req)
	s.Require().NoError(err)
	migration, err := s.savax.MigrationRate(s.ctx, opts, req)
	s.Require().NoError(err)
	rate, err := s.savax.PooledAvaxByShares(s.ctx, opts, NewSharesRequest(s.savaxAddr, one))
	s.Require().NoError(err)
	quote, err := s.savax.SharesByPooledAvax(s.ctx, opts, NewAvaxAmountRequest(s.savaxAddr, one))
	s.Require().NoError(err)
	held, err := s.savax.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	count, err := s.savax.UnlockRequestCount(s.ctx, opts, NewUserRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	var raw string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.savaxAddr.String(), head, &raw)))
	balance, err := encoding.Hex.DecodeBig(raw)
	s.Require().NoError(err)

	s.Require().Equal(uint8(18), decimals)
	s.Require().Zero(supply.Cmp(shares))
	s.Require().Zero(new(big.Int).Div(ops.BigMul(one, pooled), shares).Cmp(rate))
	s.Require().Zero(new(big.Int).Div(ops.BigMul(one, shares), pooled).Cmp(quote))
	s.Require().LessOrEqual(pooled.Cmp(capAvax), 0)
	s.Require().Positive(cooldown.Sign())
	s.Require().False(paused)
	s.Require().Zero(ops.BigSub(requested, claimed).Cmp(outstanding))
	s.Require().Zero(ops.BigAdd(claimed, ops.BigMin(balance, outstanding)).Cmp(funded))
	if balance.Cmp(outstanding) > 0 {
		s.Require().Zero(ops.BigSub(balance, outstanding).Cmp(withdrawable))
	} else {
		s.Require().Zero(withdrawable.Sign())
	}
	if count.Sign() > 0 {
		requests, err := s.savax.WithdrawalRequests(s.ctx, opts, NewWithdrawalRequestsRequest(s.savaxAddr, s.actor, big.NewInt(0), count))
		s.Require().NoError(err)
		s.Require().Len(requests, int(count.Int64()))
		first, err := s.savax.UnlockRequest(s.ctx, opts, NewUserIndexRequest(s.savaxAddr, s.actor, big.NewInt(0)))
		s.Require().NoError(err)
		s.Require().Zero(first.StartedAt.Cmp(requests[0].StartedAt))
		s.Require().Zero(first.ShareAmount.Cmp(requests[0].ShareAmount))
		for i := range requests {
			s.T().Logf("\tunlock %d: %s shares for %s wei from %s, queue end %s", i, requests[i].ShareAmount, requests[i].AvaxAmount, requests[i].StartedAt, requests[i].CumulativeEnd)
		}
	}

	s.T().Logf("StakedAvax Test01ReadMethods Result from block %d", latest.Number)
	s.T().Logf("\t%s (%s), %s shares over %s AVAX wei (cap %s), 1 sAVAX = %s wei, 1 AVAX = %s shares", name, symbol, shares, pooled, capAvax, rate, quote)
	s.T().Logf("\tcooldown %ss, minting paused %t, %s stakers, protocol cut %s to %s", cooldown, mintingPaused, stakers, rewardShare, recipient)
	s.T().Logf("\twithdrawals requested %s claimed %s outstanding %s funded to %s, balance %s withdrawable %s", requested, claimed, outstanding, funded, balance, withdrawable)
	s.T().Logf("\tlegacy expiry %s, migration rate %s, actor %s holds %s shares with %s unlock requests", threshold, migration, s.actor, held, count)
}

func (s *StakedAvaxSuite) Test02CallsMapReverts() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	stranger := bind.NewCallOptions().WithFrom(types.MustNewAddressFromHex(s.ImplementationHex)).WithBlock(head)

	tooLarge := s.savax.CallRequestUnlock(s.ctx, stranger, NewSharesRequest(s.savaxAddr, big.NewInt(1)))
	s.Require().ErrorIs(tooLarge, ErrUnlockAmountTooLarge)
	zeroUnlock := s.savax.CallRequestUnlock(s.ctx, stranger, NewSharesRequest(s.savaxAddr, big.NewInt(0)))
	s.Require().ErrorIs(zeroUnlock, ErrInvalidUnlockAmount)
	noIndex := s.savax.CallRedeem(s.ctx, stranger, NewRedeemRequest(s.savaxAddr, big.NewInt(0)))
	s.Require().ErrorIs(noIndex, ErrInvalidUnlockIndex)
	noOverdue := s.savax.CallRedeemOverdueShares(s.ctx, stranger, NewRedeemRequest(s.savaxAddr, big.NewInt(0)))
	s.Require().ErrorIs(noOverdue, ErrInvalidUnlockIndex)
	_, zeroDeposit := s.savax.CallSubmit(s.ctx, stranger, NewSubmitRequest(s.savaxAddr, big.NewInt(0)))
	s.Require().ErrorIs(zeroDeposit, ErrZeroDeposit)
	_, badRange := s.savax.WithdrawalRequests(s.ctx, bind.NewCallOptions().WithBlock(head), NewWithdrawalRequestsRequest(s.savaxAddr, s.savaxAddr, big.NewInt(1), big.NewInt(0)))
	s.Require().ErrorIs(badRange, ErrInvalidWithdrawalRange)
	s.Require().NoError(s.savax.CallRedeemAll(s.ctx, stranger, NewStakedAvaxRequest(s.savaxAddr)))

	s.T().Logf("StakedAvax Test02CallsMapReverts Result from block %d", latest.Number)
	s.T().Logf("\trequestUnlock 1 share held by none: %v", tooLarge)
	s.T().Logf("\trequestUnlock 0 shares: %v", zeroUnlock)
	s.T().Logf("\tredeem index 0 with no requests: %v", noIndex)
	s.T().Logf("\tredeemOverdueShares index 0 with no requests: %v", noOverdue)
	s.T().Logf("\tsubmit 0 AVAX: %v", zeroDeposit)
	s.T().Logf("\tgetWithdrawalRequests from 1 to 0: %v", badRange)
}

func (s *StakedAvaxSuite) Test03SimulateSubmitAndUnlock() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	head := encoding.Hex.EncodeUint64(latest.Number)
	quote, err := s.savax.SharesByPooledAvax(s.ctx, bind.NewCallOptions().WithBlock(head), NewAvaxAmountRequest(s.savaxAddr, s.SimulateAmount))
	s.Require().NoError(err)
	funded := rpc.NewStateOverride().WithBalance(s.actor, ops.BigMul(s.SimulateAmount, big.NewInt(2)))

	minted, err := s.savax.CallSubmit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(head).WithStateOverride(funded), NewSubmitRequest(s.savaxAddr, s.SimulateAmount))
	s.Require().NoError(err)
	s.Require().Zero(minted.Cmp(quote))
	sharesSlot := core.Keccak256(slices.Concat(make([]byte, 12), s.actor.Bytes(), new(big.Int).SetUint64(s.SharesSlot).FillBytes(make([]byte, 32)))).Array()
	holding := rpc.NewStateOverride().WithStateDiff(s.savaxAddr, sharesSlot, [32]byte(quote.FillBytes(make([]byte, 32))))
	held := bind.NewCallOptions().WithBlock(head).WithStateOverride(holding)
	balance, err := s.savax.BalanceOf(s.ctx, held, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(quote))
	s.Require().NoError(s.savax.CallRequestUnlock(s.ctx, held.Clone().WithFrom(s.actor), NewSharesRequest(s.savaxAddr, quote)))
	tooLarge := s.savax.CallRequestUnlock(s.ctx, held.Clone().WithFrom(s.actor), NewSharesRequest(s.savaxAddr, ops.BigAdd(quote, big.NewInt(1))))
	s.Require().ErrorIs(tooLarge, ErrUnlockAmountTooLarge)
	worth, err := s.savax.PooledAvaxByShares(s.ctx, held, NewSharesRequest(s.savaxAddr, quote))
	s.Require().NoError(err)
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(worth, s.SimulateAmount)).Cmp(big.NewInt(2)), 0)

	s.T().Logf("StakedAvax Test03SimulateSubmitAndUnlock Result from block %d", latest.Number)
	s.T().Logf("\tsubmit %s wei with the balance overridden: %s shares (quoted %s)", s.SimulateAmount, minted, quote)
	s.T().Logf("\trequestUnlock %s shares with shares[actor] overridden at slot %d: ok, worth %s wei; one share more: %v", quote, s.SharesSlot, worth, tooLarge)
}

func (s *StakedAvaxSuite) Test04Submit() {
	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	held, err := encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
	if held.Cmp(ops.BigAdd(s.SubmitAmount, big.NewInt(20_000_000_000_000_000))) < 0 {
		s.T().Skipf("actor %s holds %s wei, submit needs %s plus gas", s.actor, held, s.SubmitAmount)
	}
	req := NewSubmitRequest(s.savaxAddr, s.SubmitAmount)
	quoted, err := s.savax.CallSubmit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.savax.Submit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "submit reverted")
	before := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	sharesBefore, err := s.savax.BalanceOf(s.ctx, before, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.savax.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	worth, err := s.savax.PooledAvaxByShares(s.ctx, after, NewSharesRequest(s.savaxAddr, sharesAfter))
	s.Require().NoError(err)
	submitted, err := ExtractSubmitted(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(submitted, 1)
	s.Require().True(submitted[0].User.Equal(s.actor))
	s.Require().Zero(submitted[0].AvaxAmount.Cmp(s.SubmitAmount))
	s.Require().Zero(ops.BigSub(sharesAfter, sharesBefore).Cmp(submitted[0].ShareAmount))
	s.Require().LessOrEqual(new(big.Int).Abs(ops.BigSub(submitted[0].ShareAmount, quoted)).Cmp(big.NewInt(1)), 0)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.IsZero())
	s.Require().Zero(transfers[0].Value.Cmp(submitted[0].ShareAmount))

	s.T().Logf("StakedAvax Test04Submit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tsubmitted %s wei for %s shares (quoted %s), shares %s -> %s worth %s wei", s.SubmitAmount, submitted[0].ShareAmount, quoted, sharesBefore, sharesAfter, worth)
}

func (s *StakedAvaxSuite) Test05RequestUnlock() {
	held, err := s.savax.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	if held.Sign() == 0 {
		s.T().Skipf("actor %s holds no sAVAX to unlock", s.actor)
	}
	count, err := s.savax.UnlockRequestCount(s.ctx, nil, NewUserRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	req := NewSharesRequest(s.savaxAddr, held)
	s.Require().NoError(s.savax.CallRequestUnlock(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.savax.RequestUnlock(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestUnlock reverted")
	after := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	next, err := s.savax.UnlockRequestCount(s.ctx, after, NewUserRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	requests, err := s.savax.WithdrawalRequests(s.ctx, after, NewWithdrawalRequestsRequest(s.savaxAddr, s.actor, count, next))
	s.Require().NoError(err)
	cooldown, err := s.savax.CooldownPeriod(s.ctx, after, NewStakedAvaxRequest(s.savaxAddr))
	s.Require().NoError(err)
	remaining, err := s.savax.BalanceOf(s.ctx, after, erc20.NewBalanceOfRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	queued, err := ExtractWithdrawalRequested(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(queued, 1)
	unlocked, err := ExtractUnlockRequested(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(unlocked, 1)
	s.Require().Zero(next.Cmp(ops.BigAdd(count, big.NewInt(1))))
	s.Require().Len(requests, 1)
	s.Require().Zero(requests[0].ShareAmount.Cmp(held))
	s.Require().Zero(requests[0].AvaxAmount.Cmp(queued[0].AvaxAmount))
	s.Require().Zero(requests[0].CumulativeEnd.Cmp(queued[0].CumulativeEnd))
	s.Require().Zero(unlocked[0].ShareAmount.Cmp(held))
	s.Require().Zero(remaining.Sign())

	s.T().Logf("StakedAvax Test05RequestUnlock Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tunlock %s: %s shares for %s wei, queue end %s, redeemable from %s", count, held, queued[0].AvaxAmount, queued[0].CumulativeEnd, ops.BigAdd(queued[0].StartedAt, cooldown))
}

func (s *StakedAvaxSuite) Test06Redeem() {
	var latest core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("latest", rpc.BlockTagLatest, false, &latest)))
	opts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(latest.Number))
	count, err := s.savax.UnlockRequestCount(s.ctx, opts, NewUserRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	if count.Sign() == 0 {
		s.T().Skipf("actor %s has no unlock request", s.actor)
	}
	requests, err := s.savax.WithdrawalRequests(s.ctx, opts, NewWithdrawalRequestsRequest(s.savaxAddr, s.actor, big.NewInt(0), count))
	s.Require().NoError(err)
	cooldown, err := s.savax.CooldownPeriod(s.ctx, opts, NewStakedAvaxRequest(s.savaxAddr))
	s.Require().NoError(err)
	funded, err := s.savax.FundedWithdrawalAvax(s.ctx, opts, NewStakedAvaxRequest(s.savaxAddr))
	s.Require().NoError(err)
	now := new(big.Int).SetUint64(latest.Timestamp)
	ready := -1
	for i := range requests {
		if ops.BigAdd(requests[i].StartedAt, cooldown).Cmp(now) <= 0 && requests[i].CumulativeEnd.Cmp(funded) <= 0 {
			ready = i
			break
		}
	}
	if ready < 0 {
		cooling := s.savax.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewRedeemRequest(s.savaxAddr, big.NewInt(0)))
		if ops.BigAdd(requests[0].StartedAt, cooldown).Cmp(now) > 0 {
			s.Require().ErrorIs(cooling, ErrNotRedeemable)
		}
		s.T().Skipf("unlock 0 redeemable from %s (now %s), queue end %s funded to %s: %v", ops.BigAdd(requests[0].StartedAt, cooldown), now, requests[0].CumulativeEnd, funded, cooling)
	}
	req := NewRedeemRequest(s.savaxAddr, big.NewInt(int64(ready)))
	s.Require().NoError(s.savax.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))

	signed, err := s.savax.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")

	redeemed, err := ExtractWithdrawalRedeemed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(redeemed, 1)
	s.Require().True(redeemed[0].User.Equal(s.actor))
	s.Require().Zero(redeemed[0].AvaxAmount.Cmp(requests[ready].AvaxAmount))
	s.Require().Zero(redeemed[0].CumulativeEnd.Cmp(requests[ready].CumulativeEnd))
	left, err := s.savax.UnlockRequestCount(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewUserRequest(s.savaxAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Cmp(ops.BigSub(count, big.NewInt(1))))

	s.T().Logf("StakedAvax Test06Redeem Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, limit %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, signed.Gas(), ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tredeemed unlock %d: %s wei, queue end %s, %s requests left", ready, redeemed[0].AvaxAmount, redeemed[0].CumulativeEnd, left)
}
