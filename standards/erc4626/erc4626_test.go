package erc4626

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/deploy"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC4626Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	AssetByteCode       string
	AssetConstructor    *abi.Function
	VaultByteCode       string
	VaultConstructor    *abi.Function
	Salt                *types.Hash
	MintValue           *big.Int
	DepositAmount       *big.Int
	DonationAmount      *big.Int
	MintShares          *big.Int
	WithdrawAmount      *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client  rpc.Client
	vault   *ERC4626
	assets  *erc20.ERC20
	key     *types.PrivateKey
	from    *types.Address
	spender *types.Address
	asset   *types.Address
	vaultAt *types.Address

	totalFee *big.Int
}

func TestERC4626Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC4626Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		AssetByteCode:       testenv.ERC20ByteCodeHex,
		AssetConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		VaultByteCode:       testenv.ERC4626ByteCodeHex,
		VaultConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.Address), nil),
		Salt:                core.Keccak256([]byte("go-evmkit-erc4626")),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
		DepositAmount:       new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		DonationAmount:      big.NewInt(333_333_333_333_333_333),
		MintShares:          big.NewInt(500_000_000_000_000_001),
		WithdrawAmount:      big.NewInt(123_456_789_012_345_679),
	})
}

func (s *ERC4626Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.vault = New(s.client)
	s.assets = erc20.New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	spenderKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.spender = core.PubkeyToAddress(spenderKey.PublicKey())
	var nativeHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("native", s.from.String(), rpc.BlockTagLatest, &nativeHex)))
	s.T().Logf("SetupSuite: actor %s holds %s wei, second account %s (fresh key, never sends: withdraw receiver and eth_call share spender)", s.from, nativeHex, s.spender)

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())

	assetCode, err := encoding.Hex.Decode(s.AssetByteCode)
	s.Require().NoError(err)
	var assetSalt [32]byte
	copy(assetSalt[:], core.Keccak256(fmt.Appendf(nil, "%s-asset", runtime)).Bytes())
	assetDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(assetCode, s.AssetConstructor.Inputs(), []any{"evmkit vault asset", "EVKVA", uint8(18)}), assetSalt)
	assetTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, assetDeployment))
	s.Require().NoError(err)
	assetHash, err := assetTx.Hash()
	s.Require().NoError(err)
	assetReceipt, err := tx.WaitForReceipt(s.ctx, s.client, assetHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(assetReceipt.Status, "asset deploy reverted")
	s.Require().NotNil(assetReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(assetReceipt.EffectiveGasPrice, new(big.Int).SetUint64(assetReceipt.GasUsed)))
	s.asset, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, assetDeployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed asset token %s (tx %s, block %d, gas %d)", s.asset, assetHash, assetReceipt.BlockNumber, assetReceipt.GasUsed)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.asset.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		code, err := encoding.Hex.Decode(codeHex)
		return err == nil && len(code) > 0
	}, 10*time.Second, s.ReceiptPollInterval, "no code visible at deployed asset %s", s.asset)

	vaultCode, err := encoding.Hex.Decode(s.VaultByteCode)
	s.Require().NoError(err)
	var vaultSalt [32]byte
	copy(vaultSalt[:], core.Keccak256(fmt.Appendf(nil, "%s-vault", runtime)).Bytes())
	vaultDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(vaultCode, s.VaultConstructor.Inputs(), []any{s.asset}), vaultSalt)
	vaultTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, vaultDeployment))
	s.Require().NoError(err)
	vaultHash, err := vaultTx.Hash()
	s.Require().NoError(err)
	vaultReceipt, err := tx.WaitForReceipt(s.ctx, s.client, vaultHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(vaultReceipt.Status, "vault deploy reverted")
	s.Require().NotNil(vaultReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(vaultReceipt.EffectiveGasPrice, new(big.Int).SetUint64(vaultReceipt.GasUsed)))
	s.vaultAt, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, vaultDeployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed ERC4626Mock vault %s over %s (tx %s, block %d, gas %d)", s.vaultAt, s.asset, vaultHash, vaultReceipt.BlockNumber, vaultReceipt.GasUsed)

	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.vaultAt.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		code, err := encoding.Hex.Decode(codeHex)
		return err == nil && len(code) > 0
	}, 10*time.Second, s.ReceiptPollInterval, "no code visible at deployed vault %s", s.vaultAt)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.MintValue)
	s.Require().NoError(err)
	mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.asset, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
	mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "asset mint reverted")
	s.Require().NotNil(mintReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	balance, err := s.assets.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(mintReceipt.BlockNumber)), erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(balance))
	s.T().Logf("SetupSuite: minted %s asset to %s (tx %s)", balance, s.from, mintHash)
}

