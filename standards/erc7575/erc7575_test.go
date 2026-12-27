package erc7575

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc4626"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC7575Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	Salt                string
	AssetByteCode       string
	AssetConstructor    *abi.Function
	VaultByteCode       string
	VaultConstructor    *abi.Function
	ShareByteCode       string
	ShareConstructor    *abi.Function
	EntryByteCode       string
	EntryConstructor    *abi.Function
	LimitBuffer         uint64
	MintA               *big.Int
	MintB               *big.Int
	DepositA            *big.Int
	DepositB            *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	from     *types.Address
	asset    *types.Address
	vault    *types.Address
	assetA   *types.Address
	assetB   *types.Address
	share    *types.Address
	vaultA   *types.Address
	vaultB   *types.Address
	links    []core.Log
	erc7575  *ERC7575
	totalFee *big.Int
}

func TestERC7575Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC7575Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		Salt:                "go-evmkit-erc7575",
		AssetByteCode:       testenv.ERC20ByteCodeHex,
		AssetConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		VaultByteCode:       testenv.ERC7540VaultByteCodeHex,
		VaultConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.Address), nil),
		ShareByteCode:       testenv.ERC7575ShareMockByteCodeHex,
		ShareConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String), nil),
		EntryByteCode:       testenv.ERC7575VaultMockByteCodeHex,
		EntryConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.Address, abi.Address), nil),
		LimitBuffer:         130,
		MintA:               big.NewInt(1_000_000_000),
		MintB:               new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		DepositA:            big.NewInt(5_000_000),
		DepositB:            new(big.Int).Exp(big.NewInt(10), big.NewInt(19), nil),
	})
}

