package lido

import (
	"context"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type WithdrawalQueueSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	StETHHex            string
	WstETHHex           string
	QueueHex            string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	RequestAmount       *big.Int
	PermitAmount        *big.Int
	WrapAmount          *big.Int
	ScanWindow          int64

	ctx    context.Context
	cancel context.CancelFunc

	client rpc.Client
	key    *types.PrivateKey
	actor  *types.Address
	steth  *types.Address
	wsteth *types.Address
	queue  *types.Address

	l *Lido
	w *WstETH
	q *WithdrawalQueue
}

func TestWithdrawalQueueSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Lido.WithdrawalQueue == "" {
		t.Skip("testenv: no Lido WithdrawalQueue configured for this network")
	}

	suite.Run(t, &WithdrawalQueueSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		StETHHex:            c.Addresses.Protocol.Lido.StETH,
		WstETHHex:           c.Addresses.Protocol.Lido.WstETH,
		QueueHex:            c.Addresses.Protocol.Lido.WithdrawalQueue,
		ChainID:             c.Constant.ChainID,
		Timeout:             15 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		RequestAmount:       big.NewInt(100_000_000_000_000),
		PermitAmount:        big.NewInt(50_000_000_000_000),
		WrapAmount:          big.NewInt(200_000_000_000_000),
		ScanWindow:          400,
	})
}

func (s *WithdrawalQueueSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.l = NewLido(s.client)
	s.w = NewWstETH(s.client)
	s.q = NewWithdrawalQueue(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())

	s.steth, err = types.NewAddressFromHex(s.StETHHex)
	s.Require().NoError(err)
	s.wsteth, err = types.NewAddressFromHex(s.WstETHHex)
	s.Require().NoError(err)
	s.queue, err = types.NewAddressFromHex(s.QueueHex)
	s.Require().NoError(err)
}