func (s *ERC4626Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(s.T().Context(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, holding := range []struct {
		token  *types.Address
		holder *types.Address
	}{
		{s.vaultAt, s.from},
		{s.asset, s.from},
		{s.asset, s.vaultAt},
		{s.asset, s.spender},
	} {
		if holding.token == nil || holding.holder == nil {
			continue
		}
		balance, err := erc20.New(s.client).BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(holding.token, holding.holder))
		if !s.Assert().NoError(err) || balance.Sign() == 0 {
			continue
		}
		burnData, err := burnFn.EncodeCall(holding.holder, balance)
		s.Require().NoError(err)
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, holding.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
		burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
		if !s.Assert().NoError(err, "burn %s of %s on %s", balance, holding.holder, holding.token) {
			continue
		}
		burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err) {
			continue
		}
		if burnReceipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnReceipt.EffectiveGasPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
		}
		if !s.Assert().True(burnReceipt.Status, "burn of %s on %s reverted (tx %s)", holding.holder, holding.token, burnHash) {
			continue
		}
		s.T().Logf("TearDownSuite: burned %s of %s held by %s (tx %s)", balance, holding.token, holding.holder, burnHash)
	}

	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC4626Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC4626Suite) Test01Metadata() {
	asset, err := s.vault.Asset(s.ctx, nil, NewAssetRequest(s.vaultAt))
	s.Require().NoError(err)
	s.Require().True(asset.Equal(s.asset), "asset() returned %s, deployed %s", asset, s.asset)

	name, err := s.vault.Name(s.ctx, nil, erc20.NewNameRequest(s.vaultAt))
	s.Require().NoError(err)
	symbol, err := s.vault.Symbol(s.ctx, nil, erc20.NewSymbolRequest(s.vaultAt))
	s.Require().NoError(err)
	decimals, err := s.vault.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.vaultAt))
	s.Require().NoError(err)
	assetDecimals, err := s.assets.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.asset))
	s.Require().NoError(err)
	s.Require().Equal("ERC4626Mock", name)
	s.Require().Equal("E4626M", symbol)
	s.Require().Equal(assetDecimals, decimals, "OZ ERC4626 with no decimals offset mirrors the asset's decimals")

	totalAssets, err := s.vault.TotalAssets(s.ctx, nil, NewTotalAssetsRequest(s.vaultAt))
	s.Require().NoError(err)
	totalSupply, err := s.vault.TotalSupply(s.ctx, nil, erc20.NewTotalSupplyRequest(s.vaultAt))
	s.Require().NoError(err)
	s.Require().Zero(totalAssets.Sign())
	s.Require().Zero(totalSupply.Sign())
	s.T().Logf("Test01Metadata: vault %s %q (%s), %d decimals, asset %s, totalAssets %s, totalSupply %s", s.vaultAt, name, symbol, decimals, asset, totalAssets, totalSupply)
}

