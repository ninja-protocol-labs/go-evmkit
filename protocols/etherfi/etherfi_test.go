package etherfi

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EtherFiSuite struct {
	suite.Suite

	RPCURL                string
	PrivateKeyHex         string
	LiquidityPoolHex      string
	EETHHex               string
	WeETHHex              string
	WithdrawRequestNFTHex string
	MulticallHex          string
	ChainID               int
	Timeout               time.Duration
	ReceiptPollInterval   time.Duration
	ReceiptTimeout        time.Duration
	DepositAmount         *big.Int
	WrapAmount            *big.Int
	ClaimLookbackRequests int64
	OwnerBatchSize        int64

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	actor     *types.Address
	pool      *types.Address
	eethAddr  *types.Address
	weethAddr *types.Address
	nftAddr   *types.Address
	multicall *types.Address
	startETH  *big.Int

	lp    *LiquidityPool
	eeth  *EETH
	weeth *WeETH
	nft   *WithdrawRequestNFT
}

func TestEtherFiSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.EtherFi.LiquidityPool == "" {
		t.Skip("testenv: no ether.fi configured for this network")
	}

	suite.Run(t, &EtherFiSuite{
		RPCURL:                c.RPCURL,
		PrivateKeyHex:         c.ActorPrivateKeyHex,
		LiquidityPoolHex:      c.Addresses.Protocol.EtherFi.LiquidityPool,
		EETHHex:               c.Addresses.Protocol.EtherFi.EETH,
		WeETHHex:              c.Addresses.Protocol.EtherFi.WeETH,
		WithdrawRequestNFTHex: c.Addresses.Protocol.EtherFi.WithdrawRequestNFT,
		MulticallHex:          c.Addresses.Standard.Multicall,
		ChainID:               c.Constant.ChainID,
		Timeout:               10 * time.Minute,
		ReceiptPollInterval:   c.Constant.ReceiptPollInterval,
		ReceiptTimeout:        3 * time.Minute,
		DepositAmount:         big.NewInt(1_200_000_000_000_000),
		WrapAmount:            big.NewInt(200_000_000_000_000),
		ClaimLookbackRequests: 2_000,
		OwnerBatchSize:        500,
	})
}

func (s *EtherFiSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.lp = NewLiquidityPool(s.client)
	s.eeth = NewEETH(s.client)
	s.weeth = NewWeETH(s.client)
	s.nft = NewWithdrawRequestNFT(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())

	s.pool, err = types.NewAddressFromHex(s.LiquidityPoolHex)
	s.Require().NoError(err)
	s.eethAddr, err = types.NewAddressFromHex(s.EETHHex)
	s.Require().NoError(err)
	s.weethAddr, err = types.NewAddressFromHex(s.WeETHHex)
	s.Require().NoError(err)
	s.nftAddr, err = types.NewAddressFromHex(s.WithdrawRequestNFTHex)
	s.Require().NoError(err)
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)

	var balance string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.actor.String(), rpc.BlockTagLatest, &balance)))
	s.startETH, err = encoding.Hex.DecodeBig(balance)
	s.Require().NoError(err)
}

func (s *EtherFiSuite) TearDownSuite() {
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
		s.T().Logf("EtherFi TearDownSuite: actor balance: %v", err)
		return
	}
	endETH, err := encoding.Hex.DecodeBig(balance)
	if err != nil {
		s.T().Logf("EtherFi TearDownSuite: actor balance: %v", err)
		return
	}
	eethLeft, err := s.eeth.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	if err != nil {
		s.T().Logf("EtherFi TearDownSuite: actor eETH: %v", err)
		return
	}
	weethLeft, err := s.weeth.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.weethAddr, s.actor))
	if err != nil {
		s.T().Logf("EtherFi TearDownSuite: actor weETH: %v", err)
		return
	}
	nfts, err := s.nft.BalanceOf(ctx, nil, erc721.NewBalanceOfRequest(s.nftAddr, s.actor))
	if err != nil {
		s.T().Logf("EtherFi TearDownSuite: actor request NFTs: %v", err)
		return
	}
	s.T().Logf("EtherFi TearDownSuite: actor %s ETH %s -> %s (spent %s wei), eETH %s, weETH %s, open requests %s", s.actor, s.startETH, endETH, ops.BigSub(s.startETH, endETH), eethLeft, weethLeft, nfts)
}