func (s *WithdrawalQueueSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *WithdrawalQueueSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	req := NewWithdrawalQueueRequest(s.queue)
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	stETH, err := s.q.StETH(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(stETH.Equal(s.steth))
	wstETH, err := s.q.WstETH(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(wstETH.Equal(s.wsteth))
	wrapped, err := s.w.StETH(s.ctx, opts, NewWstETHRequest(s.wsteth))
	s.Require().NoError(err)
	s.Require().True(wrapped.Equal(s.steth))
	version, err := s.q.GetContractVersion(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal("1", version.String())
	minAmount, err := s.q.MinStETHWithdrawalAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal("100", minAmount.String())
	maxAmount, err := s.q.MaxStETHWithdrawalAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal("1000000000000000000000", maxAmount.String())
	name, err := s.q.Name(s.ctx, opts, erc721.NewNameRequest(s.queue))
	s.Require().NoError(err)
	symbol, err := s.q.Symbol(s.ctx, opts, erc721.NewSymbolRequest(s.queue))
	s.Require().NoError(err)
	s.Require().Equal("unstETH", symbol)

	paused, err := s.q.IsPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().False(paused)
	bunker, err := s.q.IsBunkerModeActive(s.ctx, opts, req)
	s.Require().NoError(err)
	since, err := s.q.BunkerModeSinceTimestamp(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal(bunker, since.Cmp(maxUint256) != 0)

	last, err := s.q.GetLastRequestID(s.ctx, opts, req)
	s.Require().NoError(err)
	finalized, err := s.q.GetLastFinalizedRequestID(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().LessOrEqual(finalized.Cmp(last), 0)
	s.Require().Positive(finalized.Sign())
	pending, err := s.q.UnfinalizedRequestNumber(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(last, finalized).Cmp(pending))
	unfinalized, err := s.q.UnfinalizedStETH(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal(pending.Sign() > 0, unfinalized.Sign() > 0)
	checkpoint, err := s.q.GetLastCheckpointIndex(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(checkpoint.Sign())
	locked, err := s.q.GetLockedEtherAmount(s.ctx, opts, req)
	s.Require().NoError(err)

	statuses, err := s.q.GetWithdrawalStatus(s.ctx, opts, NewWithdrawalStatusRequest(s.queue, []*big.Int{finalized, last}))
	s.Require().NoError(err)
	s.Require().True(statuses[0].IsFinalized)
	s.Require().Equal(last.Cmp(finalized) == 0, statuses[1].IsFinalized)
	s.Require().Positive(statuses[0].AmountOfStETH.Sign())
	s.Require().Positive(statuses[0].AmountOfShares.Sign())
	s.Require().False(statuses[0].Owner.IsZero())
	s.Require().LessOrEqual(statuses[0].Timestamp.Cmp(statuses[1].Timestamp), 0)

	hints, err := s.q.FindCheckpointHints(s.ctx, opts, NewFindCheckpointHintsRequest(s.queue, []*big.Int{finalized, last}, big.NewInt(1), checkpoint))
	s.Require().NoError(err)
	s.Require().Positive(hints[0].Sign())
	s.Require().LessOrEqual(hints[0].Cmp(checkpoint), 0)
	s.Require().Equal(last.Cmp(finalized) == 0, hints[1].Sign() > 0)
	claimable, err := s.q.GetClaimableEther(s.ctx, opts, NewClaimableEtherRequest(s.queue, []*big.Int{finalized, last}, []*big.Int{hints[0], hints[0]}))
	s.Require().NoError(err)
	if statuses[0].IsClaimed {
		s.Require().Zero(claimable[0].Sign())
	}
	if !statuses[0].IsClaimed {
		s.Require().Positive(claimable[0].Sign())
		s.Require().LessOrEqual(claimable[0].Cmp(statuses[0].AmountOfStETH), 0)
		s.Require().LessOrEqual(claimable[0].Cmp(locked), 0)
	}
	if last.Cmp(finalized) != 0 {
		s.Require().Zero(claimable[1].Sign())
	}

	owned, err := s.q.GetWithdrawalRequests(s.ctx, opts, NewWithdrawalRequestsRequest(s.queue, s.actor))
	s.Require().NoError(err)
	nfts, err := s.q.BalanceOf(s.ctx, opts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)
	s.Require().Equal(int64(len(owned)), nfts.Int64())

	s.T().Logf("WithdrawalQueue %s Test01ReadMethods Result at block %s", s.queue, head)
	s.T().Logf("\tNFT %q (%s), version %s, STETH %s, WSTETH %s, request bounds %s..%s wei", name, symbol, version, stETH, wstETH, minAmount, maxAmount)
	s.T().Logf("\tPaused %t, bunker %t (since %s)", paused, bunker, since)
	s.T().Logf("\tRequests: last %s, last finalized %s, %s pending holding %s stETH wei, %s ETH wei locked, last checkpoint %s", last, finalized, pending, unfinalized, locked, checkpoint)
	s.T().Logf("\tRequest %s: %s stETH / %s shares by %s at %s, claimed %t, hint %s, claimable %s", finalized, statuses[0].AmountOfStETH, statuses[0].AmountOfShares, statuses[0].Owner, statuses[0].Timestamp, statuses[0].IsClaimed, hints[0], claimable[0])
	s.T().Logf("\tRequest %s: finalized %t, hint %s, claimable %s", last, statuses[1].IsFinalized, hints[1], claimable[1])
	s.T().Logf("\tActor %s owns %d unclaimed requests %v (balanceOf %s)", s.actor, len(owned), owned, nfts)
}

func (s *WithdrawalQueueSuite) Test02RequestBelowMinimumReverts() {
	signed, err := s.q.RequestWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsRequest(s.queue, []*big.Int{big.NewInt(99)}, s.actor))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrRequestAmountTooSmall)

	s.T().Logf("WithdrawalQueue %s Test02RequestBelowMinimumReverts Result", s.queue)
	s.T().Logf("\tError: %v", err)
}

func (s *WithdrawalQueueSuite) Test03RequestAboveMaximumReverts() {
	tooLarge := new(big.Int).Mul(big.NewInt(1_000_000_000_000_000_000), big.NewInt(1000))
	tooLarge.Add(tooLarge, big.NewInt(1))

	signed, err := s.q.RequestWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsRequest(s.queue, []*big.Int{tooLarge}, s.actor))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrRequestAmountTooLarge)

	s.T().Logf("WithdrawalQueue %s Test03RequestAboveMaximumReverts Result", s.queue)
	s.T().Logf("\tAmount %s: the bound is checked before transferFrom, so no allowance is needed", tooLarge)
	s.T().Logf("\tError: %v", err)
}

func (s *WithdrawalQueueSuite) Test04RequestWithoutAllowanceReverts() {
	allowance, err := s.l.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.steth, s.actor, s.queue))
	s.Require().NoError(err)
	amount := new(big.Int).Add(allowance, big.NewInt(100))

	signed, err := s.q.RequestWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsRequest(s.queue, []*big.Int{amount}, s.actor))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)

	s.T().Logf("WithdrawalQueue %s Test04RequestWithoutAllowanceReverts Result", s.queue)
	s.T().Logf("\tstETH allowance to the queue %s, request %s", allowance, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *WithdrawalQueueSuite) Test05EmptyAmountsRejectedOffline() {
	err := NewRequestWithdrawalsRequest(s.queue, []*big.Int{}, s.actor).Validate()
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)
	signed, sendErr := s.q.RequestWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsRequest(s.queue, nil, s.actor))
	s.Require().Nil(signed)
	s.Require().ErrorIs(sendErr, bind.ErrInvalidRequest)

	calldata, err := EncodeRequestWithdrawals([]*big.Int{}, s.actor)
	s.Require().NoError(err)
	data, err := bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.actor), s.queue, calldata)
	s.Require().NoError(err)
	ids, err := DecodeRequestWithdrawals(data)
	s.Require().NoError(err)
	s.Require().Empty(ids)

	s.T().Logf("WithdrawalQueue %s Test05EmptyAmountsRejectedOffline Result", s.queue)
	s.T().Logf("\tThe contract accepts an empty batch and returns %d ids, so Validate rejects it before any RPC", len(ids))
	s.T().Logf("\tError: %v", sendErr)
}