func (s *ERC4626Suite) Test02EmptyVaultConvertsOneToOne() {
	maxUint256 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))

	shares, err := s.vault.ConvertToShares(s.ctx, nil, NewConvertToSharesRequest(s.vaultAt, s.DepositAmount))
	s.Require().NoError(err)
	assets, err := s.vault.ConvertToAssets(s.ctx, nil, NewConvertToAssetsRequest(s.vaultAt, s.DepositAmount))
	s.Require().NoError(err)
	previewDeposit, err := s.vault.PreviewDeposit(s.ctx, nil, NewPreviewDepositRequest(s.vaultAt, s.DepositAmount))
	s.Require().NoError(err)
	previewMint, err := s.vault.PreviewMint(s.ctx, nil, NewPreviewMintRequest(s.vaultAt, s.DepositAmount))
	s.Require().NoError(err)
	s.Require().Zero(s.DepositAmount.Cmp(shares))
	s.Require().Zero(s.DepositAmount.Cmp(assets))
	s.Require().Zero(s.DepositAmount.Cmp(previewDeposit))
	s.Require().Zero(s.DepositAmount.Cmp(previewMint))

	maxDeposit, err := s.vault.MaxDeposit(s.ctx, nil, NewMaxDepositRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	maxMint, err := s.vault.MaxMint(s.ctx, nil, NewMaxMintRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	maxWithdraw, err := s.vault.MaxWithdraw(s.ctx, nil, NewMaxWithdrawRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	maxRedeem, err := s.vault.MaxRedeem(s.ctx, nil, NewMaxRedeemRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	s.Require().Zero(maxUint256.Cmp(maxDeposit))
	s.Require().Zero(maxUint256.Cmp(maxMint))
	s.Require().Zero(maxWithdraw.Sign())
	s.Require().Zero(maxRedeem.Sign())
	s.T().Logf("Test02EmptyVaultConvertsOneToOne: %s assets <-> %s shares, maxDeposit/maxMint uint256 max, maxWithdraw %s, maxRedeem %s", s.DepositAmount, shares, maxWithdraw, maxRedeem)
}

func (s *ERC4626Suite) Test03DepositWithoutApprovalReverts() {
	shares, err := s.vault.CallDeposit(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDepositRequest(s.vaultAt, s.DepositAmount, s.from))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	s.Require().Nil(shares)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.vault.Deposit(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewDepositRequest(s.vaultAt, s.DepositAmount, s.from))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance)
	s.Require().Nil(signed)
	s.T().Logf("Test03DepositWithoutApprovalReverts: callDeposit and deposit both map the asset's allowance revert: %v", err)
}

func (s *ERC4626Suite) Test04Deposit() {
	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.assets.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.asset, s.vaultAt, s.DepositAmount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	atApprove := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	preview, err := s.vault.PreviewDeposit(s.ctx, atApprove, NewPreviewDepositRequest(s.vaultAt, s.DepositAmount))
	s.Require().NoError(err)
	simulated, err := s.vault.CallDeposit(s.ctx, atApprove, NewDepositRequest(s.vaultAt, s.DepositAmount, s.from))
	s.Require().NoError(err)
	s.Require().Zero(preview.Cmp(simulated), "previewDeposit %s, callDeposit %s", preview, simulated)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.vault.Deposit(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewDepositRequest(s.vaultAt, s.DepositAmount, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	deposits, err := ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.vaultAt))
	s.Require().True(deposits[0].Sender.Equal(s.from))
	s.Require().True(deposits[0].Owner.Equal(s.from))
	s.Require().Zero(s.DepositAmount.Cmp(deposits[0].Assets))
	s.Require().Zero(preview.Cmp(deposits[0].Shares))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	shares, err := s.vault.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	totalAssets, err := s.vault.TotalAssets(s.ctx, atReceipt, NewTotalAssetsRequest(s.vaultAt))
	s.Require().NoError(err)
	s.Require().Zero(preview.Cmp(shares))
	s.Require().Zero(s.DepositAmount.Cmp(totalAssets))
	s.T().Logf("Test04Deposit: deposited %s assets for %s shares (preview %s), tx %s, gas %d", deposits[0].Assets, deposits[0].Shares, preview, hash, receipt.GasUsed)
}

func (s *ERC4626Suite) Test05DonationMovesRateAndPreviewsRound() {
	donateTx, err := s.assets.Transfer(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), erc20.NewTransferRequest(s.asset, s.vaultAt, s.DonationAmount))
	s.Require().NoError(err)
	donateHash, err := donateTx.Hash()
	s.Require().NoError(err)
	donateReceipt, err := tx.WaitForReceipt(s.ctx, s.client, donateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(donateReceipt.Status, "donation transfer reverted")
	s.Require().NotNil(donateReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(donateReceipt.EffectiveGasPrice, new(big.Int).SetUint64(donateReceipt.GasUsed)))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(donateReceipt.BlockNumber))
	totalAssets, err := s.vault.TotalAssets(s.ctx, at, NewTotalAssetsRequest(s.vaultAt))
	s.Require().NoError(err)
	totalSupply, err := s.vault.TotalSupply(s.ctx, at, erc20.NewTotalSupplyRequest(s.vaultAt))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(s.DepositAmount, s.DonationAmount).Cmp(totalAssets))

	amount := s.WithdrawAmount
	supplyPlus := new(big.Int).Add(totalSupply, big.NewInt(1))
	assetsPlus := new(big.Int).Add(totalAssets, big.NewInt(1))
	floorShares := new(big.Int).Div(new(big.Int).Mul(amount, supplyPlus), assetsPlus)
	ceilShares := new(big.Int).Div(new(big.Int).Add(new(big.Int).Mul(amount, supplyPlus), new(big.Int).Sub(assetsPlus, big.NewInt(1))), assetsPlus)
	floorAssets := new(big.Int).Div(new(big.Int).Mul(amount, assetsPlus), supplyPlus)
	ceilAssets := new(big.Int).Div(new(big.Int).Add(new(big.Int).Mul(amount, assetsPlus), new(big.Int).Sub(supplyPlus, big.NewInt(1))), supplyPlus)
	s.Require().Zero(big.NewInt(1).Cmp(new(big.Int).Sub(ceilShares, floorShares)), "the test amount must not divide evenly, or rounding is invisible")

	convertToShares, err := s.vault.ConvertToShares(s.ctx, at, NewConvertToSharesRequest(s.vaultAt, amount))
	s.Require().NoError(err)
	convertToAssets, err := s.vault.ConvertToAssets(s.ctx, at, NewConvertToAssetsRequest(s.vaultAt, amount))
	s.Require().NoError(err)
	previewDeposit, err := s.vault.PreviewDeposit(s.ctx, at, NewPreviewDepositRequest(s.vaultAt, amount))
	s.Require().NoError(err)
	previewMint, err := s.vault.PreviewMint(s.ctx, at, NewPreviewMintRequest(s.vaultAt, amount))
	s.Require().NoError(err)
	previewWithdraw, err := s.vault.PreviewWithdraw(s.ctx, at, NewPreviewWithdrawRequest(s.vaultAt, amount))
	s.Require().NoError(err)
	previewRedeem, err := s.vault.PreviewRedeem(s.ctx, at, NewPreviewRedeemRequest(s.vaultAt, amount))
	s.Require().NoError(err)

	s.Require().Zero(floorShares.Cmp(convertToShares), "convertToShares rounds down")
	s.Require().Zero(floorAssets.Cmp(convertToAssets), "convertToAssets rounds down")
	s.Require().Zero(floorShares.Cmp(previewDeposit), "previewDeposit rounds down")
	s.Require().Zero(ceilAssets.Cmp(previewMint), "previewMint rounds up")
	s.Require().Zero(ceilShares.Cmp(previewWithdraw), "previewWithdraw rounds up")
	s.Require().Zero(floorAssets.Cmp(previewRedeem), "previewRedeem rounds down")
	s.Require().Negative(convertToShares.Cmp(amount), "after a donation a share is worth more than one asset")
	s.T().Logf("Test05DonationMovesRateAndPreviewsRound: donated %s (tx %s); totalAssets %s, totalSupply %s", s.DonationAmount, donateHash, totalAssets, totalSupply)
	s.T().Logf("Test05DonationMovesRateAndPreviewsRound: for %s: convertToShares %s, previewDeposit %s, previewWithdraw %s; convertToAssets %s, previewRedeem %s, previewMint %s", amount, convertToShares, previewDeposit, previewWithdraw, convertToAssets, previewRedeem, previewMint)
}