func (s *ERC7575Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc7575 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())

	assetCode, err := encoding.Hex.Decode(s.AssetByteCode)
	s.Require().NoError(err)
	var assetSalt [32]byte
	copy(assetSalt[:], core.Keccak256(fmt.Appendf(nil, "%s-asset", runtime)).Bytes())
	assetDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(assetCode, s.AssetConstructor.Inputs(), []any{"evmkit 7575 asset", "EV75A", uint8(6)}), assetSalt)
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
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed asset %s", s.asset)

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
	s.vault, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, vaultDeployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed ERC-7540 test vault %s over %s (tx %s, block %d, gas %d); actor %s", s.vault, s.asset, vaultHash, vaultReceipt.BlockNumber, vaultReceipt.GasUsed, s.from)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.vault.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed vault %s", s.vault)

	s.assetA = s.asset
	assetBDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(assetCode, s.AssetConstructor.Inputs(), []any{"evmkit 7575 asset B", "EV75B", uint8(18)}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-asset-b", runtime)).Bytes()))
	assetBTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, assetBDeployment))
	s.Require().NoError(err)
	assetBHash, err := assetBTx.Hash()
	s.Require().NoError(err)
	assetBReceipt, err := tx.WaitForReceipt(s.ctx, s.client, assetBHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(assetBReceipt.Status, "asset B deploy reverted")
	s.Require().NotNil(assetBReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(assetBReceipt.EffectiveGasPrice, new(big.Int).SetUint64(assetBReceipt.GasUsed)))
	s.assetB, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, assetBDeployment))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed 18-decimal asset B %s (tx %s); asset A is the 6-decimal %s", s.assetB, assetBHash, s.assetA)

	shareCode, err := encoding.Hex.Decode(s.ShareByteCode)
	s.Require().NoError(err)
	shareDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(shareCode, s.ShareConstructor.Inputs(), []any{"evmkit 7575 share", "EV75S"}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-share", runtime)).Bytes()))
	shareTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, shareDeployment))
	s.Require().NoError(err)
	shareHash, err := shareTx.Hash()
	s.Require().NoError(err)
	shareReceipt, err := tx.WaitForReceipt(s.ctx, s.client, shareHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(shareReceipt.Status, "share deploy reverted")
	s.Require().NotNil(shareReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(shareReceipt.EffectiveGasPrice, new(big.Int).SetUint64(shareReceipt.GasUsed)))
	s.share, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, shareDeployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.share.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed share %s", s.share)
	s.T().Logf("SetupSuite: deployed external share %s (tx %s)", s.share, shareHash)

	entryCode, err := encoding.Hex.Decode(s.EntryByteCode)
	s.Require().NoError(err)
	updateVaultFn := abi.NewFunction("updateVault", abi.NewTypes(abi.Address, abi.Address), nil)
	mintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, entry := range []struct {
		label string
		asset *types.Address
		mint  *big.Int
		out   **types.Address
	}{
		{"a", s.assetA, s.MintA, &s.vaultA},
		{"b", s.assetB, s.MintB, &s.vaultB},
	} {
		entryDeployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(entryCode, s.EntryConstructor.Inputs(), []any{entry.asset, s.share}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-entry-%s", runtime, entry.label)).Bytes()))
		entryTx, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, entryDeployment))
		s.Require().NoError(err)
		entryHash, err := entryTx.Hash()
		s.Require().NoError(err)
		entryReceipt, err := tx.WaitForReceipt(s.ctx, s.client, entryHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(entryReceipt.Status, "entry point %s deploy reverted", entry.label)
		s.Require().NotNil(entryReceipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(entryReceipt.EffectiveGasPrice, new(big.Int).SetUint64(entryReceipt.GasUsed)))
		entryAddress, err := deployer.DeployAddress(deploy.NewCreate2Request(factory, entryDeployment))
		s.Require().NoError(err)
		*entry.out = entryAddress

		updateData, err := updateVaultFn.EncodeCall(entry.asset, entryAddress)
		s.Require().NoError(err)
		updateCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.share, big.NewInt(0), updateData).WithGasLimitBuffer(s.LimitBuffer)
		updateHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), updateCfg, s.key)
		s.Require().NoError(err)
		updateReceipt, err := tx.WaitForReceipt(s.ctx, s.client, updateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(updateReceipt.Status, "updateVault for %s reverted", entry.label)
		s.Require().NotNil(updateReceipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(updateReceipt.EffectiveGasPrice, new(big.Int).SetUint64(updateReceipt.GasUsed)))
		s.links = append(s.links, updateReceipt.Logs...)

		mintData, err := mintFn.EncodeCall(s.from, entry.mint)
		s.Require().NoError(err)
		mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, entry.asset, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
		mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
		s.Require().NoError(err)
		mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(mintReceipt.Status, "mint of asset %s reverted", entry.label)
		s.Require().NotNil(mintReceipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
		s.T().Logf("SetupSuite: entry point %s for asset %s at %s (deploy %s, updateVault %s), minted %s to %s", entry.label, entry.asset, entryAddress, entryHash, updateHash, entry.mint, s.from)
	}
}

func (s *ERC7575Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, holding := range []struct {
		token  *types.Address
		holder *types.Address
	}{
		{s.assetA, s.from},
		{s.assetA, s.vaultA},
		{s.assetB, s.from},
		{s.assetB, s.vaultB},
	} {
		if holding.token == nil || holding.holder == nil {
			continue
		}
		balance, err := s.erc7575.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(holding.token, holding.holder))
		if !s.Assert().NoError(err) || balance.Sign() == 0 {
			continue
		}
		burnData, err := burnFn.EncodeCall(holding.holder, balance)
		if !s.Assert().NoError(err) {
			continue
		}
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, holding.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
		burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
		if !s.Assert().NoError(err) {
			continue
		}
		burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		if !s.Assert().NoError(err) {
			continue
		}
		if burnReceipt.EffectiveGasPrice != nil {
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnReceipt.EffectiveGasPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
		}
		if !s.Assert().True(burnReceipt.Status, "burn of %s held by %s reverted (tx %s)", holding.token, holding.holder, burnHash) {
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
		s.T().Logf("ERC7575Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC7575Suite) Test01ShareIsTheVaultItself() {
	share, err := s.erc7575.Share(s.ctx, nil, NewShareRequest(s.vault))
	s.Require().NoError(err)
	s.Require().True(share.Equal(s.vault), "this vault is its own ERC-20 share token")

	s.T().Logf("ERC7575 Test01ShareIsTheVaultItself Result")
	s.T().Logf("\tvault %s share() -> %s", s.vault, share)
}

func (s *ERC7575Suite) Test02SupportsVaultAndShareInterfaces() {
	vaultOK, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(vaultOK, "an ERC-7575 vault must report 0x2f0a18c5")

	shareOK, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, ShareInterfaceID))
	s.Require().NoError(err)
	s.Require().True(shareOK, "a vault that is its own share reports the share interface 0xf815c03d")

	erc165OK, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, erc165.IERC165ID))
	s.Require().NoError(err)
	s.Require().True(erc165OK)

	unknown, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vault, erc165.InterfaceID{0xde, 0xad, 0xbe, 0xef}))
	s.Require().NoError(err)
	s.Require().False(unknown)

	s.T().Logf("ERC7575 Test02SupportsVaultAndShareInterfaces Result")
	s.T().Logf("\tvault %s: 7575 %t, share %t, 165 %t, 0xdeadbeef %t", s.vault, vaultOK, shareOK, erc165OK, unknown)
}

