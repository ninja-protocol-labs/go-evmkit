package lido

import (
	"context"
	"math/big"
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
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type LidoSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	LocatorHex          string
	StETHHex            string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	StakeAmount         *big.Int
	TransferShares      *big.Int
	HelperLabel         string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	actor     *types.Address
	helperKey *types.PrivateKey
	helper    *types.Address
	locator   *types.Address
	steth     *types.Address

	l *Lido
}

func TestLidoSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Lido.StETH == "" {
		t.Skip("testenv: no Lido configured for this network")
	}

	suite.Run(t, &LidoSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		LocatorHex:          c.Addresses.Protocol.Lido.Locator,
		StETHHex:            c.Addresses.Protocol.Lido.StETH,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		StakeAmount:         big.NewInt(1_000_000_000_000_000),
		TransferShares:      big.NewInt(1_000_000_000),
		HelperLabel:         "lido transferShares recipient",
	})
}

func (s *LidoSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.l = NewLido(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.helperKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(append(s.key.Bytes(), []byte(s.HelperLabel)...)).Bytes())
	s.Require().NoError(err)
	s.helper = core.PubkeyToAddress(s.helperKey.PublicKey())

	s.locator, err = types.NewAddressFromHex(s.LocatorHex)
	s.Require().NoError(err)
	s.steth, err = types.NewAddressFromHex(s.StETHHex)
	s.Require().NoError(err)
}