func (s *ERC4626Suite) Test06Mint() {
	cost, err := s.vault.PreviewMint(s.ctx, nil, NewPreviewMintRequest(s.vaultAt, s.MintShares))
	s.Require().NoError(err)

	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.assets.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.asset, s.vaultAt, cost))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	atApprove := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	simulated, err := s.vault.CallMint(s.ctx, atApprove, NewMintRequest(s.vaultAt, s.MintShares, s.from))
	s.Require().NoError(err)
	s.Require().Zero(cost.Cmp(simulated), "previewMint %s, callMint %s", cost, simulated)
	sharesBefore, err := s.vault.BalanceOf(s.ctx, atApprove, erc20.NewBalanceOfRequest(s.vaultAt, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.vault.Mint(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewMintRequest(s.vaultAt, s.MintShares, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "mint reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	deposits, err := ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().Zero(cost.Cmp(deposits[0].Assets))
	s.Require().Zero(s.MintShares.Cmp(deposits[0].Shares))
	sharesAfter, err := s.vault.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(sharesBefore, s.MintShares).Cmp(sharesAfter))
	allowance, err := s.assets.Allowance(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewAllowanceRequest(s.asset, s.from, s.vaultAt))
	s.Require().NoError(err)
	s.Require().Zero(allowance.Sign(), "approving exactly previewMint leaves nothing behind")
	s.T().Logf("Test06Mint: minted %s shares for %s assets (approved exactly previewMint), tx %s, gas %d", deposits[0].Shares, deposits[0].Assets, hash, receipt.GasUsed)
}

func (s *ERC4626Suite) Test07Withdraw() {
	burn, err := s.vault.PreviewWithdraw(s.ctx, nil, NewPreviewWithdrawRequest(s.vaultAt, s.WithdrawAmount))
	s.Require().NoError(err)
	simulated, err := s.vault.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewWithdrawRequest(s.vaultAt, s.WithdrawAmount, s.spender, s.from))
	s.Require().NoError(err)
	s.Require().Zero(burn.Cmp(simulated), "previewWithdraw %s, callWithdraw %s", burn, simulated)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.vault.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewWithdrawRequest(s.vaultAt, s.WithdrawAmount, s.spender, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	withdrawals, err := ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Sender.Equal(s.from))
	s.Require().True(withdrawals[0].Receiver.Equal(s.spender))
	s.Require().True(withdrawals[0].Owner.Equal(s.from))
	s.Require().Zero(s.WithdrawAmount.Cmp(withdrawals[0].Assets))
	s.Require().Zero(burn.Cmp(withdrawals[0].Shares))
	received, err := s.assets.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.asset, s.spender))
	s.Require().NoError(err)
	s.Require().Zero(s.WithdrawAmount.Cmp(received), "receiver gets exactly the assets asked for")
	s.T().Logf("Test07Withdraw: withdrew %s assets to %s by burning %s shares, tx %s, gas %d", withdrawals[0].Assets, s.spender, withdrawals[0].Shares, hash, receipt.GasUsed)
}