func (s *ERC7575Suite) Test03ShareLooksUpVaultByAsset() {
	linked, err := s.erc7575.Vault(s.ctx, nil, NewVaultRequest(s.vault, s.asset))
	s.Require().NoError(err)
	s.Require().True(linked.Equal(s.vault), "the share links its asset to the vault")

	other, err := s.erc7575.Vault(s.ctx, nil, NewVaultRequest(s.vault, s.from))
	s.Require().NoError(err)
	s.Require().True(other.Equal(types.ZeroAddress()), "an asset with no entry point maps to the zero address")

	s.T().Logf("ERC7575 Test03ShareLooksUpVaultByAsset Result")
	s.T().Logf("\tshare %s: vault(%s) -> %s, vault(%s) -> %s", s.vault, s.asset, linked, s.from, other)
}

func (s *ERC7575Suite) Test04EmbeddedERC4626AndShareERC20() {
	share, err := s.erc7575.Share(s.ctx, nil, NewShareRequest(s.vault))
	s.Require().NoError(err)

	asset, err := s.erc7575.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.vault))
	s.Require().NoError(err)
	s.Require().True(asset.Equal(s.asset))

	totalAssets, err := s.erc7575.TotalAssets(s.ctx, nil, erc4626.NewTotalAssetsRequest(s.vault))
	s.Require().NoError(err)
	s.Require().Zero(totalAssets.Sign())

	shares, err := s.erc7575.ConvertToShares(s.ctx, nil, erc4626.NewConvertToSharesRequest(s.vault, big.NewInt(1_000_000)))
	s.Require().NoError(err)
	s.Require().Positive(shares.Sign())

	name, err := s.erc7575.Name(s.ctx, nil, erc20.NewNameRequest(share))
	s.Require().NoError(err)
	s.Require().Equal("ERC7540 Admin Vault", name)
	decimals, err := s.erc7575.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(share))
	s.Require().NoError(err)
	s.Require().Equal(uint8(6), decimals, "the share mirrors the 6-decimal asset")
	supply, err := s.erc7575.TotalSupply(s.ctx, nil, erc20.NewTotalSupplyRequest(share))
	s.Require().NoError(err)
	s.Require().Zero(supply.Sign())

	s.T().Logf("ERC7575 Test04EmbeddedERC4626AndShareERC20 Result")
	s.T().Logf("\tvault %s: asset %s, totalAssets %s, convertToShares(1e6) %s", s.vault, asset, totalAssets, shares)
	s.T().Logf("\tshare %s: name %q, decimals %d, totalSupply %s", share, name, decimals, supply)
}

func (s *ERC7575Suite) Test05UpdateVaultEmitsVaultUpdate() {
	updates, err := ExtractVaultUpdates(s.links)
	s.Require().NoError(err)
	s.Require().Len(updates, 2)
	s.Require().True(updates[0].Contract.Equal(s.share))
	s.Require().True(updates[0].Asset.Equal(s.assetA))
	s.Require().True(updates[0].Vault.Equal(s.vaultA))
	s.Require().True(updates[1].Contract.Equal(s.share))
	s.Require().True(updates[1].Asset.Equal(s.assetB))
	s.Require().True(updates[1].Vault.Equal(s.vaultB))

	s.T().Logf("ERC7575 Test05UpdateVaultEmitsVaultUpdate Result")
	for _, u := range updates {
		s.T().Logf("\tshare %s: VaultUpdate(asset %s, vault %s)", u.Contract, u.Asset, u.Vault)
	}
}