func (s *LidoSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *LidoSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	req := NewLidoRequest(s.steth)

	locator, err := s.l.GetLidoLocator(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(locator.Equal(s.locator))
	version, err := s.l.GetContractVersion(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal("4", version.String())

	paused, err := s.l.IsStakingPaused(s.ctx, opts, req)
	s.Require().NoError(err)
	limit, err := s.l.GetCurrentStakeLimit(s.ctx, opts, req)
	s.Require().NoError(err)
	info, err := s.l.GetStakeLimitFullInfo(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal(paused, info.IsStakingPaused)
	s.Require().Zero(limit.Cmp(info.CurrentStakeLimit))
	if paused {
		s.Require().Zero(limit.Sign())
	}
	if info.IsStakingLimitSet {
		s.Require().LessOrEqual(info.CurrentStakeLimit.Cmp(info.MaxStakeLimit), 0)
		s.Require().LessOrEqual(info.PrevStakeLimit.Cmp(info.MaxStakeLimit), 0)
	}
	if !paused && !info.IsStakingLimitSet {
		s.Require().Zero(limit.Cmp(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))))
	}

	domain, err := s.l.EIP712Domain(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal("Liquid staked Ether 2.0", domain.Name)
	s.Require().Equal("2", domain.Version)
	s.Require().Equal(int64(s.ChainID), domain.ChainID.Int64())
	s.Require().True(domain.VerifyingContract.Equal(s.steth))
	separator, err := s.l.DomainSeparator(s.ctx, opts, erc2612.NewDomainSeparatorRequest(s.steth))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)
	s.Require().True(separator.Equal(local))

	symbol, err := s.l.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.steth))
	s.Require().NoError(err)
	s.Require().Equal("stETH", symbol)
	decimals, err := s.l.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.steth))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)

	pooled, err := s.l.GetTotalPooledEther(s.ctx, opts, req)
	s.Require().NoError(err)
	supply, err := s.l.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.steth))
	s.Require().NoError(err)
	s.Require().Zero(pooled.Cmp(supply))
	totalShares, err := s.l.GetTotalShares(s.ctx, opts, req)
	s.Require().NoError(err)
	buffered, err := s.l.GetBufferedEther(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(pooled.Cmp(buffered), 0)
	s.Require().Positive(totalShares.Sign())

	shares, err := s.l.GetSharesByPooledEth(s.ctx, opts, NewPooledEthRequest(s.steth, s.StakeAmount))
	s.Require().NoError(err)
	back, err := s.l.GetPooledEthByShares(s.ctx, opts, NewSharesRequest(s.steth, shares))
	s.Require().NoError(err)
	up, err := s.l.GetPooledEthBySharesRoundUp(s.ctx, opts, NewSharesRequest(s.steth, shares))
	s.Require().NoError(err)
	s.Require().LessOrEqual(back.Cmp(s.StakeAmount), 0)
	s.Require().LessOrEqual(new(big.Int).Sub(s.StakeAmount, back).Int64(), int64(1))
	s.Require().GreaterOrEqual(up.Cmp(back), 0)
	s.Require().LessOrEqual(new(big.Int).Sub(up, back).Int64(), int64(1))

	actorShares, err := s.l.SharesOf(s.ctx, opts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	actorBalance, err := s.l.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	actorPooled, err := s.l.GetPooledEthByShares(s.ctx, opts, NewSharesRequest(s.steth, actorShares))
	s.Require().NoError(err)
	s.Require().Zero(actorBalance.Cmp(actorPooled))

	s.T().Logf("Lido %s Test01ReadMethods Result at block %s", s.steth, head)
	s.T().Logf("\tLocator: %s, version %s, staking paused %t", locator, version, paused)
	s.T().Logf("\tStake limit: current %s, max %s, growth blocks %s, prev %s at block %s, limit set %t", info.CurrentStakeLimit, info.MaxStakeLimit, info.MaxStakeLimitGrowthBlocks, info.PrevStakeLimit, info.PrevStakeBlockNumber, info.IsStakingLimitSet)
	s.T().Logf("\tPermit domain: %q version %q chain %s, separator %s matches the local hash", domain.Name, domain.Version, domain.ChainID, separator)
	s.T().Logf("\tPool: %s wei pooled (= totalSupply), %s shares, %s wei buffered", pooled, totalShares, buffered)
	s.T().Logf("\t%s wei -> %s shares -> %s wei (round up %s); both conversions floor, so the round trip may lose 1 wei", s.StakeAmount, shares, back, up)
	s.T().Logf("\tActor %s: %s shares, balanceOf %s = getPooledEthByShares(sharesOf)", s.actor, actorShares, actorBalance)
}

func (s *LidoSuite) Test02SubmitZeroDepositReverts() {
	signed, err := s.l.Submit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSubmitRequest(s.steth, s.actor, big.NewInt(0)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrZeroDeposit)

	s.T().Logf("Lido %s Test02SubmitZeroDepositReverts Result", s.steth)
	s.T().Logf("\tError: %v", err)
}

func (s *LidoSuite) Test03TransferSharesOverBalanceReverts() {
	shares, err := s.l.SharesOf(s.ctx, nil, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	amount := new(big.Int).Add(shares, big.NewInt(1))

	signed, err := s.l.TransferShares(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferSharesRequest(s.steth, s.helper, amount))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)

	s.T().Logf("Lido %s Test03TransferSharesOverBalanceReverts Result", s.steth)
	s.T().Logf("\tShares: %s held, %s sent", shares, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *LidoSuite) Test04TransferSharesToStETHReverts() {
	signed, err := s.l.TransferShares(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferSharesRequest(s.steth, s.steth, big.NewInt(0)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInvalidReceiver)

	s.T().Logf("Lido %s Test04TransferSharesToStETHReverts Result", s.steth)
	s.T().Logf("\tError: %v", err)
}

func (s *LidoSuite) Test05TransferSharesFromWithoutAllowanceReverts() {
	allowance, err := s.l.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.steth, s.helper, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign())

	signed, err := s.l.TransferSharesFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferSharesFromRequest(s.steth, s.helper, s.actor, big.NewInt(1)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)

	s.T().Logf("Lido %s Test05TransferSharesFromWithoutAllowanceReverts Result", s.steth)
	s.T().Logf("\tAllowance %s -> %s: %s; 1 share is worth 1 wei, above the allowance", s.helper, s.actor, allowance)
	s.T().Logf("\tError: %v", err)
}

func (s *LidoSuite) Test06PermitExpiredDeadlineReverts() {
	domain, err := s.l.EIP712Domain(s.ctx, nil, NewLidoRequest(s.steth))
	s.Require().NoError(err)
	nonce, err := s.l.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.steth, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(1)
	sig, err := erc2612.NewPermit(s.actor, s.helper, big.NewInt(1), nonce, deadline).Sign(domain, s.key)
	s.Require().NoError(err)

	signed, err := s.l.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.steth, s.actor, s.helper, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(MapRevertError(err), erc2612.ErrExpiredSignature)

	s.T().Logf("Lido %s Test06PermitExpiredDeadlineReverts Result", s.steth)
	s.T().Logf("\tNonce %s, deadline %s", nonce, deadline)
	s.T().Logf("\tError: %v", MapRevertError(err))
}

func (s *LidoSuite) Test07PermitWrongSignerReverts() {
	domain, err := s.l.EIP712Domain(s.ctx, nil, NewLidoRequest(s.steth))
	s.Require().NoError(err)
	nonce, err := s.l.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.steth, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.helper, big.NewInt(1), nonce, deadline).Sign(domain, s.helperKey)
	s.Require().NoError(err)

	signed, err := s.l.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.steth, s.actor, s.helper, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(MapRevertError(err), erc2612.ErrInvalidSigner)

	s.T().Logf("Lido %s Test07PermitWrongSignerReverts Result", s.steth)
	s.T().Logf("\tOwner %s, signed by helper %s", s.actor, s.helper)
	s.T().Logf("\tError: %v", MapRevertError(err))
}

func (s *LidoSuite) Test08Submit() {
	signed, err := s.l.Submit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSubmitRequest(s.steth, s.actor, s.StakeAmount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "submit transaction reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	afterBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(afterBlock)

	preview, err := s.l.CallSubmit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewSubmitRequest(s.steth, s.actor, s.StakeAmount))
	s.Require().NoError(err)
	sharesBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	balanceBefore, err := s.l.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	balanceAfter, err := s.l.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	pooledAfter, err := s.l.GetPooledEthByShares(s.ctx, afterOpts, NewSharesRequest(s.steth, sharesAfter))
	s.Require().NoError(err)
	var ethBeforeHex, ethAfterHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.actor.String(), beforeBlock, &ethBeforeHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.actor.String(), afterBlock, &ethAfterHex)))
	ethBefore, err := encoding.Hex.DecodeBig(ethBeforeHex)
	s.Require().NoError(err)
	ethAfter, err := encoding.Hex.DecodeBig(ethAfterHex)
	s.Require().NoError(err)

	submitted, err := ExtractSubmitted(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(submitted, 1)
	s.Require().True(submitted[0].Contract.Equal(s.steth))
	s.Require().True(submitted[0].Sender.Equal(s.actor))
	s.Require().True(submitted[0].Referral.Equal(s.actor))
	s.Require().Zero(submitted[0].Amount.Cmp(s.StakeAmount))
	minted, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(minted, 1)
	s.Require().True(minted[0].Contract.Equal(s.steth))
	s.Require().True(minted[0].From.IsZero())
	s.Require().True(minted[0].To.Equal(s.actor))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.IsZero())
	s.Require().True(transfers[0].To.Equal(s.actor))
	mintedValue, err := s.l.GetPooledEthByShares(s.ctx, afterOpts, NewSharesRequest(s.steth, minted[0].SharesValue))
	s.Require().NoError(err)
	rebases, err := ExtractTokenRebased(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(rebases)

	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(preview, minted[0].SharesValue)).Int64(), int64(1))
	s.Require().Zero(new(big.Int).Sub(sharesAfter, sharesBefore).Cmp(minted[0].SharesValue))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(transfers[0].Value, mintedValue)).Int64(), int64(1))
	balanceDelta := new(big.Int).Sub(balanceAfter, balanceBefore)
	s.Require().LessOrEqual(balanceDelta.Cmp(s.StakeAmount), 0)
	s.Require().LessOrEqual(new(big.Int).Sub(s.StakeAmount, balanceDelta).Int64(), int64(2))
	s.Require().Zero(balanceAfter.Cmp(pooledAfter))
	spent := new(big.Int).Add(s.StakeAmount, new(big.Int).Mul(new(big.Int).SetUint64(receipt.GasUsed), receipt.EffectiveGasPrice))
	s.Require().Zero(new(big.Int).Sub(ethBefore, ethAfter).Cmp(spent))

	s.T().Logf("Lido %s Test08Submit Result", s.steth)
	s.T().Logf("\tTx: %s (block %d, gas used %d at %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, receipt.EffectiveGasPrice)
	s.T().Logf("\tStaked %s wei for %s shares; preview at block-1 %s (earlier txs in the block can move the share rate by 1 through rounding)", submitted[0].Amount, minted[0].SharesValue, preview)
	s.T().Logf("\tShares %s -> %s, stETH %s -> %s (delta %s: the shares floor and two balance floors lose up to 2 wei)", sharesBefore, sharesAfter, balanceBefore, balanceAfter, balanceDelta)
	s.T().Logf("\tMint Transfer %s wei vs getPooledEthByShares %s at the block (later txs in the block can move it by 1)", transfers[0].Value, mintedValue)
	s.T().Logf("\tETH %s -> %s, spent %s = amount + gas, no TokenRebased in the receipt", ethBefore, ethAfter, spent)
}

