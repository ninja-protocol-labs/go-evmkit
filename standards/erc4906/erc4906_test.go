package erc4906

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc721"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC4906Suite struct {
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
	Salt                string
	ByteCode            string
	Constructor         *abi.Function
	BaseURI             string
	NewBaseURI          string
	TokenURI            string

	ctx    context.Context
	cancel context.CancelFunc

	client   rpc.Client
	key      *types.PrivateKey
	from     *types.Address
	token    *types.Address
	erc4906  *ERC4906
	totalFee *big.Int
}

func TestERC4906Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC4906Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		Salt:                "go-evmkit-erc4906",
		ByteCode:            testenv.ERC4906TokenMockByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.String), nil),
		BaseURI:             "ipfs://evmkit-base/",
		NewBaseURI:          "ar://evmkit-moved/",
		TokenURI:            "one.json",
	})
}

func (s *ERC4906Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc4906 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())

	code, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	salt := [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())).Bytes())
	deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.Constructor.Inputs(), []any{"evmkit 4906", "EV4906", s.BaseURI}), salt)
	signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "ERC4906TokenMock deploy reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.token, err = deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		return codeHex != "0x"
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)

	s.T().Logf("SetupSuite: deployed ERC4906TokenMock %s with base %q (tx %s, block %d, gas %d)", s.token, s.BaseURI, hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC4906Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil)
	for _, tokenID := range []*big.Int{big.NewInt(1), big.NewInt(2)} {
		if s.token == nil {
			break
		}
		if _, err := s.erc4906.OwnerOf(ctx, nil, erc721.NewOwnerOfRequest(s.token, tokenID)); err != nil {
			continue
		}
		burnData, err := burnFn.EncodeCall(tokenID)
		if !s.Assert().NoError(err) {
			continue
		}
		burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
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
		if !s.Assert().True(burnReceipt.Status, "burn of token %s reverted (tx %s)", tokenID, burnHash) {
			continue
		}
		s.T().Logf("TearDownSuite: burned token %s (tx %s)", tokenID, burnHash)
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
		s.T().Logf("ERC4906Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC4906Suite) Test01ReportsERC4906ThroughERC165() {
	metadataUpdates, err := s.erc4906.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, InterfaceID))
	s.Require().NoError(err)
	s.Require().True(metadataUpdates)
	nft, err := s.erc4906.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0x80, 0xac, 0x58, 0xcd}))
	s.Require().NoError(err)
	s.Require().True(nft, "ERC-4906 requires ERC-721")
	metadata, err := s.erc4906.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0x5b, 0x5e, 0x13, 0x9f}))
	s.Require().NoError(err)
	s.Require().True(metadata)
	invalid, err := s.erc4906.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.token, erc165.InterfaceID{0xff, 0xff, 0xff, 0xff}))
	s.Require().NoError(err)
	s.Require().False(invalid)

	s.T().Logf("ERC4906 Test01ReportsERC4906ThroughERC165 Result")
	s.T().Logf("\ttoken %s: 0x49064906 %t, erc721 %t, metadata %t, 0xffffffff %t", s.token, metadataUpdates, nft, metadata, invalid)
}

func (s *ERC4906Suite) Test02MintEmitsNoMetadataUpdate() {
	mintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	var receipts []*core.Receipt
	for _, tokenID := range []*big.Int{big.NewInt(1), big.NewInt(2)} {
		mintData, err := mintFn.EncodeCall(s.from, tokenID)
		s.Require().NoError(err)
		cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
		hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "mint of %s reverted", tokenID)
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		receipts = append(receipts, receipt)
	}

	transfers, err := erc721.ExtractTransfers(receipts[0].Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	updates, err := ExtractMetadataUpdates(receipts[0].Logs)
	s.Require().NoError(err)
	s.Require().Empty(updates, "ERC-4906 recommends no MetadataUpdate on mint")
	batches, err := ExtractBatchMetadataUpdates(receipts[0].Logs)
	s.Require().NoError(err)
	s.Require().Empty(batches)

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipts[1].BlockNumber))
	uri, err := s.erc4906.TokenURI(s.ctx, atReceipt, erc721.NewTokenURIRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().Equal(s.BaseURI+"1", uri, "without its own URI a token falls back to base + id")

	s.T().Logf("ERC4906 Test02MintEmitsNoMetadataUpdate Result")
	s.T().Logf("\tminted 1 (tx %s) and 2 (tx %s); token 1 URI %q", receipts[0].TxHash, receipts[1].TxHash, uri)
}

