package ethena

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
	uniswapv3 "github.com/ninja-protocol-labs/go-evmkit/protocols/uniswap/v3"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc2612"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type StakedUSDeSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	USDeHex             string
	StakedUSDeHex       string
	SiloHex             string
	SwapTokenHex        string
	SwapRouterHex       string
	SwapFee             *big.Int
	SwapAmount          *big.Int
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	DepositAmount       *big.Int
	MintShares          *big.Int
	WithdrawAmount      *big.Int
	HelperLabel         string

	ctx    context.Context
	cancel context.CancelFunc

	client     rpc.Client
	key        *types.PrivateKey
	actor      *types.Address
	helperKey  *types.PrivateKey
	helper     *types.Address
	usde       *types.Address
	susde      *types.Address
	silo       *types.Address
	swapToken  *types.Address
	swapRouter *types.Address

	token  *erc2612.ERC2612
	s      *StakedUSDe
	router *uniswapv3.Router
}

func TestStakedUSDeSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Ethena.StakedUSDe == "" {
		t.Skip("testenv: no sUSDe configured for this network")
	}

	suite.Run(t, &StakedUSDeSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		USDeHex:             c.Addresses.Protocol.Ethena.USDe,
		StakedUSDeHex:       c.Addresses.Protocol.Ethena.StakedUSDe,
		SiloHex:             c.Addresses.Protocol.Ethena.Silo,
		SwapTokenHex:        c.Addresses.Protocol.Ethena.SwapToken,
		SwapRouterHex:       c.Addresses.Protocol.Uniswap.V3.Router,
		SwapFee:             big.NewInt(100),
		SwapAmount:          big.NewInt(2_000_000),
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      3 * time.Minute,
		DepositAmount:       big.NewInt(1_000_000_000_000_000_000),
		MintShares:          big.NewInt(300_000_000_000_000_000),
		WithdrawAmount:      big.NewInt(500_000_000_000_000_000),
		HelperLabel:         "ethena permit spender",
	})
}

func (s *StakedUSDeSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.token = erc2612.New(s.client)
	s.s = NewStakedUSDe(s.client)
	s.router = uniswapv3.NewRouter(s.client)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.actor = core.PubkeyToAddress(s.key.PublicKey())
	s.helperKey, err = types.NewPrivateKeyFromBytes(core.Keccak256(append(s.key.Bytes(), []byte(s.HelperLabel)...)).Bytes())
	s.Require().NoError(err)
	s.helper = core.PubkeyToAddress(s.helperKey.PublicKey())

	s.usde, err = types.NewAddressFromHex(s.USDeHex)
	s.Require().NoError(err)
	s.susde, err = types.NewAddressFromHex(s.StakedUSDeHex)
	s.Require().NoError(err)
	s.silo, err = types.NewAddressFromHex(s.SiloHex)
	s.Require().NoError(err)
	s.swapToken, err = types.NewAddressFromHex(s.SwapTokenHex)
	s.Require().NoError(err)
	s.swapRouter, err = types.NewAddressFromHex(s.SwapRouterHex)
	s.Require().NoError(err)
}