func (s *WithdrawalQueueSuite) Test06ClaimUnfinalizedReverts() {
	req := NewWithdrawalQueueRequest(s.queue)
	last, err := s.q.GetLastRequestID(s.ctx, nil, req)
	s.Require().NoError(err)
	finalized, err := s.q.GetLastFinalizedRequestID(s.ctx, nil, req)
	s.Require().NoError(err)
	if last.Cmp(finalized) == 0 {
		s.T().Skipf("every request up to %s is finalized", last)
	}

	signed, err := s.q.ClaimWithdrawal(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimWithdrawalRequest(s.queue, last))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrRequestNotFoundOrNotFinalized)

	s.T().Logf("WithdrawalQueue %s Test06ClaimUnfinalizedReverts Result", s.queue)
	s.T().Logf("\tRequest %s, last finalized %s", last, finalized)
	s.T().Logf("\tError: %v", err)
}

func (s *WithdrawalQueueSuite) Test07ClaimOthersRequestReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	finalized, err := s.q.GetLastFinalizedRequestID(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	checkpoint, err := s.q.GetLastCheckpointIndex(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	ids := make([]*big.Int, 0, s.ScanWindow)
	for id := new(big.Int).Sub(finalized, big.NewInt(s.ScanWindow-1)); id.Cmp(finalized) <= 0; id = new(big.Int).Add(id, big.NewInt(1)) {
		ids = append(ids, id)
	}
	statuses, err := s.q.GetWithdrawalStatus(s.ctx, opts, NewWithdrawalStatusRequest(s.queue, ids))
	s.Require().NoError(err)
	var target *big.Int
	var owner *types.Address
	for i := len(ids) - 1; i >= 0 && target == nil; i-- {
		if !statuses[i].IsClaimed && !statuses[i].Owner.Equal(s.actor) {
			target, owner = ids[i], statuses[i].Owner
		}
	}
	if target == nil {
		s.T().Skipf("no unclaimed finalized request among the last %d", s.ScanWindow)
	}
	hints, err := s.q.FindCheckpointHints(s.ctx, opts, NewFindCheckpointHintsRequest(s.queue, []*big.Int{target}, big.NewInt(1), checkpoint))
	s.Require().NoError(err)

	signed, err := s.q.ClaimWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimWithdrawalsRequest(s.queue, []*big.Int{target}, hints))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrNotOwner)

	s.T().Logf("WithdrawalQueue %s Test07ClaimOthersRequestReverts Result", s.queue)
	s.T().Logf("\tRequest %s owned by %s, finalized and unclaimed, hint %s", target, owner, hints[0])
	s.T().Logf("\tError: %v", err)
}

func (s *WithdrawalQueueSuite) Test08ClaimableWithWrongHintReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	finalized, err := s.q.GetLastFinalizedRequestID(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	checkpoint, err := s.q.GetLastCheckpointIndex(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	ids := make([]*big.Int, 0, s.ScanWindow)
	for id := new(big.Int).Sub(finalized, big.NewInt(s.ScanWindow-1)); id.Cmp(finalized) <= 0; id = new(big.Int).Add(id, big.NewInt(1)) {
		ids = append(ids, id)
	}
	statuses, err := s.q.GetWithdrawalStatus(s.ctx, opts, NewWithdrawalStatusRequest(s.queue, ids))
	s.Require().NoError(err)
	var target *big.Int
	for i := len(ids) - 1; i >= 0 && target == nil; i-- {
		if !statuses[i].IsClaimed {
			target = ids[i]
		}
	}
	if target == nil {
		s.T().Skipf("no unclaimed finalized request among the last %d", s.ScanWindow)
	}
	hints, err := s.q.FindCheckpointHints(s.ctx, opts, NewFindCheckpointHintsRequest(s.queue, []*big.Int{target}, big.NewInt(1), checkpoint))
	s.Require().NoError(err)
	wrong := new(big.Int).Sub(hints[0], big.NewInt(1))
	if hints[0].Cmp(checkpoint) < 0 {
		wrong = new(big.Int).Add(hints[0], big.NewInt(1))
	}

	good, err := s.q.GetClaimableEther(s.ctx, opts, NewClaimableEtherRequest(s.queue, []*big.Int{target}, hints))
	s.Require().NoError(err)
	s.Require().Positive(good[0].Sign())
	values, err := s.q.GetClaimableEther(s.ctx, opts, NewClaimableEtherRequest(s.queue, []*big.Int{target}, []*big.Int{wrong}))
	s.Require().Nil(values)
	s.Require().ErrorIs(err, ErrInvalidHint)
	zero, zeroErr := s.q.GetClaimableEther(s.ctx, opts, NewClaimableEtherRequest(s.queue, []*big.Int{target}, []*big.Int{big.NewInt(0)}))
	s.Require().Nil(zero)
	s.Require().ErrorIs(zeroErr, ErrInvalidHint)

	s.T().Logf("WithdrawalQueue %s Test08ClaimableWithWrongHintReverts Result", s.queue)
	s.T().Logf("\tRequest %s: hint %s gives %s wei, hint %s and hint 0 revert (last checkpoint %s)", target, hints[0], good[0], wrong, checkpoint)
	s.T().Logf("\tError: %v", err)
	s.T().Logf("\tError: %v", zeroErr)
}

func (s *WithdrawalQueueSuite) Test09ClaimClaimedRequestReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	finalized, err := s.q.GetLastFinalizedRequestID(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	checkpoint, err := s.q.GetLastCheckpointIndex(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	ids := make([]*big.Int, 0, s.ScanWindow)
	for id := new(big.Int).Sub(finalized, big.NewInt(s.ScanWindow-1)); id.Cmp(finalized) <= 0; id = new(big.Int).Add(id, big.NewInt(1)) {
		ids = append(ids, id)
	}
	statuses, err := s.q.GetWithdrawalStatus(s.ctx, opts, NewWithdrawalStatusRequest(s.queue, ids))
	s.Require().NoError(err)
	var target *big.Int
	for i := len(ids) - 1; i >= 0 && target == nil; i-- {
		if statuses[i].IsClaimed {
			target = ids[i]
		}
	}
	if target == nil {
		s.T().Skipf("no claimed request among the last %d finalized", s.ScanWindow)
	}
	hints, err := s.q.FindCheckpointHints(s.ctx, opts, NewFindCheckpointHintsRequest(s.queue, []*big.Int{target}, big.NewInt(1), checkpoint))
	s.Require().NoError(err)
	claimable, err := s.q.GetClaimableEther(s.ctx, opts, NewClaimableEtherRequest(s.queue, []*big.Int{target}, hints))
	s.Require().NoError(err)
	s.Require().Zero(claimable[0].Sign())

	signed, err := s.q.ClaimWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimWithdrawalsRequest(s.queue, []*big.Int{target}, hints))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrRequestAlreadyClaimed)
	owner, ownerErr := s.q.OwnerOf(s.ctx, opts, erc721.NewOwnerOfRequest(s.queue, target))
	s.Require().Nil(owner)
	s.Require().ErrorIs(MapRevertError(ownerErr), ErrRequestAlreadyClaimed)

	s.T().Logf("WithdrawalQueue %s Test09ClaimClaimedRequestReverts Result", s.queue)
	s.T().Logf("\tRequest %s is claimed: claimable %s, its NFT is burned", target, claimable[0])
	s.T().Logf("\tError: %v", err)
	s.T().Logf("\tOwnerOf error: %v", MapRevertError(ownerErr))
}