func (s *LidoSuite) Test09TransferShares() {
	signed, err := s.l.TransferShares(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferSharesRequest(s.steth, s.helper, s.TransferShares))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferShares transaction reverted")
	beforeOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.l.CallTransferShares(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), NewTransferSharesRequest(s.steth, s.helper, s.TransferShares))
	s.Require().NoError(err)
	senderBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	senderAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	helperBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.helper))
	s.Require().NoError(err)
	helperAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.helper))
	s.Require().NoError(err)
	worth, err := s.l.GetPooledEthByShares(s.ctx, afterOpts, NewSharesRequest(s.steth, s.TransferShares))
	s.Require().NoError(err)

	moved, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moved, 1)
	s.Require().True(moved[0].From.Equal(s.actor))
	s.Require().True(moved[0].To.Equal(s.helper))
	s.Require().Zero(moved[0].SharesValue.Cmp(s.TransferShares))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.actor))
	s.Require().True(transfers[0].To.Equal(s.helper))

	s.Require().Zero(new(big.Int).Sub(senderBefore, senderAfter).Cmp(s.TransferShares))
	s.Require().Zero(new(big.Int).Sub(helperAfter, helperBefore).Cmp(s.TransferShares))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(transfers[0].Value, worth)).Int64(), int64(1))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(transfers[0].Value, preview)).Int64(), int64(1))

	s.T().Logf("Lido %s Test09TransferShares Result", s.steth)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tActor shares %s -> %s, helper %s (derived from the actor key) %s -> %s", senderBefore, senderAfter, s.helper, helperBefore, helperAfter)
	s.T().Logf("\tTransfer %s wei, getPooledEthByShares %s at the block, preview %s at block-1 (other txs in the block can move the rate by 1 through rounding)", transfers[0].Value, worth, preview)
}

