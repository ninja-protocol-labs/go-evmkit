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

type WstETHSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	StETHHex            string
	WstETHHex           string
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	WrapAmount          *big.Int
	HelperLabel         string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	actor     *types.Address
	helperKey *types.PrivateKey
	helper    *types.Address
	steth     *types.Address
	wsteth    *types.Address

	l *Lido
	w *WstETH
}

func TestWstETHSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Lido.WstETH == "" {
		t.Skip("testenv: no wstETH configured for this network")
	}

	suite.Run(t, &WstETHSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		StETHHex:            c.Addresses.Protocol.Lido.StETH,
		WstETHHex:           c.Addresses.Protocol.Lido.WstETH,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		WrapAmount:          big.NewInt(500_000_000_000_000),
		HelperLabel:         "lido transferShares recipient",
	})
}

func (s *WstETHSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.l = NewLido(s.client)
	s.w = NewWstETH(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.helperKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(append(s.key.Bytes(), []byte(s.HelperLabel)...)).Bytes())
	s.Require().NoError(err)
	s.helper = core.PubkeyToAddress(s.helperKey.PublicKey())

	s.steth, err = types.NewAddressFromHex(s.StETHHex)
	s.Require().NoError(err)
	s.wsteth, err = types.NewAddressFromHex(s.WstETHHex)
	s.Require().NoError(err)
}

func (s *WstETHSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *WstETHSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	req := NewWstETHRequest(s.wsteth)
	oneEther := big.NewInt(1_000_000_000_000_000_000)

	wrapped, err := s.w.StETH(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(wrapped.Equal(s.steth))
	symbol, err := s.w.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.wsteth))
	s.Require().NoError(err)
	s.Require().Equal("wstETH", symbol)
	name, err := s.w.Name(s.ctx, opts, erc20.NewNameRequest(s.wsteth))
	s.Require().NoError(err)
	decimals, err := s.w.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.wsteth))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)
	separator, err := s.w.DomainSeparator(s.ctx, opts, erc2612.NewDomainSeparatorRequest(s.wsteth))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(eip712.NewDomain(name, "1", big.NewInt(int64(s.ChainID)), s.wsteth, nil))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(local))

	perToken, err := s.w.StEthPerToken(s.ctx, opts, req)
	s.Require().NoError(err)
	perStEth, err := s.w.TokensPerStEth(s.ctx, opts, req)
	s.Require().NoError(err)
	pooledPerShare, err := s.l.GetPooledEthByShares(s.ctx, opts, NewSharesRequest(s.steth, oneEther))
	s.Require().NoError(err)
	sharesPerEther, err := s.l.GetSharesByPooledEth(s.ctx, opts, NewPooledEthRequest(s.steth, oneEther))
	s.Require().NoError(err)
	s.Require().Zero(perToken.Cmp(pooledPerShare))
	s.Require().Zero(perStEth.Cmp(sharesPerEther))

	wst, err := s.w.GetWstETHByStETH(s.ctx, opts, NewWrapRequest(s.wsteth, s.WrapAmount))
	s.Require().NoError(err)
	shares, err := s.l.GetSharesByPooledEth(s.ctx, opts, NewPooledEthRequest(s.steth, s.WrapAmount))
	s.Require().NoError(err)
	s.Require().Zero(wst.Cmp(shares))
	st, err := s.w.GetStETHByWstETH(s.ctx, opts, NewUnwrapRequest(s.wsteth, wst))
	s.Require().NoError(err)
	back, err := s.l.GetPooledEthByShares(s.ctx, opts, NewSharesRequest(s.steth, wst))
	s.Require().NoError(err)
	s.Require().Zero(st.Cmp(back))
	s.Require().LessOrEqual(st.Cmp(s.WrapAmount), 0)
	s.Require().LessOrEqual(new(big.Int).Sub(s.WrapAmount, st).Int64(), int64(1))

	supply, err := s.w.TotalSupply(s.ctx, opts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	backing, err := s.l.SharesOf(s.ctx, opts, NewSharesOfRequest(s.steth, s.wsteth))
	s.Require().NoError(err)
	s.Require().LessOrEqual(supply.Cmp(backing), 0)

	s.T().Logf("WstETH %s Test01ReadMethods Result at block %s", s.wsteth, head)
	s.T().Logf("\t%s (%s), wraps %s, separator %s matches the local %q version 1 hash", symbol, name, wrapped, separator, name)
	s.T().Logf("\tstEthPerToken %s = getPooledEthByShares(1e18), tokensPerStEth %s = getSharesByPooledEth(1e18)", perToken, perStEth)
	s.T().Logf("\t%s stETH -> %s wstETH -> %s stETH; both conversions floor, so the round trip may lose 1 wei", s.WrapAmount, wst, st)
	s.T().Logf("\tSupply %s wstETH backed by %s stETH shares held by the contract (unwrap rounding leaves dust)", supply, backing)
}