func (s *StakedUSDeSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *StakedUSDeSuite) Test01ReadMethods() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)
	req := NewStakedVaultRequest(s.susde)
	oneShare := big.NewInt(1_000_000_000_000_000_000)

	asset, err := s.s.Asset(s.ctx, opts, erc4626.NewAssetRequest(s.susde))
	s.Require().NoError(err)
	s.Require().True(asset.Equal(s.usde))
	silo, err := s.s.Silo(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().True(silo.Equal(s.silo))
	symbol, err := s.s.Symbol(s.ctx, opts, erc20.NewSymbolRequest(s.susde))
	s.Require().NoError(err)
	s.Require().Equal("sUSDe", symbol)
	decimals, err := s.s.Decimals(s.ctx, opts, erc20.NewDecimalsRequest(s.susde))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)
	separator, err := s.s.DomainSeparator(s.ctx, opts, erc2612.NewDomainSeparatorRequest(s.susde))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(eip712.NewDomain("sUSDe", "1", big.NewInt(int64(s.ChainID)), s.susde, nil))
	s.Require().NoError(err)
	s.Require().True(separator.Equal(local))

	duration, err := s.s.CooldownDuration(s.ctx, opts, req)
	s.Require().NoError(err)
	maxDuration, err := s.s.MaxCooldownDuration(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Equal("7776000", maxDuration.String())
	s.Require().LessOrEqual(duration.Cmp(maxDuration), 0)

	totalAssets, err := s.s.TotalAssets(s.ctx, opts, erc4626.NewTotalAssetsRequest(s.susde))
	s.Require().NoError(err)
	unvested, err := s.s.GetUnvestedAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	held, err := s.token.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.usde, s.susde))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(totalAssets, unvested).Cmp(held))
	vesting, err := s.s.VestingAmount(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().LessOrEqual(unvested.Cmp(vesting), 0)
	lastDistribution, err := s.s.LastDistributionTimestamp(s.ctx, opts, req)
	s.Require().NoError(err)
	s.Require().Positive(lastDistribution.Sign())

	perShare, err := s.s.ConvertToAssets(s.ctx, opts, erc4626.NewConvertToAssetsRequest(s.susde, oneShare))
	s.Require().NoError(err)
	s.Require().Positive(perShare.Cmp(oneShare))
	cooldown, err := s.s.Cooldowns(s.ctx, opts, NewCooldownsRequest(s.susde, s.actor))
	s.Require().NoError(err)
	usdeBalance, err := s.token.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.usde, s.actor))
	s.Require().NoError(err)
	shares, err := s.s.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)

	s.T().Logf("StakedUSDe %s Test01ReadMethods Result at block %s", s.susde, head)
	s.T().Logf("\t%s over %s, silo %s, separator %s matches the local \"sUSDe\" version 1 hash", symbol, asset, silo, separator)
	s.T().Logf("\tCooldown %ss (max %ss): %s", duration, maxDuration, map[bool]string{true: "withdraw and redeem open", false: "cooldownAssets and cooldownShares open"}[duration.Sign() == 0])
	s.T().Logf("\tTotal assets %s + unvested %s = USDe held %s; vesting %s since %s", totalAssets, unvested, held, vesting, lastDistribution)
	s.T().Logf("\t1 sUSDe = %s USDe wei", perShare)
	s.T().Logf("\tActor %s: USDe %s, sUSDe %s, cooldown end %s amount %s", s.actor, usdeBalance, shares, cooldown.CooldownEnd, cooldown.UnderlyingAmount)
}