func (s *LidoSuite) Test10ApproveSelfAndTransferSharesFrom() {
	worth, err := s.l.GetPooledEthByShares(s.ctx, nil, NewSharesRequest(s.steth, s.TransferShares))
	s.Require().NoError(err)
	approved := new(big.Int).Add(new(big.Int).Mul(worth, big.NewInt(2)), big.NewInt(1))

	signed, err := s.l.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.steth, s.actor, approved))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "approve transaction reverted")
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(s.actor))
	s.Require().True(approvals[0].Spender.Equal(s.actor))
	s.Require().Zero(approvals[0].Value.Cmp(approved))
	approveGas := receipt.GasUsed

	signed, err = s.l.TransferSharesFrom(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferSharesFromRequest(s.steth, s.actor, s.helper, s.TransferShares))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferSharesFrom transaction reverted")
	beforeOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	allowanceBefore, err := s.l.Allowance(s.ctx, beforeOpts, erc20.NewAllowanceRequest(s.steth, s.actor, s.actor))
	s.Require().NoError(err)
	allowanceAfter, err := s.l.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.steth, s.actor, s.actor))
	s.Require().NoError(err)
	charge, err := s.l.GetPooledEthByShares(s.ctx, beforeOpts, NewSharesRequest(s.steth, s.TransferShares))
	s.Require().NoError(err)
	senderBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	senderAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	helperBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.helper))
	s.Require().NoError(err)
	helperAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.helper))
	s.Require().NoError(err)

	moved, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moved, 1)
	s.Require().True(moved[0].From.Equal(s.actor))
	s.Require().True(moved[0].To.Equal(s.helper))
	s.Require().Zero(moved[0].SharesValue.Cmp(s.TransferShares))
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.actor))
	s.Require().True(transfers[0].To.Equal(s.helper))

	s.Require().Zero(allowanceBefore.Cmp(approved))
	s.Require().Zero(new(big.Int).Sub(allowanceBefore, allowanceAfter).Cmp(transfers[0].Value))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(transfers[0].Value, charge)).Int64(), int64(1))
	s.Require().Zero(new(big.Int).Sub(senderBefore, senderAfter).Cmp(s.TransferShares))
	s.Require().Zero(new(big.Int).Sub(helperAfter, helperBefore).Cmp(s.TransferShares))

	s.T().Logf("Lido %s Test10ApproveSelfAndTransferSharesFrom Result", s.steth)
	s.T().Logf("\tApprove %s to itself (gas used %d), transferSharesFrom tx %s (block %d, gas used %d)", approved, approveGas, hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tAllowance %s -> %s: charged %s = Transfer value; getPooledEthByShares (rounded down, as v4.1.0 charges) gives %s at block-1", allowanceBefore, allowanceAfter, transfers[0].Value, charge)
	s.T().Logf("\tActor shares %s -> %s, helper %s -> %s", senderBefore, senderAfter, helperBefore, helperAfter)
}