func (s *WstETHSuite) Test02WrapZeroReverts() {
	signed, err := s.w.Wrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewWrapRequest(s.wsteth, big.NewInt(0)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrZeroAmount)

	s.T().Logf("WstETH %s Test02WrapZeroReverts Result", s.wsteth)
	s.T().Logf("\tError: %v", err)
}

func (s *WstETHSuite) Test03WrapWithoutAllowanceReverts() {
	allowance, err := s.l.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.steth, s.actor, s.wsteth))
	s.Require().NoError(err)
	amount := new(big.Int).Add(allowance, big.NewInt(1))
	if amount.BitLen() > 256 {
		s.T().Skipf("actor %s gave wstETH an unlimited stETH allowance", s.actor)
	}

	signed, err := s.w.Wrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewWrapRequest(s.wsteth, amount))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)

	s.T().Logf("WstETH %s Test03WrapWithoutAllowanceReverts Result", s.wsteth)
	s.T().Logf("\tstETH allowance %s, wrap %s", allowance, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *WstETHSuite) Test04UnwrapZeroReverts() {
	signed, err := s.w.Unwrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnwrapRequest(s.wsteth, big.NewInt(0)))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrZeroAmount)

	s.T().Logf("WstETH %s Test04UnwrapZeroReverts Result", s.wsteth)
	s.T().Logf("\tError: %v", err)
}

func (s *WstETHSuite) Test05UnwrapOverBalanceReverts() {
	balance, err := s.w.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	amount := new(big.Int).Add(balance, big.NewInt(1))

	signed, err := s.w.Unwrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnwrapRequest(s.wsteth, amount))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientBalance)

	s.T().Logf("WstETH %s Test05UnwrapOverBalanceReverts Result", s.wsteth)
	s.T().Logf("\tBalance: %s, unwrap %s", balance, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *WstETHSuite) Test06PermitExpiredDeadlineReverts() {
	name, err := s.w.Name(s.ctx, nil, erc20.NewNameRequest(s.wsteth))
	s.Require().NoError(err)
	nonce, err := s.w.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(1)
	sig, err := erc2612.NewPermit(s.actor, s.helper, big.NewInt(1), nonce, deadline).Sign(eip712.NewDomain(name, "1", big.NewInt(int64(s.ChainID)), s.wsteth, nil), s.key)
	s.Require().NoError(err)

	signed, err := s.w.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.wsteth, s.actor, s.helper, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(MapRevertError(err), erc2612.ErrExpiredSignature)

	s.T().Logf("WstETH %s Test06PermitExpiredDeadlineReverts Result", s.wsteth)
	s.T().Logf("\tNonce %s, deadline %s", nonce, deadline)
	s.T().Logf("\tError: %v", MapRevertError(err))
}

func (s *WstETHSuite) Test07PermitWrongSignerReverts() {
	name, err := s.w.Name(s.ctx, nil, erc20.NewNameRequest(s.wsteth))
	s.Require().NoError(err)
	nonce, err := s.w.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.helper, big.NewInt(1), nonce, deadline).Sign(eip712.NewDomain(name, "1", big.NewInt(int64(s.ChainID)), s.wsteth, nil), s.helperKey)
	s.Require().NoError(err)

	signed, err := s.w.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.wsteth, s.actor, s.helper, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(MapRevertError(err), erc2612.ErrInvalidSigner)

	s.T().Logf("WstETH %s Test07PermitWrongSignerReverts Result", s.wsteth)
	s.T().Logf("\tOwner %s, signed by helper %s", s.actor, s.helper)
	s.T().Logf("\tError: %v", MapRevertError(err))
}