func (s *StakedUSDeSuite) Test02PreviewsAndLimits() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithBlock(head)

	previewDeposit, err := s.s.PreviewDeposit(s.ctx, opts, erc4626.NewPreviewDepositRequest(s.susde, s.DepositAmount))
	s.Require().NoError(err)
	toShares, err := s.s.ConvertToShares(s.ctx, opts, erc4626.NewConvertToSharesRequest(s.susde, s.DepositAmount))
	s.Require().NoError(err)
	s.Require().Zero(previewDeposit.Cmp(toShares))
	previewMint, err := s.s.PreviewMint(s.ctx, opts, erc4626.NewPreviewMintRequest(s.susde, s.MintShares))
	s.Require().NoError(err)
	toAssets, err := s.s.ConvertToAssets(s.ctx, opts, erc4626.NewConvertToAssetsRequest(s.susde, s.MintShares))
	s.Require().NoError(err)
	s.Require().LessOrEqual(ops.BigSub(previewMint, toAssets).Uint64(), uint64(1))
	previewRedeem, err := s.s.PreviewRedeem(s.ctx, opts, erc4626.NewPreviewRedeemRequest(s.susde, s.MintShares))
	s.Require().NoError(err)
	s.Require().Zero(previewRedeem.Cmp(toAssets))
	previewWithdraw, err := s.s.PreviewWithdraw(s.ctx, opts, erc4626.NewPreviewWithdrawRequest(s.susde, s.WithdrawAmount))
	s.Require().NoError(err)
	withdrawShares, err := s.s.ConvertToShares(s.ctx, opts, erc4626.NewConvertToSharesRequest(s.susde, s.WithdrawAmount))
	s.Require().NoError(err)
	s.Require().LessOrEqual(ops.BigSub(previewWithdraw, withdrawShares).Uint64(), uint64(1))

	maxDeposit, err := s.s.MaxDeposit(s.ctx, opts, erc4626.NewMaxDepositRequest(s.susde, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(maxDeposit.Cmp(ops.MaxUint(256)))
	maxRedeem, err := s.s.MaxRedeem(s.ctx, opts, erc4626.NewMaxRedeemRequest(s.susde, s.actor))
	s.Require().NoError(err)
	shares, err := s.s.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(maxRedeem.Cmp(shares))

	s.T().Logf("StakedUSDe %s Test02PreviewsAndLimits Result at block %s", s.susde, head)
	s.T().Logf("\tpreviewDeposit(%s) = convertToShares = %s (floor)", s.DepositAmount, previewDeposit)
	s.T().Logf("\tpreviewMint(%s) = %s, convertToAssets = previewRedeem = %s (mint rounds up)", s.MintShares, previewMint, toAssets)
	s.T().Logf("\tpreviewWithdraw(%s) = %s, convertToShares = %s (withdraw rounds up)", s.WithdrawAmount, previewWithdraw, withdrawShares)
	s.T().Logf("\tmaxDeposit(actor) is uint256 max, maxRedeem(actor) %s = balance", maxRedeem)
}

func (s *StakedUSDeSuite) Test03CallsMapReverts() {
	var head string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("head", &head)))
	opts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(head)
	duration, err := s.s.CooldownDuration(s.ctx, bind.NewCallOptions().WithBlock(head), NewStakedVaultRequest(s.susde))
	s.Require().NoError(err)

	_, zeroErr := s.s.CallDeposit(s.ctx, opts, erc4626.NewDepositRequest(s.susde, big.NewInt(0), s.actor))
	s.Require().ErrorIs(zeroErr, ErrInvalidAmount)

	allowance, err := s.token.Allowance(s.ctx, bind.NewCallOptions().WithBlock(head), erc20.NewAllowanceRequest(s.usde, s.actor, s.susde))
	s.Require().NoError(err)
	over := new(big.Int).Add(allowance, s.DepositAmount)
	_, allowanceErr := s.s.CallDeposit(s.ctx, opts, erc4626.NewDepositRequest(s.susde, over, s.actor))
	s.Require().ErrorIs(allowanceErr, erc20.ErrInsufficientAllowance)

	var closedErr error
	if duration.Sign() == 0 {
		_, closedErr = s.s.CallCooldownShares(s.ctx, opts, NewCooldownSharesRequest(s.susde, big.NewInt(1)))
	} else {
		_, closedErr = s.s.CallRedeem(s.ctx, opts, erc4626.NewRedeemRequest(s.susde, big.NewInt(1), s.actor, s.actor))
	}
	s.Require().ErrorIs(closedErr, ErrOperationNotAllowed)

	_, overErr := s.s.CallWithdraw(s.ctx, opts, erc4626.NewWithdrawRequest(s.susde, s.DepositAmount, s.actor, s.actor))
	if duration.Sign() == 0 {
		s.Require().ErrorIs(overErr, erc4626.ErrExceededMaxWithdraw)
	} else {
		s.Require().ErrorIs(overErr, ErrOperationNotAllowed)
	}

	unstakeErr := s.s.CallUnstake(s.ctx, opts, NewUnstakeRequest(s.susde, s.actor))

	s.T().Logf("StakedUSDe %s Test03CallsMapReverts Result at block %s (cooldown %ss)", s.susde, head, duration)
	s.T().Logf("\tDeposit 0: %v", zeroErr)
	s.T().Logf("\tDeposit %s over allowance %s: %v", over, allowance, allowanceErr)
	s.T().Logf("\tPath the cooldown setting closes: %v", closedErr)
	s.T().Logf("\tWithdraw %s: %v", s.DepositAmount, overErr)
	s.T().Logf("\tUnstake of the actor's cooldown: %v (an empty cooldown pays 0)", unstakeErr)
}

func (s *StakedUSDeSuite) Test04DepositZeroReverts() {
	signed, err := s.s.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewDepositRequest(s.susde, big.NewInt(0), s.actor))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrInvalidAmount)

	s.T().Logf("StakedUSDe %s Test04DepositZeroReverts Result", s.susde)
	s.T().Logf("\tError: %v", err)
}