func (s *EtherFiSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	one := big.NewInt(1_000_000_000_000_000_000)

	eethFromPool, err := s.lp.EETH(s.ctx, opts, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	s.Require().True(eethFromPool.Equal(s.eethAddr))
	nftFromPool, err := s.lp.WithdrawRequestNFT(s.ctx, opts, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	s.Require().True(nftFromPool.Equal(s.nftAddr))
	eethFromWeETH, err := s.weeth.EETH(s.ctx, opts, NewEtherFiRequest(s.weethAddr))
	s.Require().NoError(err)
	s.Require().True(eethFromWeETH.Equal(s.eethAddr))
	poolFromWeETH, err := s.weeth.LiquidityPool(s.ctx, opts, NewEtherFiRequest(s.weethAddr))
	s.Require().NoError(err)
	s.Require().True(poolFromWeETH.Equal(s.pool))
	poolFromNFT, err := s.nft.LiquidityPool(s.ctx, opts, NewEtherFiRequest(s.nftAddr))
	s.Require().NoError(err)
	s.Require().True(poolFromNFT.Equal(s.pool))

	eethSymbol, err := s.eeth.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.eethAddr))
	s.Require().NoError(err)
	s.Require().Equal("eETH", eethSymbol)
	weethSymbol, err := s.weeth.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.weethAddr))
	s.Require().NoError(err)
	s.Require().Equal("weETH", weethSymbol)
	nftSymbol, err := s.nft.Symbol(s.ctx, opts, erc721.NewSymbolRequest(s.nftAddr))
	s.Require().NoError(err)

	rate, err := s.weeth.GetRate(s.ctx, opts, NewEtherFiRequest(s.weethAddr))
	s.Require().NoError(err)
	s.Require().Positive(rate.Cmp(one))
	amountForShare, err := s.lp.AmountForShare(s.ctx, opts, NewAmountRequest(s.pool, one))
	s.Require().NoError(err)
	s.Require().Zero(amountForShare.Cmp(rate))
	eethByWeETH, err := s.weeth.GetEETHByWeETH(s.ctx, opts, NewAmountRequest(s.weethAddr, one))
	s.Require().NoError(err)
	s.Require().Zero(eethByWeETH.Cmp(rate))
	sharesForAmount, err := s.lp.SharesForAmount(s.ctx, opts, NewAmountRequest(s.pool, s.WrapAmount))
	s.Require().NoError(err)
	weethByEETH, err := s.weeth.GetWeETHByEETH(s.ctx, opts, NewAmountRequest(s.weethAddr, s.WrapAmount))
	s.Require().NoError(err)
	s.Require().Zero(weethByEETH.Cmp(sharesForAmount))
	withdrawShares, err := s.lp.SharesForWithdrawalAmount(s.ctx, opts, NewAmountRequest(s.pool, s.WrapAmount))
	s.Require().NoError(err)
	s.Require().LessOrEqual(ops.BigSub(withdrawShares, sharesForAmount).Uint64(), uint64(1))

	pooled, err := s.lp.GetTotalPooledEther(s.ctx, opts, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	totalShares, err := s.eeth.TotalShares(s.ctx, opts, NewEtherFiRequest(s.eethAddr))
	s.Require().NoError(err)
	totalSupply, err := s.eeth.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.eethAddr))
	s.Require().NoError(err)
	s.Require().Zero(totalSupply.Cmp(pooled))
	minWithdraw, err := s.lp.MinWithdrawAmount(s.ctx, opts, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	maxWithdraw, err := s.lp.MaxWithdrawAmount(s.ctx, opts, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	s.Require().LessOrEqual(minWithdraw.Cmp(maxWithdraw), 0)

	paused := map[string]bool{}
	for name, read := range map[string]func() (bool, error){
		"pool":  func() (bool, error) { return s.lp.Paused(s.ctx, opts, NewEtherFiRequest(s.pool)) },
		"eETH":  func() (bool, error) { return s.eeth.Paused(s.ctx, opts, NewEtherFiRequest(s.eethAddr)) },
		"weETH": func() (bool, error) { return s.weeth.Paused(s.ctx, opts, NewEtherFiRequest(s.weethAddr)) },
		"NFT":   func() (bool, error) { return s.nft.Paused(s.ctx, opts, NewEtherFiRequest(s.nftAddr)) },
	} {
		paused[name], err = read()
		s.Require().NoError(err, name)
	}

	next, err := s.nft.NextRequestID(s.ctx, opts, NewEtherFiRequest(s.nftAddr))
	s.Require().NoError(err)
	last, err := s.nft.LastFinalizedRequestID(s.ctx, opts, NewEtherFiRequest(s.nftAddr))
	s.Require().NoError(err)
	s.Require().Less(last.Cmp(next), 0)
	lastFinalized, err := s.nft.IsFinalized(s.ctx, opts, NewRequestIDRequest(s.nftAddr, last))
	s.Require().NoError(err)
	s.Require().True(lastFinalized)
	pendingID := ops.BigAdd(last, big.NewInt(1))
	pendingFinalized, err := s.nft.IsFinalized(s.ctx, opts, NewRequestIDRequest(s.nftAddr, pendingID))
	s.Require().NoError(err)
	s.Require().False(pendingFinalized)
	_, claimErr := s.nft.GetClaimableAmount(s.ctx, opts, NewRequestIDRequest(s.nftAddr, pendingID))
	s.Require().ErrorIs(claimErr, ErrRequestNotFinalized)
	pending := NewWithdrawRequest(new(big.Int), new(big.Int), false, 0)
	if pendingID.Cmp(next) < 0 {
		pending, err = s.nft.GetRequest(s.ctx, opts, NewRequestIDRequest(s.nftAddr, pendingID))
		s.Require().NoError(err)
	}

	eethBalance, err := s.eeth.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	claim, err := s.lp.GetTotalEtherClaimOf(s.ctx, opts, NewAccountRequest(s.pool, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(claim.Cmp(eethBalance))
	actorShares, err := s.eeth.Shares(s.ctx, opts, NewAccountRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)

	s.T().Logf("EtherFi Test01ReadMethods Result at block %s", head)
	s.T().Logf("\tPool %s: %s %s, request NFT %s %s", s.pool, eethSymbol, s.eethAddr, nftSymbol, s.nftAddr)
	s.T().Logf("\t1 weETH = %s eETH wei (getRate = amountForShare(1e18)), %s eETH = %s shares (%s to withdraw)", rate, s.WrapAmount, sharesForAmount, withdrawShares)
	s.T().Logf("\tPooled ETH %s = eETH supply, total shares %s, withdraw bounds [%s, %s]", pooled, totalShares, minWithdraw, maxWithdraw)
	s.T().Logf("\tPaused: %v", paused)
	s.T().Logf("\tRequests: next %s, last finalized %s, first pending %s escrows %s eETH as %s shares (valid %t), claimable: %v", next, last, pendingID, pending.AmountOfEETH, pending.ShareOfEETH, pending.IsValid, claimErr)
	s.T().Logf("\tActor %s eETH %s (%s shares)", s.actor, eethBalance, actorShares)
}

func (s *EtherFiSuite) Test02CallsMapReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head)
	readOpts := bind.NewCallOptions().WithBlock(head)
	minWithdraw, err := s.lp.MinWithdrawAmount(s.ctx, readOpts, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	last, err := s.nft.LastFinalizedRequestID(s.ctx, readOpts, NewEtherFiRequest(s.nftAddr))
	s.Require().NoError(err)
	pendingID := ops.BigAdd(last, big.NewInt(1))

	_, dustErr := s.lp.CallDeposit(s.ctx, opts, NewDepositRequest(s.pool, big.NewInt(1), nil))
	s.Require().ErrorIs(dustErr, ErrInvalidAmount)
	shares, err := s.lp.CallDeposit(s.ctx, opts, NewDepositRequest(s.pool, s.DepositAmount, nil))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign())
	referralShares, err := s.lp.CallDeposit(s.ctx, opts, NewDepositRequest(s.pool, s.DepositAmount, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(referralShares.Cmp(shares))
	_, belowErr := s.lp.CallRequestWithdraw(s.ctx, opts, NewRequestWithdrawRequest(s.pool, s.actor, big.NewInt(1)))
	s.Require().ErrorIs(belowErr, ErrInvalidWithdrawalAmount)
	_, allowanceErr := s.lp.CallRequestWithdraw(s.ctx, opts, NewRequestWithdrawRequest(s.pool, s.actor, minWithdraw))
	s.Require().ErrorIs(allowanceErr, erc20.ErrInsufficientAllowance)
	_, zeroWrapErr := s.weeth.CallWrap(s.ctx, opts, NewWrapRequest(s.weethAddr, big.NewInt(0)))
	s.Require().ErrorIs(zeroWrapErr, ErrZeroAmount)
	_, zeroUnwrapErr := s.weeth.CallUnwrap(s.ctx, opts, NewUnwrapRequest(s.weethAddr, big.NewInt(0)))
	s.Require().ErrorIs(zeroUnwrapErr, ErrZeroAmount)
	_, wrapErr := s.weeth.CallWrap(s.ctx, opts, NewWrapRequest(s.weethAddr, s.WrapAmount))
	s.Require().ErrorIs(wrapErr, erc20.ErrInsufficientAllowance)
	pendingErr := s.nft.CallClaimWithdraw(s.ctx, opts, NewClaimWithdrawRequest(s.nftAddr, pendingID))
	s.Require().ErrorIs(pendingErr, ErrRequestNotFinalized)
	goneErr := s.nft.CallClaimWithdraw(s.ctx, opts, NewClaimWithdrawRequest(s.nftAddr, big.NewInt(1)))
	s.Require().ErrorIs(goneErr, erc721.ErrNonexistentToken)
	_, validErr := s.nft.IsValid(s.ctx, readOpts, NewRequestIDRequest(s.nftAddr, big.NewInt(1)))
	s.Require().ErrorIs(validErr, ErrRequestNotFound)

	s.T().Logf("EtherFi Test02CallsMapReverts Result at block %s", head)
	s.T().Logf("\tDeposit 1 wei: %v", dustErr)
	s.T().Logf("\tDeposit %s: %s shares, with referral %s", s.DepositAmount, shares, referralShares)
	s.T().Logf("\tRequest 1 wei: %v", belowErr)
	s.T().Logf("\tRequest %s without allowance: %v", minWithdraw, allowanceErr)
	s.T().Logf("\tWrap 0: %v / unwrap 0: %v / wrap %s without allowance: %v", zeroWrapErr, zeroUnwrapErr, s.WrapAmount, wrapErr)
	s.T().Logf("\tClaim pending %s: %v", pendingID, pendingErr)
	s.T().Logf("\tClaim burned 1: %v / isValid(1): %v", goneErr, validErr)
}

func (s *EtherFiSuite) Test03DepositDustReverts() {
	signed, err := s.lp.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDepositRequest(s.pool, big.NewInt(1), nil))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInvalidAmount)

	s.T().Logf("EtherFi Test03DepositDustReverts Result")
	s.T().Logf("\tError: %v", err)
}

func (s *EtherFiSuite) Test04RequestWithdrawBelowMinimumReverts() {
	signed, err := s.lp.RequestWithdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewRequestWithdrawRequest(s.pool, s.actor, big.NewInt(1)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInvalidWithdrawalAmount)

	s.T().Logf("EtherFi Test04RequestWithdrawBelowMinimumReverts Result")
	s.T().Logf("\tError: %v", err)
}

func (s *EtherFiSuite) Test05Deposit() {
	signed, err := s.lp.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewDepositRequest(s.pool, s.DepositAmount, nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.lp.CallDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewDepositRequest(s.pool, s.DepositAmount, nil))
	s.Require().NoError(err)
	sharesBefore, err := s.eeth.Shares(s.ctx, beforeOpts, NewAccountRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.eeth.Shares(s.ctx, afterOpts, NewAccountRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	minted := ops.BigSub(sharesAfter, sharesBefore)
	s.Require().Zero(minted.Cmp(preview))
	eethBefore, err := s.eeth.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	eethAfter, err := s.eeth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().LessOrEqual(ops.BigSub(s.DepositAmount, ops.BigSub(eethAfter, eethBefore)).Uint64(), uint64(2))

	deposits, err := ExtractDeposit(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.pool))
	s.Require().True(deposits[0].Sender.Equal(s.actor))
	s.Require().Zero(deposits[0].Amount.Cmp(s.DepositAmount))
	s.Require().Equal(uint8(1), deposits[0].Source)
	s.Require().True(deposits[0].Referral.IsZero())

	s.T().Logf("EtherFi Test05Deposit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tDeposited %s wei -> %s shares (callDeposit at block-1 %s)", s.DepositAmount, minted, preview)
	s.T().Logf("\teETH %s -> %s", eethBefore, eethAfter)
}

func (s *EtherFiSuite) Test06WrapWithPermit() {
	balance, err := s.eeth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(s.WrapAmount) < 0 {
		s.T().Skipf("actor %s holds %s eETH, below the wrap amount %s", s.actor, balance, s.WrapAmount)
	}
	allowance, err := s.eeth.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.eethAddr, s.actor, s.weethAddr))
	s.Require().NoError(err)
	s.Require().Less(allowance.Cmp(s.WrapAmount), 0, "a standing allowance would hide a failed permit")
	nonce, err := s.eeth.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.weethAddr, s.WrapAmount, nonce, deadline).Sign(eip712.NewDomain("EETH", "1", big.NewInt(int64(s.ChainID)), s.eethAddr, nil), s.key)
	s.Require().NoError(err)
	req := NewWrapWithPermitRequest(s.weethAddr, s.WrapAmount, NewPermitInput(s.WrapAmount, deadline, sig))
	preview, err := s.weeth.CallWrapWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.weeth.WrapWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wrapWithPermit reverted")
	beforeOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	quote, err := s.weeth.GetWeETHByEETH(s.ctx, beforeOpts, NewAmountRequest(s.weethAddr, s.WrapAmount))
	s.Require().NoError(err)
	weethBefore, err := s.weeth.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.weethAddr, s.actor))
	s.Require().NoError(err)
	weethAfter, err := s.weeth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.weethAddr, s.actor))
	s.Require().NoError(err)
	minted := ops.BigSub(weethAfter, weethBefore)
	s.Require().Zero(minted.Cmp(quote))
	nonceAfter, err := s.eeth.Nonces(s.ctx, afterOpts, erc2612.NewNoncesRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	allowanceAfter, err := s.eeth.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.eethAddr, s.actor, s.weethAddr))
	s.Require().NoError(err)
	s.Require().Zero(allowanceAfter.Sign())

	s.T().Logf("EtherFi Test06WrapWithPermit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tWrapped %s eETH -> %s weETH (getWeETHByeETH at block-1 %s, callWrapWithPermit %s), permit nonce %s -> %s", s.WrapAmount, minted, quote, preview, nonce, nonceAfter)
	s.T().Logf("\tweETH %s -> %s", weethBefore, weethAfter)
}