func (s *WstETHSuite) Test08SubmitForWrap() {
	balance, err := s.l.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	need := new(big.Int).Add(s.WrapAmount, big.NewInt(2))
	if balance.Cmp(need) >= 0 {
		s.T().Skipf("actor %s already holds %s stETH wei, wrap needs %s", s.actor, balance, need)
	}
	amount := new(big.Int).Add(new(big.Int).Sub(need, balance), big.NewInt(2))

	signed, err := s.l.Submit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewSubmitRequest(s.steth, s.actor, amount))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "submit transaction reverted")
	submitted, err := ExtractSubmitted(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(submitted, 1)
	s.Require().Zero(submitted[0].Amount.Cmp(amount))
	after, err := s.l.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(after.Cmp(need), 0)

	s.T().Logf("WstETH %s Test08SubmitForWrap Result", s.wsteth)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tStaked %s wei (2 wei margin for share rounding), stETH %s -> %s, wrap needs %s", amount, balance, after, need)
}

func (s *WstETHSuite) Test09PermitAndWrap() {
	domain, err := s.l.EIP712Domain(s.ctx, nil, NewLidoRequest(s.steth))
	s.Require().NoError(err)
	nonce, err := s.l.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.steth, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.wsteth, s.WrapAmount, nonce, deadline).Sign(domain, s.key)
	s.Require().NoError(err)

	signed, err := s.l.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.steth, s.actor, s.wsteth, s.WrapAmount, deadline, sig))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "permit transaction reverted")
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Contract.Equal(s.steth))
	s.Require().True(approvals[0].Owner.Equal(s.actor))
	s.Require().True(approvals[0].Spender.Equal(s.wsteth))
	s.Require().Zero(approvals[0].Value.Cmp(s.WrapAmount))
	nonceAfter, err := s.l.Nonces(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc2612.NewNoncesRequest(s.steth, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(nonceAfter, nonce).Cmp(big.NewInt(1)))
	permitGas := receipt.GasUsed

	signed, err = s.w.Wrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewWrapRequest(s.wsteth, s.WrapAmount))
	s.Require().NoError(err)
	hash, err = signed.Hash()
	s.Require().NoError(err)
	receipt, err = tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "wrap transaction reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.w.CallWrap(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewWrapRequest(s.wsteth, s.WrapAmount))
	s.Require().NoError(err)
	quote, err := s.w.GetWstETHByStETH(s.ctx, beforeOpts, NewWrapRequest(s.wsteth, s.WrapAmount))
	s.Require().NoError(err)
	wstBefore, err := s.w.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	wstAfter, err := s.w.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	stBefore, err := s.l.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	stAfter, err := s.l.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	supplyBefore, err := s.w.TotalSupply(s.ctx, beforeOpts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	supplyAfter, err := s.w.TotalSupply(s.ctx, afterOpts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	allowanceAfter, err := s.l.Allowance(s.ctx, afterOpts, erc20.NewAllowanceRequest(s.steth, s.actor, s.wsteth))
	s.Require().NoError(err)

	minted := new(big.Int).Sub(wstAfter, wstBefore)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 2)
	s.Require().True(transfers[0].Contract.Equal(s.wsteth))
	s.Require().True(transfers[0].From.IsZero())
	s.Require().True(transfers[0].To.Equal(s.actor))
	s.Require().Zero(transfers[0].Value.Cmp(minted))
	s.Require().True(transfers[1].Contract.Equal(s.steth))
	s.Require().True(transfers[1].From.Equal(s.actor))
	s.Require().True(transfers[1].To.Equal(s.wsteth))
	s.Require().Zero(transfers[1].Value.Cmp(s.WrapAmount))
	moved, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moved, 1)
	s.Require().Zero(moved[0].SharesValue.Cmp(minted))

	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(preview, minted)).Int64(), int64(1))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(quote, minted)).Int64(), int64(1))
	s.Require().Zero(new(big.Int).Sub(supplyAfter, supplyBefore).Cmp(minted))
	s.Require().Zero(allowanceAfter.Sign())
	stDelta := new(big.Int).Sub(stBefore, stAfter)
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(stDelta, s.WrapAmount)).Int64(), int64(1))

	s.T().Logf("WstETH %s Test09PermitAndWrap Result", s.wsteth)
	s.T().Logf("\tPermit gas used %d, nonce %s -> %s, Approval %s to %s", permitGas, nonce, nonceAfter, approvals[0].Value, approvals[0].Spender)
	s.T().Logf("\tWrap tx %s (block %d, gas used %d), allowance left %s", hash, receipt.BlockNumber, receipt.GasUsed, allowanceAfter)
	s.T().Logf("\tMinted %s wstETH; preview %s and quote %s at block-1 (earlier txs in the block can move the share rate by 1 through rounding)", minted, preview, quote)
	s.T().Logf("\tstETH %s -> %s (delta %s: two balance floors move it by up to 1), supply %s -> %s", stBefore, stAfter, stDelta, supplyBefore, supplyAfter)
}