func (s *ERC7575Suite) Test06ShareLooksUpEachEntryPoint() {
	forA, err := s.erc7575.Vault(s.ctx, nil, NewVaultRequest(s.share, s.assetA))
	s.Require().NoError(err)
	s.Require().True(forA.Equal(s.vaultA))

	forB, err := s.erc7575.Vault(s.ctx, nil, NewVaultRequest(s.share, s.assetB))
	s.Require().NoError(err)
	s.Require().True(forB.Equal(s.vaultB))

	unlinked, err := s.erc7575.Vault(s.ctx, nil, NewVaultRequest(s.share, s.from))
	s.Require().NoError(err)
	s.Require().True(unlinked.Equal(types.ZeroAddress()))

	s.T().Logf("ERC7575 Test06ShareLooksUpEachEntryPoint Result")
	s.T().Logf("\tshare %s: vault(A) %s, vault(B) %s, vault(unlinked) %s", s.share, forA, forB, unlinked)
}

func (s *ERC7575Suite) Test07EntryPointsReportTheExternalShare() {
	shareA, err := s.erc7575.Share(s.ctx, nil, NewShareRequest(s.vaultA))
	s.Require().NoError(err)
	shareB, err := s.erc7575.Share(s.ctx, nil, NewShareRequest(s.vaultB))
	s.Require().NoError(err)
	s.Require().True(shareA.Equal(s.share))
	s.Require().True(shareB.Equal(s.share))
	s.Require().False(shareA.Equal(s.vaultA), "the share is external to the entry point")

	assetA, err := s.erc7575.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.vaultA))
	s.Require().NoError(err)
	s.Require().True(assetA.Equal(s.assetA))
	assetB, err := s.erc7575.Asset(s.ctx, nil, erc4626.NewAssetRequest(s.vaultB))
	s.Require().NoError(err)
	s.Require().True(assetB.Equal(s.assetB))

	s.T().Logf("ERC7575 Test07EntryPointsReportTheExternalShare Result")
	s.T().Logf("\tentry A %s (asset %s) and entry B %s (asset %s) both mint share %s", s.vaultA, assetA, s.vaultB, assetB, s.share)
}

func (s *ERC7575Suite) Test08SplitShareAndEntryPointsReportTheirOwnInterfaces() {
	entryVault, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vaultA, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(entryVault)
	entryShare, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.vaultA, ShareInterfaceID))
	s.Require().NoError(err)
	s.Require().False(entryShare, "an entry point with an external share is not itself the share")

	shareShare, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.share, ShareInterfaceID))
	s.Require().NoError(err)
	s.Require().True(shareShare)
	shareVault, err := s.erc7575.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.share, InterfaceID))
	s.Require().NoError(err)
	s.Require().False(shareVault, "the share token is not a vault")

	s.T().Logf("ERC7575 Test08SplitShareAndEntryPointsReportTheirOwnInterfaces Result")
	s.T().Logf("\tentry %s: 7575 %t, share %t; share %s: share %t, 7575 %t", s.vaultA, entryVault, entryShare, s.share, shareShare, shareVault)
}

func (s *ERC7575Suite) Test09EntryPointIsNotAnERC20() {
	name, err := s.erc7575.Name(s.ctx, nil, erc20.NewNameRequest(s.vaultA))
	s.Require().Error(err, "an entry point with an external share has no ERC-20 surface")
	s.Require().Empty(name)

	balance, err := s.erc7575.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.vaultA, s.from))
	s.Require().Error(err)
	s.Require().Nil(balance)

	s.T().Logf("ERC7575 Test09EntryPointIsNotAnERC20 Result")
	s.T().Logf("\tentry %s name(): %v", s.vaultA, err)
}