func (s *EtherFiSuite) Test07Unwrap() {
	balance, err := s.weeth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.weethAddr, s.actor))
	s.Require().NoError(err)
	if balance.Sign() == 0 {
		s.T().Skipf("actor %s holds no weETH", s.actor)
	}
	preview, err := s.weeth.CallUnwrap(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewUnwrapRequest(s.weethAddr, balance))
	s.Require().NoError(err)

	signed, err := s.weeth.Unwrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnwrapRequest(s.weethAddr, balance))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unwrap reverted")
	beforeOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	quote, err := s.weeth.GetEETHByWeETH(s.ctx, beforeOpts, NewAmountRequest(s.weethAddr, balance))
	s.Require().NoError(err)
	weethAfter, err := s.weeth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.weethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(weethAfter.Sign())
	eethBefore, err := s.eeth.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	eethAfter, err := s.eeth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	received := ops.BigSub(eethAfter, eethBefore)
	s.Require().LessOrEqual(ops.BigSub(quote, received).Uint64(), uint64(2))

	s.T().Logf("EtherFi Test07Unwrap Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tUnwrapped %s weETH -> %s eETH (getEETHByWeETH at block-1 %s, callUnwrap %s; share transfers floor by up to 2 wei)", balance, received, quote, preview)
	s.T().Logf("\teETH %s -> %s", eethBefore, eethAfter)
}