func (s *WstETHSuite) Test10Unwrap() {
	balance, err := s.w.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)
	if balance.Sign() == 0 {
		s.T().Skipf("actor %s holds no wstETH", s.actor)
	}

	signed, err := s.w.Unwrap(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnwrapRequest(s.wsteth, balance))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unwrap transaction reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.w.CallUnwrap(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), NewUnwrapRequest(s.wsteth, balance))
	s.Require().NoError(err)
	stBefore, err := s.l.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	stAfter, err := s.l.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	sharesBefore, err := s.l.SharesOf(s.ctx, beforeOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.l.SharesOf(s.ctx, afterOpts, NewSharesOfRequest(s.steth, s.actor))
	s.Require().NoError(err)
	supplyBefore, err := s.w.TotalSupply(s.ctx, beforeOpts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	supplyAfter, err := s.w.TotalSupply(s.ctx, afterOpts, erc20.NewTotalSupplyRequest(s.wsteth))
	s.Require().NoError(err)
	left, err := s.w.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.wsteth, s.actor))
	s.Require().NoError(err)

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 2)
	s.Require().True(transfers[0].Contract.Equal(s.wsteth))
	s.Require().True(transfers[0].From.Equal(s.actor))
	s.Require().True(transfers[0].To.IsZero())
	s.Require().Zero(transfers[0].Value.Cmp(balance))
	s.Require().True(transfers[1].Contract.Equal(s.steth))
	s.Require().True(transfers[1].From.Equal(s.wsteth))
	s.Require().True(transfers[1].To.Equal(s.actor))
	moved, err := ExtractTransferShares(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(moved, 1)
	s.Require().True(moved[0].From.Equal(s.wsteth))
	s.Require().True(moved[0].To.Equal(s.actor))

	received := new(big.Int).Sub(stAfter, stBefore)
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(preview, transfers[1].Value)).Int64(), int64(1))
	s.Require().LessOrEqual(new(big.Int).Abs(new(big.Int).Sub(received, transfers[1].Value)).Int64(), int64(1))
	s.Require().LessOrEqual(moved[0].SharesValue.Cmp(balance), 0)
	s.Require().LessOrEqual(new(big.Int).Sub(balance, moved[0].SharesValue).Int64(), int64(1))
	s.Require().Zero(new(big.Int).Sub(sharesAfter, sharesBefore).Cmp(moved[0].SharesValue))
	s.Require().Zero(new(big.Int).Sub(supplyBefore, supplyAfter).Cmp(balance))
	s.Require().Zero(left.Sign())

	s.T().Logf("WstETH %s Test10Unwrap Result", s.wsteth)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tBurned %s wstETH, supply %s -> %s, wstETH left %s", balance, supplyBefore, supplyAfter, left)
	s.T().Logf("\tReceived %s stETH (Transfer %s, preview %s at block-1); unwrap sends getPooledEthByShares, which the stETH transfer turns back into shares rounded down", received, transfers[1].Value, preview)
	s.T().Logf("\tShares back %s of %s (the round trip loses up to 1), shares %s -> %s", moved[0].SharesValue, balance, sharesBefore, sharesAfter)
}