func (s *WithdrawalQueueSuite) Test10StatusOfUnknownRequestReverts() {
	last, err := s.q.GetLastRequestID(s.ctx, nil, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	unknown := new(big.Int).Add(last, big.NewInt(1_000_000))

	statuses, err := s.q.GetWithdrawalStatus(s.ctx, nil, NewWithdrawalStatusRequest(s.queue, []*big.Int{unknown}))
	s.Require().Nil(statuses)
	s.Require().ErrorIs(err, ErrInvalidRequestID)
	zero, zeroErr := s.q.GetWithdrawalStatus(s.ctx, nil, NewWithdrawalStatusRequest(s.queue, []*big.Int{big.NewInt(0)}))
	s.Require().Nil(zero)
	s.Require().ErrorIs(zeroErr, ErrInvalidRequestID)

	s.T().Logf("WithdrawalQueue %s Test10StatusOfUnknownRequestReverts Result", s.queue)
	s.T().Logf("\tRequests %s and 0, last %s", unknown, last)
	s.T().Logf("\tError: %v", err)
}

func (s *WithdrawalQueueSuite) Test11ApproveAndRequestWithdrawals() {
	signed, err := s.l.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.steth, s.queue, s.RequestAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve transaction reverted")
	approveGas := receipt.GasUsed

	signed, err = s.q.RequestWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsRequest(s.queue, []*big.Int{s.RequestAmount}, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestWithdrawals transaction reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	afterBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(afterBlock)
	req := NewWithdrawalQueueRequest(s.queue)

	preview, err := s.q.CallRequestWithdrawals(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewRequestWithdrawalsRequest(s.queue, []*big.Int{s.RequestAmount}, s.actor))
	s.Require().NoError(err)
	lastBefore, err := s.q.GetLastRequestID(s.ctx, beforeOpts, req)
	s.Require().NoError(err)
	lastAfter, err := s.q.GetLastRequestID(s.ctx, afterOpts, req)
	s.Require().NoError(err)
	sharesQuote, err := s.l.GetSharesByPooledEth(s.ctx, beforeOpts, NewPooledEthRequest(s.steth, s.RequestAmount))
	s.Require().NoError(err)
	stBefore, err := s.l.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	stAfter, err := s.l.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	sharesBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	allowanceAfter, err := s.l.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.steth, s.actor, s.queue))
	s.Require().NoError(err)
	nftsBefore, err := s.q.BalanceOf(s.ctx, beforeOpts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)
	nftsAfter, err := s.q.BalanceOf(s.ctx, afterOpts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)
	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", afterBlock, false, &block)))

	requested, err := ExtractWithdrawalRequested(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	s.Require().True(requested[0].Contract.Equal(s.queue))
	s.Require().True(requested[0].Requestor.Equal(s.actor))
	s.Require().True(requested[0].Owner.Equal(s.actor))
	s.Require().Zero(requested[0].AmountOfStETH.Cmp(s.RequestAmount))
	id := requested[0].RequestID
	s.Require().Positive(id.Cmp(lastBefore))
	s.Require().LessOrEqual(id.Cmp(lastAfter), 0)
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(requested[0].AmountOfShares, sharesQuote)).Int64(), int64(1))
	s.Require().Len(preview, 1)
	s.Require().Zero(preview[0].Cmp(new(big.Int).Add(lastBefore, big.NewInt(1))))
	minted, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().True(minted[0].Contract.Equal(s.queue))
	s.Require().True(minted[0].From.IsZero())
	s.Require().True(minted[0].To.Equal(s.actor))
	s.Require().Zero(minted[0].TokenId.Cmp(id))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.steth))
	s.Require().True(transfers[0].From.Equal(s.actor))
	s.Require().True(transfers[0].To.Equal(s.queue))
	s.Require().Zero(transfers[0].Value.Cmp(s.RequestAmount))
	moved, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moved, 1)
	s.Require().Zero(moved[0].SharesValue.Cmp(requested[0].AmountOfShares))

	statuses, err := s.q.GetWithdrawalStatus(s.ctx, afterOpts, NewWithdrawalStatusRequest(s.queue, []*big.Int{id}))
	s.Require().NoError(err)
	s.Require().Zero(statuses[0].AmountOfStETH.Cmp(s.RequestAmount))
	s.Require().Zero(statuses[0].AmountOfShares.Cmp(requested[0].AmountOfShares))
	s.Require().True(statuses[0].Owner.Equal(s.actor))
	s.Require().Equal(block.Timestamp, statuses[0].Timestamp.Uint64())
	s.Require().False(statuses[0].IsFinalized)
	s.Require().False(statuses[0].IsClaimed)
	owner, err := s.q.OwnerOf(s.ctx, afterOpts, erc721.NewOwnerOfRequest(s.queue, id))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.actor))
	owned, err := s.q.GetWithdrawalRequests(s.ctx, afterOpts, NewWithdrawalRequestsRequest(s.queue, s.actor))
	s.Require().NoError(err)
	s.Require().True(slices.ContainsFunc(owned, func(v *big.Int) bool { return v.Cmp(id) == 0 }))
	hints, err := s.q.FindCheckpointHints(s.ctx, afterOpts, NewFindCheckpointHintsRequest(s.queue, []*big.Int{id}, big.NewInt(1), big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().Zero(hints[0].Sign())

	s.Require().Zero(new(big.Int).Sub(sharesBefore, sharesAfter).Cmp(requested[0].AmountOfShares))
	stDelta := new(big.Int).Sub(stBefore, stAfter)
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(stDelta, s.RequestAmount)).Int64(), int64(1))
	s.Require().Zero(allowanceAfter.Sign())
	s.Require().Zero(new(big.Int).Sub(nftsAfter, nftsBefore).Cmp(big.NewInt(1)))

	s.T().Logf("WithdrawalQueue %s Test11ApproveAndRequestWithdrawals Result", s.queue)
	s.T().Logf("\tApprove gas used %d, request tx %s (block %d, gas used %d)", approveGas, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tRequest %s (preview %s at block-1, last id %s -> %s): %s stETH wei as %s shares (quote %s at block-1; the share rate can move by 1 through rounding)", id, preview[0], lastBefore, lastAfter, requested[0].AmountOfStETH, requested[0].AmountOfShares, sharesQuote)
	s.T().Logf("\tStatus: owner %s, timestamp %s = block timestamp, finalized %t, claimed %t, hint %s", statuses[0].Owner, statuses[0].Timestamp, statuses[0].IsFinalized, statuses[0].IsClaimed, hints[0])
	s.T().Logf("\tActor stETH %s -> %s (delta %s: two balance floors move it by up to 1), shares %s -> %s, unstETH %s -> %s, allowance left %s", stBefore, stAfter, stDelta, sharesBefore, sharesAfter, nftsBefore, nftsAfter, allowanceAfter)
}