func (s *EtherFiSuite) Test08RequestWithdrawWithPermit() {
	balance, err := s.eeth.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	minWithdraw, err := s.lp.MinWithdrawAmount(s.ctx, nil, NewEtherFiRequest(s.pool))
	s.Require().NoError(err)
	if balance.Cmp(minWithdraw) < 0 {
		s.T().Skipf("actor %s holds %s eETH, below the minimum withdrawal %s", s.actor, balance, minWithdraw)
	}
	nonce, err := s.eeth.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.pool, balance, nonce, deadline).Sign(eip712.NewDomain("EETH", "1", big.NewInt(int64(s.ChainID)), s.eethAddr, nil), s.key)
	s.Require().NoError(err)
	req := NewRequestWithdrawWithPermitRequest(s.pool, s.actor, balance, NewPermitInput(balance, deadline, sig))
	preview, err := s.lp.CallRequestWithdrawWithPermit(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req)
	s.Require().NoError(err)

	signed, err := s.lp.RequestWithdrawWithPermit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "requestWithdrawWithPermit reverted")
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	created, err := ExtractWithdrawRequestCreated(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(created, 1)
	s.Require().True(created[0].Contract.Equal(s.nftAddr))
	s.Require().True(created[0].Owner.Equal(s.actor))
	s.Require().Zero(created[0].AmountOfEETH.Cmp(balance))
	id := created[0].RequestID
	withdraws, err := ExtractWithdraw(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdraws, 1)
	s.Require().True(withdraws[0].Sender.Equal(s.actor))
	s.Require().True(withdraws[0].Recipient.Equal(s.actor))
	s.Require().Zero(withdraws[0].Amount.Cmp(balance))

	request, err := s.nft.GetRequest(s.ctx, afterOpts, NewRequestIDRequest(s.nftAddr, id))
	s.Require().NoError(err)
	s.Require().Zero(request.AmountOfEETH.Cmp(balance))
	s.Require().Zero(request.ShareOfEETH.Cmp(created[0].ShareOfEETH))
	s.Require().True(request.IsValid)
	valid, err := s.nft.IsValid(s.ctx, afterOpts, NewRequestIDRequest(s.nftAddr, id))
	s.Require().NoError(err)
	s.Require().True(valid)
	finalized, err := s.nft.IsFinalized(s.ctx, afterOpts, NewRequestIDRequest(s.nftAddr, id))
	s.Require().NoError(err)
	owner, err := s.nft.OwnerOf(s.ctx, afterOpts, erc721.NewOwnerOfRequest(s.nftAddr, id))
	s.Require().NoError(err)
	s.Require().True(owner.Equal(s.actor))
	nonceAfter, err := s.eeth.Nonces(s.ctx, afterOpts, erc2612.NewNoncesRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	eethAfter, err := s.eeth.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.eethAddr, s.actor))
	s.Require().NoError(err)
	last, err := s.nft.LastFinalizedRequestID(s.ctx, afterOpts, NewEtherFiRequest(s.nftAddr))
	s.Require().NoError(err)

	s.T().Logf("EtherFi Test08RequestWithdrawWithPermit Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tRequest %s (callRequestWithdrawWithPermit %s): %s eETH as %s shares, valid %t, finalized %t, owner %s", id, preview, request.AmountOfEETH, request.ShareOfEETH, valid, finalized, owner)
	s.T().Logf("\tLast finalized %s, so %s requests wait ahead; permit nonce %s -> %s, eETH %s -> %s", last, ops.BigSub(id, last), nonce, nonceAfter, balance, eethAfter)
}