func (s *StakedUSDeSuite) Test05DepositWithoutAllowanceReverts() {
	allowance, err := s.token.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.usde, s.actor, s.susde))
	s.Require().NoError(err)
	amount := ops.BigAdd(allowance, s.DepositAmount)
	if !ops.IsUint(amount, 256) {
		s.T().Skipf("actor %s gave sUSDe an unlimited USDe allowance", s.actor)
	}

	signed, err := s.s.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewDepositRequest(s.susde, amount, s.actor))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)

	s.T().Logf("StakedUSDe %s Test05DepositWithoutAllowanceReverts Result", s.susde)
	s.T().Logf("\tUSDe allowance %s, deposit %s", allowance, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *StakedUSDeSuite) Test06RedeemOverBalanceReverts() {
	duration, err := s.s.CooldownDuration(s.ctx, nil, NewStakedVaultRequest(s.susde))
	s.Require().NoError(err)
	shares, err := s.s.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	amount := ops.BigAdd(shares, big.NewInt(1))

	signed, err := s.s.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewRedeemRequest(s.susde, amount, s.actor, s.actor))
	s.Require().Nil(signed)
	if duration.Sign() == 0 {
		s.Require().ErrorIs(err, erc4626.ErrExceededMaxRedeem)
	} else {
		s.Require().ErrorIs(err, ErrOperationNotAllowed)
	}

	s.T().Logf("StakedUSDe %s Test06RedeemOverBalanceReverts Result (cooldown %ss)", s.susde, duration)
	s.T().Logf("\tBalance %s, redeem %s", shares, amount)
	s.T().Logf("\tError: %v", err)
}

func (s *StakedUSDeSuite) Test07ClosedExitPathReverts() {
	duration, err := s.s.CooldownDuration(s.ctx, nil, NewStakedVaultRequest(s.susde))
	s.Require().NoError(err)

	var signed core.Transaction
	if duration.Sign() == 0 {
		signed, err = s.s.CooldownAssets(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCooldownAssetsRequest(s.susde, big.NewInt(1)))
	} else {
		signed, err = s.s.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewWithdrawRequest(s.susde, big.NewInt(1), s.actor, s.actor))
	}
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrOperationNotAllowed)

	s.T().Logf("StakedUSDe %s Test07ClosedExitPathReverts Result (cooldown %ss)", s.susde, duration)
	s.T().Logf("\tError: %v", err)
}

func (s *StakedUSDeSuite) Test08PermitExpiredDeadlineReverts() {
	nonce, err := s.s.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.susde, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(1)
	sig, err := erc2612.NewPermit(s.actor, s.helper, big.NewInt(1), nonce, deadline).Sign(eip712.NewDomain("sUSDe", "1", big.NewInt(int64(s.ChainID)), s.susde, nil), s.key)
	s.Require().NoError(err)

	signed, err := s.s.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.susde, s.actor, s.helper, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(MapRevertError(err), erc2612.ErrExpiredSignature)

	s.T().Logf("StakedUSDe %s Test08PermitExpiredDeadlineReverts Result", s.susde)
	s.T().Logf("\tNonce %s, deadline %s", nonce, deadline)
	s.T().Logf("\tError: %v", MapRevertError(err))
}

func (s *StakedUSDeSuite) Test09PermitWrongSignerReverts() {
	nonce, err := s.s.Nonces(s.ctx, nil, erc2612.NewNoncesRequest(s.susde, s.actor))
	s.Require().NoError(err)
	deadline := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := erc2612.NewPermit(s.actor, s.helper, big.NewInt(1), nonce, deadline).Sign(eip712.NewDomain("sUSDe", "1", big.NewInt(int64(s.ChainID)), s.susde, nil), s.helperKey)
	s.Require().NoError(err)

	signed, err := s.s.Permit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc2612.NewPermitRequest(s.susde, s.actor, s.helper, big.NewInt(1), deadline, sig))
	s.Require().Nil(signed)
	s.Require().ErrorIs(MapRevertError(err), erc2612.ErrInvalidSigner)

	s.T().Logf("StakedUSDe %s Test09PermitWrongSignerReverts Result", s.susde)
	s.T().Logf("\tOwner %s, signed by helper %s", s.actor, s.helper)
	s.T().Logf("\tError: %v", MapRevertError(err))
}