func (s *ERC4626Suite) Test08ExceedingMaxRevertsWithSentinel() {
	maxWithdraw, err := s.vault.MaxWithdraw(s.ctx, nil, NewMaxWithdrawRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	maxRedeem, err := s.vault.MaxRedeem(s.ctx, nil, NewMaxRedeemRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	s.Require().Positive(maxWithdraw.Sign())
	s.Require().Positive(maxRedeem.Sign())

	shares, err := s.vault.CallWithdraw(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewWithdrawRequest(s.vaultAt, new(big.Int).Add(maxWithdraw, big.NewInt(1)), s.from, s.from))
	s.Require().ErrorIs(err, ErrExceededMaxWithdraw)
	s.Require().Nil(shares)
	assets, err := s.vault.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRedeemRequest(s.vaultAt, new(big.Int).Add(maxRedeem, big.NewInt(1)), s.from, s.from))
	s.Require().ErrorIs(err, ErrExceededMaxRedeem)
	s.Require().Nil(assets)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.vault.Redeem(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewRedeemRequest(s.vaultAt, new(big.Int).Add(maxRedeem, big.NewInt(1)), s.from, s.from))
	s.Require().ErrorIs(err, ErrExceededMaxRedeem)
	s.Require().Nil(signed)

	exact, err := s.vault.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewRedeemRequest(s.vaultAt, maxRedeem, s.from, s.from))
	s.Require().NoError(err)
	s.T().Logf("Test08ExceedingMaxRevertsWithSentinel: maxWithdraw %s, maxRedeem %s (redeeming exactly it would return %s assets); one more reverts with the mapped sentinel", maxWithdraw, maxRedeem, exact)
}