func (s *ERC4906Suite) Test03SetTokenURIEmitsMetadataUpdate() {
	tokenID := big.NewInt(1)
	setData, err := abi.NewFunction("setTokenURI", abi.NewTypes(abi.Uint256, abi.String), nil).EncodeCall(tokenID, s.TokenURI)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), setData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setTokenURI reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	updates, err := ExtractMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Contract.Equal(s.token))
	s.Require().Zero(tokenID.Cmp(updates[0].TokenID))
	batches, err := ExtractBatchMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(batches)

	after, err := s.erc4906.TokenURI(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc721.NewTokenURIRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().Equal(s.BaseURI+s.TokenURI, after)
	before, err := s.erc4906.TokenURI(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc721.NewTokenURIRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().Equal(s.BaseURI+"1", before, "the event marks exactly the block the metadata changed")

	s.T().Logf("ERC4906 Test03SetTokenURIEmitsMetadataUpdate Result")
	s.T().Logf("\tMetadataUpdate(%s) from %s: %q -> %q", updates[0].TokenID, updates[0].Contract, before, after)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC4906Suite) Test04MetadataUpdateMayNameAnUnmintedToken() {
	ghost := big.NewInt(99)
	setData, err := abi.NewFunction("setTokenURI", abi.NewTypes(abi.Uint256, abi.String), nil).EncodeCall(ghost, "ghost.json")
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), setData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setTokenURI on an unminted id reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	updates, err := ExtractMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().Zero(ghost.Cmp(updates[0].TokenID))

	uri, err := s.erc4906.TokenURI(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc721.NewTokenURIRequest(s.token, ghost))
	s.Require().ErrorIs(err, erc721.ErrNonexistentToken, "an indexer must still check the token exists")
	s.Require().Empty(uri)

	s.T().Logf("ERC4906 Test04MetadataUpdateMayNameAnUnmintedToken Result")
	s.T().Logf("\tMetadataUpdate(%s) emitted, tokenURI: %v", updates[0].TokenID, err)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC4906Suite) Test05BaseURIChangeEmitsBatchUpdateForEveryToken() {
	setData, err := abi.NewFunction("setBaseURI", abi.NewTypes(abi.String), nil).EncodeCall(s.NewBaseURI)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), setData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "setBaseURI reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	batches, err := ExtractBatchMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(batches, 1)
	maxUint := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	s.Require().Zero(batches[0].FromTokenID.Sign())
	s.Require().Zero(maxUint.Cmp(batches[0].ToTokenID), "0..2^256-1 is the spec's every-token range")
	s.Require().True(batches[0].Contains(big.NewInt(1)))
	s.Require().True(batches[0].Contains(maxUint))
	updates, err := ExtractMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(updates)

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	custom, err := s.erc4906.TokenURI(s.ctx, atReceipt, erc721.NewTokenURIRequest(s.token, big.NewInt(1)))
	s.Require().NoError(err)
	s.Require().Equal(s.NewBaseURI+s.TokenURI, custom)
	fallback, err := s.erc4906.TokenURI(s.ctx, atReceipt, erc721.NewTokenURIRequest(s.token, big.NewInt(2)))
	s.Require().NoError(err)
	s.Require().Equal(s.NewBaseURI+"2", fallback)

	s.T().Logf("ERC4906 Test05BaseURIChangeEmitsBatchUpdateForEveryToken Result")
	s.T().Logf("\tBatchMetadataUpdate(%s, %s); token 1 %q, token 2 %q", batches[0].FromTokenID, batches[0].ToTokenID, custom, fallback)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC4906Suite) Test06BatchUpdateRangeIsInclusive() {
	refreshData, err := abi.NewFunction("refreshRange", abi.NewTypes(abi.Uint256, abi.Uint256), nil).EncodeCall(big.NewInt(1), big.NewInt(2))
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), refreshData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "refreshRange reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	batches, err := ExtractBatchMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(batches, 1)
	s.Require().True(batches[0].Contract.Equal(s.token))
	s.Require().Equal(int64(1), batches[0].FromTokenID.Int64())
	s.Require().Equal(int64(2), batches[0].ToTokenID.Int64())
	s.Require().False(batches[0].Contains(big.NewInt(0)))
	s.Require().True(batches[0].Contains(big.NewInt(1)))
	s.Require().True(batches[0].Contains(big.NewInt(2)))
	s.Require().False(batches[0].Contains(big.NewInt(3)))

	s.T().Logf("ERC4906 Test06BatchUpdateRangeIsInclusive Result")
	s.T().Logf("\tBatchMetadataUpdate(%s, %s) from %s", batches[0].FromTokenID, batches[0].ToTokenID, batches[0].Contract)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC4906Suite) Test07BurnEmitsNoMetadataUpdate() {
	tokenID := big.NewInt(2)
	burnData, err := abi.NewFunction("burn", abi.NewTypes(abi.Uint256), nil).EncodeCall(tokenID)
	s.Require().NoError(err)
	cfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), cfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "burn reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	transfers, err := erc721.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].To.Equal(types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")))
	updates, err := ExtractMetadataUpdates(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(updates, "ERC-4906 recommends no MetadataUpdate on burn")

	gone, err := s.erc4906.TokenURI(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc721.NewTokenURIRequest(s.token, tokenID))
	s.Require().ErrorIs(err, erc721.ErrNonexistentToken)
	s.Require().Empty(gone)
	burnErr := err
	before, err := s.erc4906.TokenURI(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber-1)), erc721.NewTokenURIRequest(s.token, tokenID))
	s.Require().NoError(err)
	s.Require().Equal(s.NewBaseURI+"2", before)

	s.T().Logf("ERC4906 Test07BurnEmitsNoMetadataUpdate Result")
	s.T().Logf("\ttoken 2 was %q, after burn: %v", before, burnErr)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