func (s *StakedUSDeSuite) Test10SwapForDeposit() {
	previewMint, err := s.s.PreviewMint(s.ctx, nil, erc4626.NewPreviewMintRequest(s.susde, s.MintShares))
	s.Require().NoError(err)
	need := ops.BigAdd(s.DepositAmount, ops.BigQuo(ops.BigMul(previewMint, big.NewInt(101)), big.NewInt(100)))
	balance, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.usde, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(need) >= 0 {
		s.T().Skipf("actor %s already holds %s USDe wei, the deposit and mint need %s", s.actor, balance, need)
	}

	allowance, err := s.token.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.swapToken, s.actor, s.swapRouter))
	s.Require().NoError(err)
	approveFee := new(big.Int)
	if allowance.Cmp(s.SwapAmount) < 0 {
		signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.swapToken, s.swapRouter, s.SwapAmount))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "swap token approve reverted")
		approveFee = ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	}

	quote, err := s.router.CallExactInputSingle(s.ctx, bind.NewCallOptions().WithFrom(s.actor), uniswapv3.NewExactInputSingleRequest(s.swapRouter, uniswapv3.NewExactInputSingleParams(s.swapToken, s.usde, s.SwapFee, s.actor, s.SwapAmount, big.NewInt(0), big.NewInt(0)), nil))
	s.Require().NoError(err)
	minOut := ops.BigQuo(ops.BigMul(quote, big.NewInt(99)), big.NewInt(100))
	s.Require().GreaterOrEqual(ops.BigAdd(balance, minOut).Cmp(need), 0, "swap of %s would not cover %s", s.SwapAmount, need)

	signed, err := s.router.ExactInputSingle(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), uniswapv3.NewExactInputSingleRequest(s.swapRouter, uniswapv3.NewExactInputSingleParams(s.swapToken, s.usde, s.SwapFee, s.actor, s.SwapAmount, minOut, big.NewInt(0)), nil))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "swap reverted")
	after, err := s.token.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.usde, s.actor))
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(ops.BigSub(after, balance).Cmp(minOut), 0)
	s.Require().GreaterOrEqual(after.Cmp(need), 0)

	s.T().Logf("StakedUSDe %s Test10SwapForDeposit Result", s.susde)
	s.T().Logf("\tApprove fee %s wei (0 when the allowance already covered it)", approveFee)
	s.T().Logf("\tSwap tx %s (block %d, gas used %d, fee %s wei): %s of %s -> %s USDe wei, quote %s, min %s", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)), s.SwapAmount, s.swapToken, ops.BigSub(after, balance), quote, minOut)
	s.T().Logf("\tUSDe %s -> %s, the deposit and mint need %s", balance, after, need)
}

func (s *StakedUSDeSuite) Test11Deposit() {
	previewMint, err := s.s.PreviewMint(s.ctx, nil, erc4626.NewPreviewMintRequest(s.susde, s.MintShares))
	s.Require().NoError(err)
	budget := ops.BigAdd(s.DepositAmount, ops.BigQuo(ops.BigMul(previewMint, big.NewInt(101)), big.NewInt(100)))
	balance, err := s.token.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.usde, s.actor))
	s.Require().NoError(err)
	if balance.Cmp(budget) < 0 {
		s.T().Skipf("actor %s holds %s USDe wei, the deposit and mint need %s", s.actor, balance, budget)
	}

	allowance, err := s.token.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.usde, s.actor, s.susde))
	s.Require().NoError(err)
	approveFee := new(big.Int)
	if allowance.Cmp(budget) < 0 {
		signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.usde, s.susde, budget))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "USDe approve reverted")
		approveFee = ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	}

	signed, err := s.s.Deposit(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewDepositRequest(s.susde, s.DepositAmount, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	beforeOpts := bind.NewCallOptions().WithBlock(beforeBlock)
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	preview, err := s.s.CallDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), erc4626.NewDepositRequest(s.susde, s.DepositAmount, s.actor))
	s.Require().NoError(err)
	sharesBefore, err := s.s.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	sharesAfter, err := s.s.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	usdeBefore, err := s.token.BalanceOf(s.ctx, beforeOpts, erc20.NewBalanceOfRequest(s.usde, s.actor))
	s.Require().NoError(err)
	usdeAfter, err := s.token.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.usde, s.actor))
	s.Require().NoError(err)

	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.susde))
	s.Require().True(deposits[0].Sender.Equal(s.actor))
	s.Require().True(deposits[0].Owner.Equal(s.actor))
	s.Require().Zero(deposits[0].Assets.Cmp(s.DepositAmount))
	minted := deposits[0].Shares
	s.Require().Zero(ops.BigSub(sharesAfter, sharesBefore).Cmp(minted))
	s.Require().Zero(ops.BigSub(usdeBefore, usdeAfter).Cmp(s.DepositAmount))
	s.Require().LessOrEqual(minted.Cmp(preview), 0)
	s.Require().LessOrEqual(ops.BigMul(ops.BigSub(preview, minted), big.NewInt(1_000_000)).Cmp(preview), 0)

	s.T().Logf("StakedUSDe %s Test11Deposit Result", s.susde)
	s.T().Logf("\tApprove fee %s wei for a %s USDe budget (0 when the allowance already covered it)", approveFee, budget)
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tDeposited %s USDe for %s sUSDe; preview %s at block-1 (vesting rewards raise the share price every second)", s.DepositAmount, minted, preview)
	s.T().Logf("\tsUSDe %s -> %s, USDe %s -> %s", sharesBefore, sharesAfter, usdeBefore, usdeAfter)
}