func (s *ERC4626Suite) Test09SpenderRedeemsWithShareAllowance() {
	amount := big.NewInt(1_000_000)
	shares, err := s.vault.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(s.spender), NewRedeemRequest(s.vaultAt, amount, s.spender, s.from))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance, "a caller other than owner needs a share allowance")
	s.Require().Nil(shares)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.vault.Approve(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc20.NewApproveRequest(s.vaultAt, s.spender, amount))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "share approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	at := bind.NewCallOptions().WithFrom(s.spender).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	preview, err := s.vault.PreviewRedeem(s.ctx, at, NewPreviewRedeemRequest(s.vaultAt, amount))
	s.Require().NoError(err)
	assets, err := s.vault.CallRedeem(s.ctx, at, NewRedeemRequest(s.vaultAt, amount, s.spender, s.from))
	s.Require().NoError(err)
	s.Require().Zero(preview.Cmp(assets))
	more, err := s.vault.CallRedeem(s.ctx, at, NewRedeemRequest(s.vaultAt, new(big.Int).Add(amount, big.NewInt(1)), s.spender, s.from))
	s.Require().ErrorIs(err, erc20.ErrInsufficientAllowance, "the allowance caps what the spender can redeem")
	s.Require().Nil(more)
	s.T().Logf("Test09SpenderRedeemsWithShareAllowance: with a %s share allowance (tx %s), %s can redeem %s of %s's shares for %s assets", amount, approveHash, s.spender, amount, s.from, assets)
}

func (s *ERC4626Suite) Test10RedeemAll() {
	shares, err := s.vault.MaxRedeem(s.ctx, nil, NewMaxRedeemRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign(), "the earlier tests leave shares to redeem")
	preview, err := s.vault.PreviewRedeem(s.ctx, nil, NewPreviewRedeemRequest(s.vaultAt, shares))
	s.Require().NoError(err)
	assetsBefore, err := s.assets.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.vault.Redeem(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewRedeemRequest(s.vaultAt, shares, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	withdrawals, err := ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().Zero(shares.Cmp(withdrawals[0].Shares))
	s.Require().Zero(preview.Cmp(withdrawals[0].Assets))

	at := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	left, err := s.vault.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.vaultAt, s.from))
	s.Require().NoError(err)
	s.Require().Zero(left.Sign())
	assetsAfter, err := s.assets.BalanceOf(s.ctx, at, erc20.NewBalanceOfRequest(s.asset, s.from))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(assetsBefore, preview).Cmp(assetsAfter))
	totalAssets, err := s.vault.TotalAssets(s.ctx, at, NewTotalAssetsRequest(s.vaultAt))
	s.Require().NoError(err)
	totalSupply, err := s.vault.TotalSupply(s.ctx, at, erc20.NewTotalSupplyRequest(s.vaultAt))
	s.Require().NoError(err)
	s.Require().Zero(totalSupply.Sign())
	s.T().Logf("Test10RedeemAll: redeemed %s shares for %s assets, tx %s; vault keeps %s assets (rounding in its favour) with no shares left", shares, preview, hash, totalAssets)
}