func (s *WithdrawalQueueSuite) Test12RequestWithdrawalsWithPermit() {
	domain, err := s.l.EIP712Domain(s.ctx, nil, NewLidoRequest(s.steth))
	s.Require().NoError(err)
	nonce, err := s.l.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.steth, s.actor))
	s.Require().NoError(err)
	total := new(big.Int).Mul(s.PermitAmount, big.NewInt(2))
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.queue, total, nonce, deadline).Sign(domain, s.key)
	s.Require().NoError(err)
	zero := types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	amounts := []*big.Int{s.PermitAmount, s.PermitAmount}

	signed, err := s.q.RequestWithdrawalsWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsWithPermitRequest(s.queue, amounts, zero, NewPermitInput(total, deadline, sig)))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestWithdrawalsWithPermit transaction reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	afterBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(afterBlock)

	lastBefore, err := s.q.GetLastRequestID(s.ctx, beforeOpts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	nonceAfter, err := s.l.Nonces(s.ctx, afterOpts, erc2612.NewNoncesRequest(s.steth, s.actor))
	s.Require().NoError(err)
	allowanceAfter, err := s.l.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.steth, s.actor, s.queue))
	s.Require().NoError(err)
	sharesBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	nftsBefore, err := s.q.BalanceOf(s.ctx, beforeOpts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)
	nftsAfter, err := s.q.BalanceOf(s.ctx, afterOpts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)

	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().NotEmpty(approvals)
	s.Require().True(approvals[0].Contract.Equal(s.steth))
	s.Require().True(approvals[0].Owner.Equal(s.actor))
	s.Require().True(approvals[0].Spender.Equal(s.queue))
	s.Require().Zero(approvals[0].Value.Cmp(total))
	requested, err := ExtractWithdrawalRequested(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 2)
	minted, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 2)
	moved, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moved, 2)
	ids := []*big.Int{requested[0].RequestID, requested[1].RequestID}
	s.Require().Positive(ids[0].Cmp(lastBefore))
	s.Require().Zero(new(big.Int).Sub(ids[1], ids[0]).Cmp(big.NewInt(1)))
	totalShares := new(big.Int)
	for i := range requested {
		s.Require().True((&requested[i]).Requestor.Equal(s.actor))
		s.Require().True((&requested[i]).Owner.Equal(s.actor))
		s.Require().Zero((&requested[i]).AmountOfStETH.Cmp(s.PermitAmount))
		s.Require().Zero((&moved[i]).SharesValue.Cmp((&requested[i]).AmountOfShares))
		s.Require().True((&minted[i]).From.IsZero())
		s.Require().True((&minted[i]).To.Equal(s.actor))
		s.Require().Zero((&minted[i]).TokenId.Cmp(ids[i]))
		totalShares.Add(totalShares, (&requested[i]).AmountOfShares)
	}

	statuses, err := s.q.GetWithdrawalStatus(s.ctx, afterOpts, NewWithdrawalStatusRequest(s.queue, ids))
	s.Require().NoError(err)
	for i := range statuses {
		s.Require().Zero((&statuses[i]).AmountOfStETH.Cmp(s.PermitAmount))
		s.Require().Zero((&statuses[i]).AmountOfShares.Cmp((&requested[i]).AmountOfShares))
		s.Require().True((&statuses[i]).Owner.Equal(s.actor))
		s.Require().False((&statuses[i]).IsFinalized)
	}
	s.Require().Zero(new(big.Int).Sub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	s.Require().Zero(allowanceAfter.Sign())
	s.Require().Zero(new(big.Int).Sub(sharesBefore, sharesAfter).Cmp(totalShares))
	s.Require().Zero(new(big.Int).Sub(nftsAfter, nftsBefore).Cmp(big.NewInt(2)))

	s.T().Logf("WithdrawalQueue %s Test12RequestWithdrawalsWithPermit Result", s.queue)
	s.T().Logf("\tTx: %s (block %d, gas used %d), owner passed as zero so the sender owns the requests", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tPermit %s stETH wei to the queue, nonce %s -> %s, allowance left %s", total, nonce, nonceAfter, allowanceAfter)
	s.T().Logf("\tRequests %s and %s: %s and %s shares, actor shares %s -> %s, unstETH %s -> %s", ids[0], ids[1], requested[0].AmountOfShares, requested[1].AmountOfShares, sharesBefore, sharesAfter, nftsBefore, nftsAfter)
}

func (s *WithdrawalQueueSuite) Test13WrapAndRequestWithdrawalsWstETH() {
	wrapTotal := new(big.Int).Mul(s.WrapAmount, big.NewInt(2))
	signed, err := s.l.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.steth, s.wsteth, wrapTotal))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "stETH approve transaction reverted")
	gasUsed := receipt.GasUsed

	signed, err = s.w.Wrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewWrapRequest(s.wsteth, wrapTotal))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wrap transaction reverted")
	gasUsed += receipt.GasUsed
	wrapped, err := s.w.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	amount := new(big.Int).Rsh(wrapped, 1)

	signed, err = s.w.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.wsteth, s.queue, amount))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wstETH approve transaction reverted")
	gasUsed += receipt.GasUsed

	signed, err = s.q.RequestWithdrawalsWstETH(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsRequest(s.queue, []*big.Int{amount}, s.actor))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestWithdrawalsWstETH transaction reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	afterBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(afterBlock)

	preview, err := s.q.CallRequestWithdrawalsWstETH(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewRequestWithdrawalsRequest(s.queue, []*big.Int{amount}, s.actor))
	s.Require().NoError(err)
	stETHQuote, err := s.w.GetStETHByWstETH(s.ctx, beforeOpts, NewUnwrapRequest(s.wsteth, amount))
	s.Require().NoError(err)
	wstBefore, err := s.w.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	wstAfter, err := s.w.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	supplyBefore, err := s.w.TotalSupply(s.ctx, beforeOpts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	supplyAfter, err := s.w.TotalSupply(s.ctx, afterOpts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	allowanceAfter, err := s.w.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.wsteth, s.actor, s.queue))
	s.Require().NoError(err)

	requested, err := ExtractWithdrawalRequested(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	id := requested[0].RequestID
	s.Require().True(requested[0].Requestor.Equal(s.actor))
	s.Require().True(requested[0].Owner.Equal(s.actor))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(requested[0].AmountOfStETH, stETHQuote)).Int64(), int64(1))
	s.Require().Len(preview, 1)
	s.Require().Zero(preview[0].Cmp(id))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 3)
	s.Require().True(transfers[0].Contract.Equal(s.wsteth))
	s.Require().True(transfers[0].From.Equal(s.actor))
	s.Require().True(transfers[0].To.Equal(s.queue))
	s.Require().Zero(transfers[0].Value.Cmp(amount))
	s.Require().True(transfers[1].Contract.Equal(s.wsteth))
	s.Require().True(transfers[1].From.Equal(s.queue))
	s.Require().True(transfers[1].To.IsZero())
	s.Require().Zero(transfers[1].Value.Cmp(amount))
	s.Require().True(transfers[2].Contract.Equal(s.steth))
	s.Require().True(transfers[2].From.Equal(s.wsteth))
	s.Require().True(transfers[2].To.Equal(s.queue))
	s.Require().Zero(transfers[2].Value.Cmp(requested[0].AmountOfStETH))
	minted, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().Zero(minted[0].TokenId.Cmp(id))
	s.Require().True(minted[0].To.Equal(s.actor))

	statuses, err := s.q.GetWithdrawalStatus(s.ctx, afterOpts, NewWithdrawalStatusRequest(s.queue, []*big.Int{id}))
	s.Require().NoError(err)
	s.Require().Zero(statuses[0].AmountOfStETH.Cmp(requested[0].AmountOfStETH))
	s.Require().Zero(statuses[0].AmountOfShares.Cmp(requested[0].AmountOfShares))
	s.Require().True(statuses[0].Owner.Equal(s.actor))
	s.Require().False(statuses[0].IsFinalized)
	s.Require().Zero(new(big.Int).Sub(wstBefore, wstAfter).Cmp(amount))
	s.Require().Zero(new(big.Int).Sub(supplyBefore, supplyAfter).Cmp(amount))
	s.Require().Zero(allowanceAfter.Sign())

	s.T().Logf("WithdrawalQueue %s Test13WrapAndRequestWithdrawalsWstETH Result", s.queue)
	s.T().Logf("\tApprove, wrap %s stETH wei into %s wstETH and approve used %d gas; request tx %s (block %d, gas used %d)", wrapTotal, wrapped, gasUsed, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tRequest %s (preview %s at block-1) from %s wstETH: queue unwrapped it to %s stETH (quote %s at block-1), %s shares", id, preview[0], amount, requested[0].AmountOfStETH, stETHQuote, requested[0].AmountOfShares)
	s.T().Logf("\tActor wstETH %s -> %s, supply %s -> %s, allowance left %s", wstBefore, wstAfter, supplyBefore, supplyAfter, allowanceAfter)
}