func (s *StakedUSDeSuite) Test12Mint() {
	shares, err := s.s.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	if shares.Sign() == 0 {
		s.T().Skipf("actor %s holds no sUSDe, so Test11Deposit did not run", s.actor)
	}

	signed, err := s.s.Mint(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewMintRequest(s.susde, s.MintShares, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)

	preview, err := s.s.CallMint(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), erc4626.NewMintRequest(s.susde, s.MintShares, s.actor))
	s.Require().NoError(err)
	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().Zero(deposits[0].Shares.Cmp(s.MintShares))
	paid := deposits[0].Assets
	s.Require().GreaterOrEqual(paid.Cmp(preview), 0)
	s.Require().LessOrEqual(ops.BigMul(ops.BigSub(paid, preview), big.NewInt(1_000_000)).Cmp(preview), 0)
	sharesAfter, err := s.s.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(ops.BigSub(sharesAfter, shares).Cmp(s.MintShares))

	s.T().Logf("StakedUSDe %s Test12Mint Result", s.susde)
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tMinted %s sUSDe for %s USDe; preview %s at block-1", s.MintShares, paid, preview)
	s.T().Logf("\tsUSDe %s -> %s", shares, sharesAfter)
}

func (s *StakedUSDeSuite) Test13Withdraw() {
	duration, err := s.s.CooldownDuration(s.ctx, nil, NewStakedVaultRequest(s.susde))
	s.Require().NoError(err)
	if duration.Sign() != 0 {
		s.T().Skipf("cooldown is %ss, so withdraw is closed", duration)
	}
	maxWithdraw, err := s.s.MaxWithdraw(s.ctx, nil, erc4626.NewMaxWithdrawRequest(s.susde, s.actor))
	s.Require().NoError(err)
	if maxWithdraw.Cmp(s.WithdrawAmount) < 0 {
		s.T().Skipf("actor %s can withdraw %s USDe wei, the test takes %s", s.actor, maxWithdraw, s.WithdrawAmount)
	}

	signed, err := s.s.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewWithdrawRequest(s.susde, s.WithdrawAmount, s.actor, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)

	preview, err := s.s.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.actor).WithBlock(beforeBlock), erc4626.NewWithdrawRequest(s.susde, s.WithdrawAmount, s.actor, s.actor))
	s.Require().NoError(err)
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Sender.Equal(s.actor))
	s.Require().True(withdrawals[0].Receiver.Equal(s.actor))
	s.Require().True(withdrawals[0].Owner.Equal(s.actor))
	s.Require().Zero(withdrawals[0].Assets.Cmp(s.WithdrawAmount))
	burned := withdrawals[0].Shares
	s.Require().LessOrEqual(burned.Cmp(preview), 0)
	s.Require().LessOrEqual(ops.BigMul(ops.BigSub(preview, burned), big.NewInt(1_000_000)).Cmp(preview), 0)
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 2)

	s.T().Logf("StakedUSDe %s Test13Withdraw Result", s.susde)
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tWithdrew %s USDe for %s sUSDe; preview %s at block-1, max was %s", s.WithdrawAmount, burned, preview, maxWithdraw)
}