func (s *EtherFiSuite) Test09ClaimFinalizedRequests() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	last, err := s.nft.LastFinalizedRequestID(s.ctx, opts, NewEtherFiRequest(s.nftAddr))
	s.Require().NoError(err)
	first := max(last.Int64()-s.ClaimLookbackRequests+1, 1)

	var claimable []*big.Int
	var invalid []string
	total := new(big.Int)
	for from := first; from <= last.Int64(); from += s.OwnerBatchSize {
		var ids []*big.Int
		for id := from; id < min(from+s.OwnerBatchSize, last.Int64()+1); id++ {
			ids = append(ids, big.NewInt(id))
		}
		owners, err := s.nft.TokenOwners(s.ctx, opts, erc721.NewTokenOwnersRequest(s.multicall, s.nftAddr, ids, true))
		s.Require().NoError(err)
		for _, token := range owners.Tokens {
			if token.Err != nil || !token.Owner.Equal(s.actor) {
				continue
			}
			valid, err := s.nft.IsValid(s.ctx, opts, NewRequestIDRequest(s.nftAddr, token.TokenId))
			s.Require().NoError(err)
			if !valid {
				invalid = append(invalid, token.TokenId.String())
				continue
			}
			amount, err := s.nft.GetClaimableAmount(s.ctx, opts, NewRequestIDRequest(s.nftAddr, token.TokenId))
			s.Require().NoError(err)
			claimable = append(claimable, token.TokenId)
			total = ops.BigAdd(total, amount)
		}
	}
	if len(claimable) == 0 {
		s.T().Skipf("actor %s owns no valid request among finalized IDs %d..%s, invalidated %v", s.actor, first, last, invalid)
	}
	s.Require().NoError(s.nft.CallBatchClaimWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewBatchClaimWithdrawRequest(s.nftAddr, claimable)))

	signed, err := s.nft.BatchClaimWithdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewBatchClaimWithdrawRequest(s.nftAddr, claimable))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "batchClaimWithdraw reverted")

	claims, err := ExtractWithdrawRequestClaimed(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claims, len(claimable))
	paid := new(big.Int)
	for i, claim := range claims {
		s.Require().True(claim.Contract.Equal(s.nftAddr))
		s.Require().True(claim.Owner.Equal(s.actor))
		s.Require().Zero(claim.RequestID.Cmp(claimable[i]))
		paid = ops.BigAdd(paid, claim.AmountOfEETH)
	}
	s.Require().Zero(paid.Cmp(total))
	var before, after string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber-1), &before)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.actor.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &after)))
	beforeWei, err := encoding.Hex.DecodeBig(before)
	s.Require().NoError(err)
	afterWei, err := encoding.Hex.DecodeBig(after)
	s.Require().NoError(err)
	fee := ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.Require().Zero(ops.BigSub(ops.BigAdd(afterWei, fee), beforeWei).Cmp(paid))

	s.T().Logf("EtherFi Test09ClaimFinalizedRequests Result")
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, fee)
	s.T().Logf("\tClaimed %v out of finalized IDs %d..%s for %s wei, invalidated %v", claimable, first, last, paid, invalid)
	s.T().Logf("\tETH %s -> %s", beforeWei, afterWei)
}