func (s *WithdrawalQueueSuite) Test14RequestWithdrawalsWstETHWithPermit() {
	amount, err := s.w.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	if amount.Sign() == 0 {
		s.T().Skipf("actor %s holds no wstETH", s.actor)
	}
	name, err := s.w.Name(s.ctx, nil, erc20.NewNameRequest(s.wsteth))
	s.Require().NoError(err)
	nonce, err := s.w.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.queue, amount, nonce, deadline).Sign(eip712.NewDomain(name, "1", big.NewInt(int64(s.ChainID)), s.wsteth, nil), s.key)
	s.Require().NoError(err)

	signed, err := s.q.RequestWithdrawalsWstETHWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawalsWithPermitRequest(s.queue, []*big.Int{amount}, s.actor, NewPermitInput(amount, deadline, sig)))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestWithdrawalsWstETHWithPermit transaction reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	stETHQuote, err := s.w.GetStETHByWstETH(s.ctx, bind.NewCallOptions().WithBlock(beforeBlock), NewUnwrapRequest(s.wsteth, amount))
	s.Require().NoError(err)
	nonceAfter, err := s.w.Nonces(s.ctx, afterOpts, erc2612.NewNoncesRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	left, err := s.w.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	allowanceAfter, err := s.w.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.wsteth, s.actor, s.queue))
	s.Require().NoError(err)

	requested, err := ExtractWithdrawalRequested(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(requested, 1)
	s.Require().True(requested[0].Owner.Equal(s.actor))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(requested[0].AmountOfStETH, stETHQuote)).Int64(), int64(1))
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().NotEmpty(approvals)
	s.Require().True(approvals[0].Contract.Equal(s.wsteth))
	s.Require().True(approvals[0].Spender.Equal(s.queue))
	s.Require().Zero(approvals[0].Value.Cmp(amount))
	minted, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().Zero(minted[0].TokenId.Cmp(requested[0].RequestID))
	statuses, err := s.q.GetWithdrawalStatus(s.ctx, afterOpts, NewWithdrawalStatusRequest(s.queue, []*big.Int{requested[0].RequestID}))
	s.Require().NoError(err)
	s.Require().Zero(statuses[0].AmountOfStETH.Cmp(requested[0].AmountOfStETH))
	s.Require().True(statuses[0].Owner.Equal(s.actor))
	s.Require().Zero(new(big.Int).Sub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	s.Require().Zero(left.Sign())
	s.Require().Zero(allowanceAfter.Sign())

	s.T().Logf("WithdrawalQueue %s Test14RequestWithdrawalsWstETHWithPermit Result", s.queue)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tPermit %s wstETH, nonce %s -> %s; request %s holds %s stETH wei (quote %s at block-1), %s shares", amount, nonce, nonceAfter, requested[0].RequestID, requested[0].AmountOfStETH, stETHQuote, requested[0].AmountOfShares)
	s.T().Logf("\tActor wstETH left %s, allowance left %s", left, allowanceAfter)
}