func (s *ERC7575Suite) Test10DepositThroughAssetAMintsExternalShares() {
	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc7575.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.assetA, s.vaultA, s.DepositA))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	atApprove := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	preview, err := s.erc7575.PreviewDeposit(s.ctx, atApprove, erc4626.NewPreviewDepositRequest(s.vaultA, s.DepositA))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Mul(s.DepositA, new(big.Int).Exp(big.NewInt(10), big.NewInt(12), nil)).Cmp(preview), "6-decimal asset A converts at 1e12 share units per unit")
	simulated, err := s.erc7575.CallDeposit(s.ctx, atApprove, erc4626.NewDepositRequest(s.vaultA, s.DepositA, s.from))
	s.Require().NoError(err)
	s.Require().Zero(preview.Cmp(simulated))
	before, err := s.erc7575.BalanceOf(s.ctx, atApprove, erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	supplyBefore, err := s.erc7575.TotalSupply(s.ctx, atApprove, erc20.NewTotalSupplyRequest(s.share))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7575.Deposit(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc4626.NewDepositRequest(s.vaultA, s.DepositA, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	deposits, err := erc4626.ExtractDeposits(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(deposits, 1)
	s.Require().True(deposits[0].Contract.Equal(s.vaultA))
	s.Require().Zero(s.DepositA.Cmp(deposits[0].Assets))
	s.Require().Zero(preview.Cmp(deposits[0].Shares))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	after, err := s.erc7575.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	supplyAfter, err := s.erc7575.TotalSupply(s.ctx, atReceipt, erc20.NewTotalSupplyRequest(s.share))
	s.Require().NoError(err)
	totalAssets, err := s.erc7575.TotalAssets(s.ctx, atReceipt, erc4626.NewTotalAssetsRequest(s.vaultA))
	s.Require().NoError(err)
	s.Require().Zero(preview.Cmp(new(big.Int).Sub(after, before)), "share.balanceOf(receiver) += shares on the external share")
	s.Require().Zero(preview.Cmp(new(big.Int).Sub(supplyAfter, supplyBefore)))
	s.Require().Zero(s.DepositA.Cmp(totalAssets))

	s.T().Logf("ERC7575 Test10DepositThroughAssetAMintsExternalShares Result")
	s.T().Logf("\tdeposited %s of asset A into %s -> %s shares on %s (balance %s -> %s, supply %s -> %s)", s.DepositA, s.vaultA, preview, s.share, before, after, supplyBefore, supplyAfter)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7575Suite) Test11DepositThroughAssetBAddsToTheSameShareBalance() {
	approveTmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	approveTx, err := s.erc7575.Approve(s.ctx, bind.NewTransactOptions(s.key, approveTmpl), erc20.NewApproveRequest(s.assetB, s.vaultB, s.DepositB))
	s.Require().NoError(err)
	approveHash, err := approveTx.Hash()
	s.Require().NoError(err)
	approveReceipt, err := tx.WaitForReceipt(s.ctx, s.client, approveHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(approveReceipt.Status, "approve reverted")
	s.Require().NotNil(approveReceipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(approveReceipt.EffectiveGasPrice, new(big.Int).SetUint64(approveReceipt.GasUsed)))

	atApprove := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(approveReceipt.BlockNumber))
	before, err := s.erc7575.BalanceOf(s.ctx, atApprove, erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	preview, err := s.erc7575.PreviewDeposit(s.ctx, atApprove, erc4626.NewPreviewDepositRequest(s.vaultB, s.DepositB))
	s.Require().NoError(err)
	s.Require().Zero(s.DepositB.Cmp(preview), "18-decimal asset B converts one to one")

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7575.Deposit(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc4626.NewDepositRequest(s.vaultB, s.DepositB, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "deposit reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	after, err := s.erc7575.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(before, preview).Cmp(after), "both entry points credit one share balance")

	s.T().Logf("ERC7575 Test11DepositThroughAssetBAddsToTheSameShareBalance Result")
	s.T().Logf("\tdeposited %s of asset B into %s -> +%s shares, share balance %s -> %s", s.DepositB, s.vaultB, preview, before, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7575Suite) Test12RedeemForAnotherOwnerReverts() {
	otherKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	other := core.PubkeyToAddress(otherKey.PublicKey())

	assets, err := s.erc7575.CallRedeem(s.ctx, bind.NewCallOptions().WithFrom(other), erc4626.NewRedeemRequest(s.vaultB, big.NewInt(1), other, s.from))
	s.Require().Error(err, "the entry point only lets the owner redeem its external shares")
	s.Require().Nil(assets)

	s.T().Logf("ERC7575 Test12RedeemForAnotherOwnerReverts Result")
	s.T().Logf("\t%s redeeming %s's shares through %s: %v", other, s.from, s.vaultB, err)
}

func (s *ERC7575Suite) Test13RedeemThroughAssetBBurnsPooledShares() {
	opts := bind.NewCallOptions().WithFrom(s.from)
	pooled, err := s.erc7575.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	maxRedeem, err := s.erc7575.MaxRedeem(s.ctx, opts, erc4626.NewMaxRedeemRequest(s.vaultB, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.DepositB.Cmp(maxRedeem), "entry B can only pay out the asset B it holds, though the owner holds more shares")
	s.Require().Positive(pooled.Cmp(maxRedeem))

	preview, err := s.erc7575.PreviewRedeem(s.ctx, opts, erc4626.NewPreviewRedeemRequest(s.vaultB, maxRedeem))
	s.Require().NoError(err)
	assetBefore, err := s.erc7575.BalanceOf(s.ctx, opts, erc20.NewBalanceOfRequest(s.assetB, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7575.Redeem(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc4626.NewRedeemRequest(s.vaultB, maxRedeem, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "redeem reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	withdrawals, err := erc4626.ExtractWithdrawals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(withdrawals, 1)
	s.Require().True(withdrawals[0].Contract.Equal(s.vaultB))
	s.Require().Zero(preview.Cmp(withdrawals[0].Assets))
	s.Require().Zero(maxRedeem.Cmp(withdrawals[0].Shares))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	remaining, err := s.erc7575.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	assetAfter, err := s.erc7575.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.assetB, s.from))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(pooled, maxRedeem).Cmp(remaining), "share.balanceOf(owner) -= shares on the external share")
	s.Require().Zero(preview.Cmp(new(big.Int).Sub(assetAfter, assetBefore)))

	s.T().Logf("ERC7575 Test13RedeemThroughAssetBBurnsPooledShares Result")
	s.T().Logf("\tredeemed %s of %s pooled shares through %s -> %s asset B; %s shares left", maxRedeem, pooled, s.vaultB, preview, remaining)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC7575Suite) Test14WithdrawThroughAssetAEmptiesTheShare() {
	opts := bind.NewCallOptions().WithFrom(s.from)
	maxWithdraw, err := s.erc7575.MaxWithdraw(s.ctx, opts, erc4626.NewMaxWithdrawRequest(s.vaultA, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.DepositA.Cmp(maxWithdraw))
	preview, err := s.erc7575.PreviewWithdraw(s.ctx, opts, erc4626.NewPreviewWithdrawRequest(s.vaultA, maxWithdraw))
	s.Require().NoError(err)
	simulated, err := s.erc7575.CallWithdraw(s.ctx, opts, erc4626.NewWithdrawRequest(s.vaultA, maxWithdraw, s.from, s.from))
	s.Require().NoError(err)
	s.Require().Zero(preview.Cmp(simulated))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc7575.Withdraw(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc4626.NewWithdrawRequest(s.vaultA, maxWithdraw, s.from, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "withdraw reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	shares, err := s.erc7575.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.share, s.from))
	s.Require().NoError(err)
	supply, err := s.erc7575.TotalSupply(s.ctx, atReceipt, erc20.NewTotalSupplyRequest(s.share))
	s.Require().NoError(err)
	totalA, err := s.erc7575.TotalAssets(s.ctx, atReceipt, erc4626.NewTotalAssetsRequest(s.vaultA))
	s.Require().NoError(err)
	totalB, err := s.erc7575.TotalAssets(s.ctx, atReceipt, erc4626.NewTotalAssetsRequest(s.vaultB))
	s.Require().NoError(err)
	s.Require().Zero(shares.Sign())
	s.Require().Zero(supply.Sign())
	s.Require().Zero(totalA.Sign())
	s.Require().Zero(totalB.Sign())

	s.T().Logf("ERC7575 Test14WithdrawThroughAssetAEmptiesTheShare Result")
	s.T().Logf("\twithdrew %s asset A through %s burning %s shares; share balance %s, supply %s, entry A %s, entry B %s", maxWithdraw, s.vaultA, preview, shares, supply, totalA, totalB)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