func (s *StakedUSDeSuite) Test14ExitRest() {
	duration, err := s.s.CooldownDuration(s.ctx, nil, NewStakedVaultRequest(s.susde))
	s.Require().NoError(err)
	shares, err := s.s.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	if shares.Sign() == 0 {
		s.T().Skipf("actor %s holds no sUSDe", s.actor)
	}

	var signed core.Transaction
	if duration.Sign() == 0 {
		signed, err = s.s.Redeem(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc4626.NewRedeemRequest(s.susde, shares, s.actor, s.actor))
	} else {
		signed, err = s.s.CooldownShares(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewCooldownSharesRequest(s.susde, shares))
	}
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "exit reverted")
	beforeOpts := bind.NewCallOptions().WithFrom(s.actor).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber - 1))
	afterOpts := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))

	var preview *big.Int
	if duration.Sign() == 0 {
		preview, err = s.s.CallRedeem(s.ctx, beforeOpts, erc4626.NewRedeemRequest(s.susde, shares, s.actor, s.actor))
	} else {
		preview, err = s.s.CallCooldownShares(s.ctx, beforeOpts, NewCooldownSharesRequest(s.susde, shares))
	}
	s.Require().NoError(err)
	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(withdrawals[0].Shares.Cmp(shares))
	s.Require().True(withdrawals[0].Owner.Equal(s.actor))
	paid := withdrawals[0].Assets
	s.Require().GreaterOrEqual(paid.Cmp(preview), 0)
	s.Require().LessOrEqual(ops.BigMul(ops.BigSub(paid, preview), big.NewInt(1_000_000)).Cmp(preview), 0)
	left, err := s.s.BalanceOf(s.ctx, afterOpts, erc20.NewBalanceOfRequest(s.susde, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	cooldown, err := s.s.Cooldowns(s.ctx, afterOpts, NewCooldownsRequest(s.susde, s.actor))
	s.Require().NoError(err)
	if duration.Sign() == 0 {
		s.Require().True(withdrawals[0].Receiver.Equal(s.actor))
	} else {
		s.Require().True(withdrawals[0].Receiver.Equal(s.silo))
		s.Require().GreaterOrEqual(cooldown.UnderlyingAmount.Cmp(paid), 0)
	}

	s.T().Logf("StakedUSDe %s Test14ExitRest Result (cooldown %ss)", s.susde, duration)
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\t%s sUSDe -> %s USDe to %s; preview %s at block-1", shares, paid, withdrawals[0].Receiver, preview)
	s.T().Logf("\tsUSDe left %s, cooldown end %s amount %s", left, cooldown.CooldownEnd, cooldown.UnderlyingAmount)
}

func (s *StakedUSDeSuite) Test15Unstake() {
	cooldown, err := s.s.Cooldowns(s.ctx, nil, NewCooldownsRequest(s.susde, s.actor))
	s.Require().NoError(err)
	if cooldown.UnderlyingAmount.Sign() == 0 {
		s.T().Skipf("actor %s has no cooldown to unstake", s.actor)
	}
	if err := s.s.CallUnstake(s.ctx, bind.NewCallOptions().WithFrom(s.actor), NewUnstakeRequest(s.susde, s.actor)); err != nil {
		s.Require().ErrorIs(err, ErrInvalidCooldown)
		s.T().Skipf("cooldown of %s USDe wei ends at %s: %v", cooldown.UnderlyingAmount, cooldown.CooldownEnd, err)
	}

	signed, err := s.s.Unstake(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewUnstakeRequest(s.susde, s.actor))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "unstake reverted")
	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].From.Equal(s.silo))
	s.Require().True(transfers[0].To.Equal(s.actor))
	s.Require().Zero(transfers[0].Value.Cmp(cooldown.UnderlyingAmount))
	after, err := s.s.Cooldowns(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), NewCooldownsRequest(s.susde, s.actor))
	s.Require().NoError(err)
	s.Require().Zero(after.UnderlyingAmount.Sign())

	s.T().Logf("StakedUSDe %s Test15Unstake Result", s.susde)
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei)", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.T().Logf("\tSilo paid %s USDe", transfers[0].Value)
}

func (s *StakedUSDeSuite) Test16RevokeAllowance() {
	allowance, err := s.token.Allowance(s.ctx, nil, erc20.NewAllowanceRequest(s.usde, s.actor, s.susde))
	s.Require().NoError(err)
	if allowance.Sign() == 0 {
		s.T().Skipf("actor %s has no USDe allowance to sUSDe left", s.actor)
	}

	signed, err := s.token.Approve(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewApproveRequest(s.usde, s.susde, big.NewInt(0)))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revoke reverted")
	after, err := s.token.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.usde, s.actor, s.susde))
	s.Require().NoError(err)
	s.Require().Zero(after.Sign())

	s.T().Logf("StakedUSDe %s Test16RevokeAllowance Result", s.susde)
	s.T().Logf("\tTx %s (block %d, gas used %d, fee %s wei), allowance %s -> 0", hash, receipt.BlockNumber, receipt.GasUsed, ops.BigMul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)), allowance)
}