func (s *WithdrawalQueueSuite) Test15ClaimFinalizedRequests() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	owned, err := s.q.GetWithdrawalRequests(s.ctx, opts, NewWithdrawalRequestsRequest(s.queue, s.actor))
	s.Require().NoError(err)
	if len(owned) == 0 {
		s.T().Skipf("actor %s has no unclaimed requests", s.actor)
	}
	slices.SortFunc(owned, (*big.Int).Cmp)
	statuses, err := s.q.GetWithdrawalStatus(s.ctx, opts, NewWithdrawalStatusRequest(s.queue, owned))
	s.Require().NoError(err)
	finalized, err := s.q.GetLastFinalizedRequestID(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	var ready []*big.Int
	for i := range owned {
		s.Require().False((&statuses[i]).IsClaimed)
		s.Require().Equal(owned[i].Cmp(finalized) <= 0, (&statuses[i]).IsFinalized)
		if (&statuses[i]).IsFinalized {
			ready = append(ready, owned[i])
		}
	}
	if len(ready) == 0 {
		s.T().Skipf("none of the actor's %d requests %v is finalized yet (last finalized %s, oldest requested at %s)", len(owned), owned, finalized, statuses[0].Timestamp)
	}
	checkpoint, err := s.q.GetLastCheckpointIndex(s.ctx, opts, NewWithdrawalQueueRequest(s.queue))
	s.Require().NoError(err)
	hints, err := s.q.FindCheckpointHints(s.ctx, opts, NewFindCheckpointHintsRequest(s.queue, ready, big.NewInt(1), checkpoint))
	s.Require().NoError(err)

	signed, err := s.q.ClaimWithdrawals(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewClaimWithdrawalsRequest(s.queue, ready, hints))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "claimWithdrawals transaction reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	afterBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(afterBlock)

	claimable, err := s.q.GetClaimableEther(s.ctx, beforeOpts, NewClaimableEtherRequest(s.queue, ready, hints))
	s.Require().NoError(err)
	claimableAfter, err := s.q.GetClaimableEther(s.ctx, afterOpts, NewClaimableEtherRequest(s.queue, ready, hints))
	s.Require().NoError(err)
	nftsBefore, err := s.q.BalanceOf(s.ctx, beforeOpts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)
	nftsAfter, err := s.q.BalanceOf(s.ctx, afterOpts, erc721.NewBalanceOfRequest(s.queue, s.actor))
	s.Require().NoError(err)
	ownedAfter, err := s.q.GetWithdrawalRequests(s.ctx, afterOpts, NewWithdrawalRequestsRequest(s.queue, s.actor))
	s.Require().NoError(err)
	statusesAfter, err := s.q.GetWithdrawalStatus(s.ctx, afterOpts, NewWithdrawalStatusRequest(s.queue, ready))
	s.Require().NoError(err)
	var ethBeforeHex, ethAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.actor.String(), beforeBlock, &ethBeforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.actor.String(), afterBlock, &ethAfterHex)))
	ethBefore, err := encoding.Hex.DecodeBig(ethBeforeHex)
	s.Require().NoError(err)
	ethAfter, err := encoding.Hex.DecodeBig(ethAfterHex)
	s.Require().NoError(err)

	claimed, err := ExtractWithdrawalClaimed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claimed, len(ready))
	burned, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(burned, len(ready))
	total := new(big.Int)
	for i := range ready {
		s.Require().True((&claimed[i]).Contract.Equal(s.queue))
		s.Require().Zero((&claimed[i]).RequestID.Cmp(ready[i]))
		s.Require().True((&claimed[i]).Owner.Equal(s.actor))
		s.Require().True((&claimed[i]).Receiver.Equal(s.actor))
		s.Require().Zero((&claimed[i]).AmountOfETH.Cmp(claimable[i]))
		s.Require().Zero(claimableAfter[i].Sign())
		s.Require().True((&burned[i]).From.Equal(s.actor))
		s.Require().True((&burned[i]).To.IsZero())
		s.Require().Zero((&burned[i]).TokenId.Cmp(ready[i]))
		s.Require().True((&statusesAfter[i]).IsClaimed)
		s.Require().False(slices.ContainsFunc(ownedAfter, func(v *big.Int) bool { return v.Cmp(ready[i]) == 0 }))
		total.Add(total, claimable[i])
	}
	fee := new(big.Int).Mul(new(big.Int).SetUint64(receipt.GasUsed), receipt.EffectiveGasPrice)
	s.Require().Zero(new(big.Int).Sub(ethAfter, ethBefore).Cmp(new(big.Int).Sub(total, fee)))
	s.Require().Zero(new(big.Int).Sub(nftsBefore, nftsAfter).Cmp(big.NewInt(int64(len(ready)))))

	s.T().Logf("WithdrawalQueue %s Test15ClaimFinalizedRequests Result", s.queue)
	s.T().Logf("\tTx: %s (block %d, gas used %d at %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
	s.T().Logf("\tClaimed %v with hints %v for %s ETH wei (claimable at block-1 %v), %d of the actor's requests still pending", ready, hints, total, claimable, len(ownedAfter))
	s.T().Logf("\tActor ETH %s -> %s = claimed - fee %s, unstETH %s -> %s", ethBefore, ethAfter, fee, nftsBefore, nftsAfter)
}
