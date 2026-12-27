package nodeinterface

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type SetCodeSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	NodeInterfaceHex    string
	MulticallHex        string
	NicksFactoryHex     string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	AuthorityCount      int
	ByteCode            string
	Constructor         *abi.Function
	Salt                *types.Hash
	MintValue           *big.Int
	TransferValue       *big.Int
	NativeValue         *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client        rpc.Client
	ni            *NodeInterface
	nodeInterface *types.Address
	key           *types.PrivateKey
	from          *types.Address
	multicall     *types.Address
	nicks         *types.Address
	recipient     *types.Address
	token         *types.Address

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestSetCodeSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Arbitrum.NodeInterface == "" || c.Addresses.Standard.Multicall == "" || c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Arbitrum NodeInterface, Multicall3 or Nick's factory configured for this network")
	}

	suite.Run(t, &SetCodeSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		NodeInterfaceHex:    c.Addresses.Protocol.Arbitrum.NodeInterface,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		AuthorityCount:      3,
		ByteCode:            testenv.ERC20ByteCodeHex,
		Constructor:         abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		Salt:                core.Keccak256([]byte("go-evmkit-nodeinterface-setcode")),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(24), nil),
		TransferValue:       big.NewInt(1_000),
		NativeValue:         big.NewInt(1),
	})
}

func (s *SetCodeSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ni = New(s.client)
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.nodeInterface, err = types.NewAddressFromHex(s.NodeInterfaceHex)
	s.Require().NoError(err)
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])

	pricing, err := s.ni.GasEstimateL1Component(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewGasEstimateL1ComponentRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: chainId %s, sender %s, NodeInterface %s, Multicall3 %s, Nick's factory %s", s.ChainID, s.from, s.nodeInterface, s.multicall, s.nicks)
	s.T().Logf("SetupSuite: L2 base fee %s, L1 price per unit %s, recipient %s", pricing.BaseFee, pricing.L1BaseFeeEstimate, s.recipient)

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.Constructor.Inputs(), "evmkit nitro setcode token", "EVNST", uint8(18))
	s.Require().NoError(err)
	initCode := append(append([]byte{}, bytecode...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(runtime).Bytes())

	deployCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.nicks, big.NewInt(0), append(append([]byte{}, salt[:]...), initCode...)).
		WithGasLimitBuffer(s.LimitBuffer)
	deployHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), deployCfg, s.key)
	s.Require().NoError(err)
	deployReceipt, err := tx.WaitForReceipt(s.ctx, s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deployReceipt.Status, "deploy transaction reverted")
	deployPrice := deployReceipt.EffectiveGasPrice
	s.Require().NotNil(deployPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	s.token = eip1014.Address(s.nicks, salt, initCode)
	s.Require().Eventually(func() bool {
		var codeHex string
		if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", s.token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
			return false
		}
		code, err := encoding.Hex.Decode(codeHex)
		return err == nil && len(code) > 0
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)
	deployFields, err := DecodeReceiptFields(deployReceipt)
	s.Require().NoError(err)
	s.T().Logf("SetupSuite: deployed token %s (tx %s, block %d, gas %d, gasUsedForL1 %v)", s.token, deployHash, deployReceipt.BlockNumber, deployReceipt.GasUsed, deployFields.GasUsedForL1)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.MintValue)
	s.Require().NoError(err)
	var mintHash *types.Hash
	s.Require().Eventually(func() bool {
		mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
		mintHash, err = tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "mint not accepted")
	mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "mint transaction reverted")
	mintPrice := mintReceipt.EffectiveGasPrice
	s.Require().NotNil(mintPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.T().Logf("SetupSuite: minted %s to %s (tx %s)", s.MintValue, s.from, mintHash)
}

func (s *SetCodeSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(s.T().Context(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		authorities := make([]*types.Address, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authorities[i] = core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authorities[i].String(), rpc.BlockTagLatest, &nonceHex)))
			nonce, err := encoding.Hex.DecodeUint64(nonceHex)
			s.Require().NoError(err)
			revocations[i] = core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: nonce}
			s.Require().NoError(revocations[i].Sign(authorityKey))
		}

		config := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
		revokeHash, err := tx.Submit(ctx, s.client, NewSetCodeTxBuilder(s.nodeInterface), config, s.key)
		s.Require().NoError(err)
		revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
		revokePrice := revokeReceipt.EffectiveGasPrice
		s.Require().NotNil(revokePrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))

		atBlock := encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)
		for _, authority := range authorities {
			var codeHex string
			s.Require().Eventually(func() bool {
				return s.client.Call(ctx, rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
			}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the revocation block")
			s.Require().Equal("0x", codeHex, "authority %s still delegated after teardown", authority)
		}
		revokeFields, err := DecodeReceiptFields(revokeReceipt)
		s.Require().NoError(err)
		s.T().Logf("TearDownSuite: revoked %d delegations in one type-4 tx (tx %s, block %d, gas %d, gasUsedForL1 %v)", len(authorities), revokeHash, revokeReceipt.BlockNumber, revokeReceipt.GasUsed, revokeFields.GasUsedForL1)
	}

	if s.token != nil {
		balanceOfFn := abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
		burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
		for _, holder := range []*types.Address{s.from, s.recipient} {
			callData, err := balanceOfFn.EncodeCall(holder)
			s.Require().NoError(err)
			out, err := bind.Call(ctx, s.client, nil, s.token, callData)
			s.Require().NoError(err)
			balance := new(big.Int).SetBytes(out)
			if balance.Sign() == 0 {
				continue
			}
			burnData, err := burnFn.EncodeCall(holder, balance)
			s.Require().NoError(err)
			burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
			burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.key)
			s.Require().NoError(err)
			burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.T().Logf("TearDownSuite: burned %s of %s from %s (tx %s)", balance, s.token, holder, burnHash)
		}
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
		s.T().Logf("SetCodeSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *SetCodeSuite) Test01SubmitETHTransferDelegatesAuthority() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))

	config := tx.NewSetCodeTxConfigurator(s.from, s.recipient, s.NativeValue, nil, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	hash, err := tx.Submit(s.ctx, s.client, NewSetCodeTxBuilder(s.nodeInterface), config, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "set code transaction reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	beforeBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber - 1)
	var codeHex, nonceHex, afterHex, beforeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal("0xef0100"+encoding.Hex.Encode(s.multicall.Bytes()), strings.ToLower(codeHex))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x1", nonceHex)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("after", s.recipient.String(), atBlock, &afterHex)))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("before", s.recipient.String(), beforeBlock, &beforeHex)))
	after, err := encoding.Hex.DecodeBig(afterHex)
	s.Require().NoError(err)
	before, err := encoding.Hex.DecodeBig(beforeHex)
	s.Require().NoError(err)
	s.Require().Zero(s.NativeValue.Cmp(new(big.Int).Sub(after, before)))

	s.T().Logf("SetCode Test01SubmitETHTransferDelegatesAuthority Result")
	s.T().Logf("\tAuthority %s code %s nonce %s; recipient +%s wei", authority, codeHex, nonceHex, new(big.Int).Sub(after, before))
	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	s.T().Logf("\tTx %s (block %d, gas %d, gasUsedForL1 %v)", hash, receipt.BlockNumber, receipt.GasUsed, fields.GasUsedForL1)
}

func (s *SetCodeSuite) Test02PackSignBroadcastTokenTransfer() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))
	data, err := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool)).EncodeCall(s.recipient, s.TransferValue)
	s.Require().NoError(err)

	cfg := tx.NewSetCodeTxConfigurator(s.from, s.token, big.NewInt(0), data, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	packed, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)
	s.Require().Equal(core.SetCodeTxType, packed.Type())
	setCode, ok := packed.(*core.SetCodeTx)
	s.Require().True(ok)
	s.Require().Equal(data, setCode.Data)
	s.Require().Len(setCode.AuthList, 1)
	s.Require().NoError(packed.Sign(s.key))
	raw, err := packed.EncodeRLP()
	s.Require().NoError(err)
	hash, err := tx.Broadcast(s.ctx, s.client, raw)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "set code transaction reverted")
	s.Require().True(hash.Equal(receipt.TxHash))
	s.Require().LessOrEqual(receipt.GasUsed, packed.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	s.Require().Len(receipt.Logs, 1)
	log := receipt.Logs[0]
	s.Require().True(s.token.Equal(log.Address))
	s.Require().Len(log.Topics, 3)
	s.Require().True(core.Keccak256([]byte("Transfer(address,address,uint256)")).Equal(&log.Topics[0]))
	s.Require().True(types.NewHashFromBytes(append(make([]byte, 12), s.from.Bytes()...)).Equal(log.Topics[1].Copy()))
	s.Require().True(types.NewHashFromBytes(append(make([]byte, 12), s.recipient.Bytes()...)).Equal(log.Topics[2].Copy()))
	s.Require().Equal(s.TransferValue.FillBytes(make([]byte, 32)), log.Data)

	s.T().Logf("SetCode Test02PackSignBroadcastTokenTransfer Result")
	s.T().Logf("\tTransferred %s of %s to %s alongside one authorization", s.TransferValue, s.token, s.recipient)
	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	s.T().Logf("\tTx %s (%d signed bytes, block %d, gas %d / limit %d, gasUsedForL1 %v)", hash, len(raw), receipt.BlockNumber, receipt.GasUsed, packed.Gas(), fields.GasUsedForL1)
}

func (s *SetCodeSuite) Test03EstimateIncludesAuthorizationAndPosterGas() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))
	data, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
	s.Require().NoError(err)

	var plainHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHEstimateGas("plain", rpc.NewCallArgs(s.from.String(), "", encoding.Hex.EncodePrefixed(data)).WithTo(authority.String()), rpc.BlockTagLatest, nil, &plainHex)))
	plain, err := encoding.Hex.DecodeUint64(plainHex)
	s.Require().NoError(err)
	posterGas, err := s.ni.AuthorizationPosterGas(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAuthorizationPosterGasRequest(s.nodeInterface, authority, data, []core.Authorization{auth}))
	s.Require().NoError(err)
	txOnlyCfg := tx.NewSetCodeTxConfigurator(s.from, authority, big.NewInt(0), data, []core.Authorization{auth})
	txOnly, err := tx.NewSetCodeTxBuilder().Build(s.ctx, txOnlyCfg, s.client)
	s.Require().NoError(err)
	correctedCfg := tx.NewSetCodeTxConfigurator(s.from, authority, big.NewInt(0), data, []core.Authorization{auth})
	corrected, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, correctedCfg, s.client)
	s.Require().NoError(err)
	s.Require().Greater(txOnly.Gas(), plain, "the tx estimate includes the authorization cost")
	s.Require().GreaterOrEqual(corrected.Gas(), plain+25_000)

	sentCfg := tx.NewSetCodeTxConfigurator(s.from, authority, big.NewInt(0), data, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	sent, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, sentCfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(sent.Sign(s.key))
	raw, err := sent.EncodeRLP()
	s.Require().NoError(err)
	hash, err := tx.Broadcast(s.ctx, s.client, raw)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "set code transaction reverted")
	s.Require().Greater(receipt.GasUsed, plain)
	s.Require().LessOrEqual(receipt.GasUsed, sent.Gas())
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	var codeHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal("0xef0100"+encoding.Hex.Encode(s.multicall.Bytes()), strings.ToLower(codeHex))

	s.T().Logf("SetCode Test03EstimateIncludesAuthorizationAndPosterGas Result")
	s.T().Logf("\tEstimate without list %d, tx config %d, nodeinterface config %d (poster gas %d), sent limit %d, used %d", plain, txOnly.Gas(), corrected.Gas(), posterGas, sent.Gas(), receipt.GasUsed)
	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	s.T().Logf("\tTx %s (block %d, gasUsedForL1 %v)", hash, receipt.BlockNumber, fields.GasUsedForL1)
}

func (s *SetCodeSuite) Test04RevokeDelegation() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	delegate := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(delegate.Sign(authorityKey))
	delegateCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{delegate}).
		WithGasLimitBuffer(s.LimitBuffer)
	delegateHash, err := tx.Submit(s.ctx, s.client, NewSetCodeTxBuilder(s.nodeInterface), delegateCfg, s.key)
	s.Require().NoError(err)
	delegateReceipt, err := tx.WaitForReceipt(s.ctx, s.client, delegateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(delegateReceipt.Status, "delegation transaction reverted")
	delegatePrice := delegateReceipt.EffectiveGasPrice
	s.Require().NotNil(delegatePrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(delegatePrice, new(big.Int).SetUint64(delegateReceipt.GasUsed)))
	s.mu.Unlock()

	var delegatedHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), encoding.Hex.EncodeUint64(delegateReceipt.BlockNumber), &delegatedHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the delegation block")
	s.Require().Equal("0xef0100"+encoding.Hex.Encode(s.multicall.Bytes()), strings.ToLower(delegatedHex))

	revoke := core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: 1}
	s.Require().NoError(revoke.Sign(authorityKey))
	var revokeHash *types.Hash
	s.Require().Eventually(func() bool {
		revokeCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{revoke}).
			WithGasLimitBuffer(s.LimitBuffer)
		revokeHash, err = tx.Submit(s.ctx, s.client, NewSetCodeTxBuilder(s.nodeInterface), revokeCfg, s.key)
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "revocation not accepted by the estimating node")
	revokeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
	revokePrice := revokeReceipt.EffectiveGasPrice
	s.Require().NotNil(revokePrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)
	var revokedHex, nonceHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), atBlock, &revokedHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the revocation block")
	s.Require().Equal("0x", revokedHex)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x2", nonceHex)

	s.T().Logf("SetCode Test04RevokeDelegation Result")
	s.T().Logf("\tAuthority %s code %s -> %s, nonce %s", authority, delegatedHex, revokedHex, nonceHex)
	revokeFields, err := DecodeReceiptFields(revokeReceipt)
	s.Require().NoError(err)
	s.T().Logf("\tDelegate tx %s (gas %d), revoke tx %s (gas %d, gasUsedForL1 %v)", delegateHash, delegateReceipt.GasUsed, revokeHash, revokeReceipt.GasUsed, revokeFields.GasUsedForL1)
}

func (s *SetCodeSuite) Test05AuthorizationForOtherChainIsSkipped() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	foreign := core.Authorization{ChainID: new(big.Int).Add(s.ChainID, big.NewInt(1)), Address: s.multicall, Nonce: 0}
	s.Require().NoError(foreign.Sign(authorityKey))

	foreignCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{foreign}).WithGasLimitBuffer(s.LimitBuffer)
	_, err = NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, foreignCfg, s.client)
	s.Require().ErrorIs(err, tx.ErrAuthorizationChainID)

	placeholder := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(placeholder.Sign(authorityKey))
	cfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{placeholder}).
		WithGasLimitBuffer(s.LimitBuffer)
	packed, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)
	setCode, ok := packed.(*core.SetCodeTx)
	s.Require().True(ok)
	setCode.AuthList = []core.Authorization{foreign}
	s.Require().NoError(setCode.Sign(s.key))
	raw, err := setCode.EncodeRLP()
	s.Require().NoError(err)
	hash, err := tx.Broadcast(s.ctx, s.client, raw)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "a skipped authorization must not revert the transaction")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	var codeHex, nonceHex string
	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal("0x", codeHex)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x0", nonceHex)

	s.T().Logf("SetCode Test05AuthorizationForOtherChainIsSkipped Result")
	s.T().Logf("\tPack rejected chainId %s; forced tx %s applied nothing to %s (code %s, nonce %s)", foreign.ChainID, hash, authority, codeHex, nonceHex)
}

func (s *SetCodeSuite) Test06SelfSponsoredDelegation() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 1}
	s.Require().NoError(auth.Sign(authorityKey))
	data, err := abi.NewFunction("getBlockNumber", nil, abi.NewTypes(abi.Uint256)).EncodeCall()
	s.Require().NoError(err)

	selfTx, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, tx.NewSetCodeTxConfigurator(authority, authority, big.NewInt(0), data, []core.Authorization{auth}).
		WithChainID(s.ChainID).
		WithNonce(0).
		WithGasLimitBuffer(s.LimitBuffer), s.client)
	s.Require().NoError(err)
	funding := new(big.Int).Mul(selfTx.MaxFee(), big.NewInt(2))
	fundCfg := tx.NewDynamicFeeTxConfigurator(s.from, authority, funding, nil).WithGasLimitBuffer(s.LimitBuffer)
	fundHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), fundCfg, s.key)
	s.Require().NoError(err)
	fundReceipt, err := tx.WaitForReceipt(s.ctx, s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fundReceipt.Status, "funding transaction reverted")
	fundPrice := fundReceipt.EffectiveGasPrice
	s.Require().NotNil(fundPrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fundPrice, new(big.Int).SetUint64(fundReceipt.GasUsed)))
	s.totalFee.Add(s.totalFee, funding)
	s.mu.Unlock()

	s.Require().NoError(selfTx.Sign(authorityKey))
	raw, err := selfTx.EncodeRLP()
	s.Require().NoError(err)
	var hash *types.Hash
	deadline := time.Now().Add(20 * time.Second)
	for {
		hash, err = tx.Broadcast(s.ctx, s.client, raw)
		if err == nil || time.Now().After(deadline) {
			break
		}
		time.Sleep(s.ReceiptPollInterval)
	}
	s.Require().NoError(err, "self-sponsored tx not accepted after funding 2x MaxFee; Nitro's L1 cost lives inside the gas limit")
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "self-sponsored set code transaction reverted")
	s.Require().LessOrEqual(receipt.GasUsed, selfTx.Gas())
	s.mu.Lock()
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	var codeHex, nonceHex string
	s.Require().Eventually(func() bool {
		return s.client.Call(s.ctx, rpc.ETHGetCode("code", authority.String(), atBlock, &codeHex)) == nil
	}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
	s.Require().Equal("0xef0100"+encoding.Hex.Encode(s.multicall.Bytes()), strings.ToLower(codeHex))
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), atBlock, &nonceHex)))
	s.Require().Equal("0x2", nonceHex, "the tx and its own authorization each advance the nonce")

	s.T().Logf("SetCode Test06SelfSponsoredDelegation Result")
	s.T().Logf("\tAuthority %s funded %s wei (2x MaxFee, tx %s), self-delegated in %s; code %s, nonce %s", authority, funding, fundHash, hash, codeHex, nonceHex)
	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	s.T().Logf("\tGas limit %d, used %d, gasUsedForL1 %v", selfTx.Gas(), receipt.GasUsed, fields.GasUsedForL1)
}

func (s *SetCodeSuite) Test07BuilderDelegatesSeveralAuthoritiesWithCalldata() {
	auths := make([]core.Authorization, s.AuthorityCount)
	keys := make([]*types.PrivateKey, s.AuthorityCount)
	for i := range auths {
		key, err := types.GeneratePrivateKey()
		s.Require().NoError(err)
		auths[i] = core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
		s.Require().NoError(auths[i].Sign(key))
		keys[i] = key
	}
	data := make([]byte, 96)
	for i := 0; i < len(data); i += 32 {
		copy(data[i:], core.Keccak256([]byte{byte(i), 0x42}).Bytes())
	}

	withoutAuth, err := s.ni.GasEstimateComponents(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewGasEstimateComponentsRequest(s.nodeInterface, s.recipient, false, data))
	s.Require().NoError(err)
	posterGas, err := s.ni.AuthorizationPosterGas(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAuthorizationPosterGasRequest(s.nodeInterface, s.recipient, data, auths))
	s.Require().NoError(err)
	var tmpl tx.Template = NewSetCodeTemplate(s.nodeInterface, tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, auths).WithGasLimitBuffer(s.LimitBuffer))
	sent, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tmpl), s.recipient, data)
	s.Require().NoError(err)
	hash, err := sent.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegation reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, keys...)
	s.mu.Unlock()

	setCode, ok := sent.(*core.SetCodeTx)
	s.Require().True(ok)
	s.Require().Equal(data, setCode.Data)
	s.Require().Len(setCode.AuthList, s.AuthorityCount)
	s.Require().LessOrEqual(receipt.GasUsed, sent.Gas())
	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	usedForL1 := fields.GasUsedForL1.Uint64()
	if withoutAuth.L1BaseFeeEstimate.Sign() > 0 {
		s.Require().Greater(usedForL1, withoutAuth.GasEstimateForL1, "the plain estimate misses the authorization bytes")
		s.Require().LessOrEqual(usedForL1, withoutAuth.GasEstimateForL1+posterGas, "the poster gas covers them")
	} else {
		s.Require().Zero(withoutAuth.GasEstimateForL1)
		s.Require().Zero(posterGas)
	}
	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	for _, key := range keys {
		var codeHex string
		s.Require().Eventually(func() bool {
			return s.client.Call(s.ctx, rpc.ETHGetCode("code", core.PubkeyToAddress(key.PublicKey()).String(), atBlock, &codeHex)) == nil
		}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the receipt block")
		s.Require().Equal("0xef0100"+encoding.Hex.Encode(s.multicall.Bytes()), strings.ToLower(codeHex))
	}

	s.T().Logf("SetCode Test07BuilderDelegatesSeveralAuthoritiesWithCalldata Result")
	s.T().Logf("\t%d authorities delegated with %d bytes of calldata in tx %s (block %d)", s.AuthorityCount, len(data), hash, receipt.BlockNumber)
	s.T().Logf("\tL1 price per unit %s; L1 gas: plain estimate %d, poster gas added %d, receipt gasUsedForL1 %d; gas limit %d, used %d", withoutAuth.L1BaseFeeEstimate, withoutAuth.GasEstimateForL1, posterGas, usedForL1, sent.Gas(), receipt.GasUsed)
}

func (s *SetCodeSuite) Test08ConfigRevokesSeveralAuthorities() {
	s.mu.Lock()
	keys := append([]*types.PrivateKey{}, s.authorities...)
	s.mu.Unlock()
	if len(keys) < 2 {
		s.T().Skip("earlier tests left fewer than two delegated authorities")
	}

	revocations := make([]core.Authorization, len(keys))
	for i, key := range keys {
		var nonceHex string
		s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionCount("nonce", core.PubkeyToAddress(key.PublicKey()).String(), rpc.BlockTagLatest, &nonceHex)))
		nonce, err := encoding.Hex.DecodeUint64(nonceHex)
		s.Require().NoError(err)
		revocations[i] = core.Authorization{ChainID: s.ChainID, Address: types.ZeroAddress(), Nonce: nonce}
		s.Require().NoError(revocations[i].Sign(key))
	}

	withoutAuth, err := s.ni.GasEstimateComponents(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewGasEstimateComponentsRequest(s.nodeInterface, s.recipient, false, nil))
	s.Require().NoError(err)
	posterGas, err := s.ni.AuthorizationPosterGas(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAuthorizationPosterGasRequest(s.nodeInterface, s.recipient, nil, revocations))
	s.Require().NoError(err)
	plainCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
	plain, err := tx.NewSetCodeTxBuilder().Build(s.ctx, plainCfg, s.client)
	s.Require().NoError(err)
	cfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
	packed, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, cfg, s.client)
	s.Require().NoError(err)
	s.Require().NoError(packed.Sign(s.key))
	raw, err := packed.EncodeRLP()
	s.Require().NoError(err)
	hash, err := tx.Broadcast(s.ctx, s.client, raw)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "revocation reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = nil
	s.mu.Unlock()

	fields, err := DecodeReceiptFields(receipt)
	s.Require().NoError(err)
	usedForL1 := fields.GasUsedForL1.Uint64()
	if withoutAuth.L1BaseFeeEstimate.Sign() > 0 {
		s.Require().Greater(usedForL1, withoutAuth.GasEstimateForL1, "the plain estimate misses the authorization bytes")
		s.Require().LessOrEqual(usedForL1, withoutAuth.GasEstimateForL1+posterGas, "the poster gas covers them")
	} else {
		s.Require().Zero(withoutAuth.GasEstimateForL1)
		s.Require().Zero(posterGas)
	}
	s.Require().LessOrEqual(receipt.GasUsed, packed.Gas())
	atBlock := encoding.Hex.EncodeUint64(receipt.BlockNumber)
	for _, key := range keys {
		var codeHex string
		s.Require().Eventually(func() bool {
			return s.client.Call(s.ctx, rpc.ETHGetCode("code", core.PubkeyToAddress(key.PublicKey()).String(), atBlock, &codeHex)) == nil
		}, 20*time.Second, s.ReceiptPollInterval, "authority code not readable at the revocation block")
		s.Require().Equal("0x", codeHex)
	}

	s.T().Logf("SetCode Test08ConfigRevokesSeveralAuthorities Result")
	s.T().Logf("\tRevoked %d delegations in tx %s (%d signed bytes, block %d)", len(keys), hash, len(raw), receipt.BlockNumber)
	s.T().Logf("\tGas limit: tx config %d, nodeinterface config %d (+%d poster gas before the %d%% buffer); used %d", plain.Gas(), packed.Gas(), posterGas, s.LimitBuffer, receipt.GasUsed)
	s.T().Logf("\tL1 price per unit %s; L1 gas: plain estimate %d, receipt gasUsedForL1 %d", withoutAuth.L1BaseFeeEstimate, withoutAuth.GasEstimateForL1, usedForL1)
}

func (s *SetCodeSuite) Test09ExtraGasStacksOnPosterGas() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))
	var latestHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &latestHex)))
	extra := uint64(40_000)

	withoutCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{auth})
	without, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, withoutCfg, s.client)
	s.Require().NoError(err)
	withCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{auth}).WithExtraGas(extra)
	with, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, withCfg, s.client)
	s.Require().NoError(err)
	s.Require().InDelta(float64(without.Gas()+extra), float64(with.Gas()), float64(without.Gas())/5)
	s.Require().Greater(with.Gas(), without.Gas()+extra/2)

	s.Require().NoError(with.Sign(s.key))
	raw, err := with.EncodeRLP()
	s.Require().NoError(err)
	hash, err := tx.Broadcast(s.ctx, s.client, raw)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegation reverted")
	s.Require().Less(receipt.GasUsed, with.Gas()-extra/2, "the extra gas is headroom, not spent")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	s.T().Logf("SetCode Test09ExtraGasStacksOnPosterGas Result")
	s.T().Logf("\tGas limit without extra %d, with %d extra %d; used %d (tx %s)", without.Gas(), extra, with.Gas(), receipt.GasUsed, hash)
}

func (s *SetCodeSuite) Test10ExplicitLimitSkipsNodeInterface() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	auth := core.Authorization{ChainID: s.ChainID, Address: s.multicall, Nonce: 0}
	s.Require().NoError(auth.Sign(authorityKey))

	estimatedCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{auth}).WithGasLimitBuffer(s.LimitBuffer)
	estimated, err := NewSetCodeTxBuilder(s.nodeInterface).Build(s.ctx, estimatedCfg, s.client)
	s.Require().NoError(err)
	limit := estimated.Gas() + 7
	wrong := types.MustNewAddressFromHex("0x00000000000000000000000000000000000000C9")
	cfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{auth}).
		WithGasLimit(limit).
		WithExtraGas(1_000_000)
	packed, err := NewSetCodeTxBuilder(wrong).Build(s.ctx, cfg, s.client)
	s.Require().NoError(err, "an explicit limit must not touch the (wrong) NodeInterface")
	s.Require().Equal(limit, packed.Gas())
	unlimitedCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{auth})
	_, err = NewSetCodeTxBuilder(wrong).Build(s.ctx, unlimitedCfg, s.client)
	s.Require().Error(err, "without a limit the wrong NodeInterface is called and fails")

	s.Require().NoError(packed.Sign(s.key))
	raw, err := packed.EncodeRLP()
	s.Require().NoError(err)
	hash, err := tx.Broadcast(s.ctx, s.client, raw)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegation reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	var signed core.TransactionInfo
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionByHash("tx", hash.String(), &signed)))
	s.Require().True(signed.Found())
	s.Require().Equal(limit, signed.Gas)
	s.Require().Equal(uint8(4), signed.Type)
	s.Require().IsType(&core.SetCodeTx{}, signed.Tx)

	s.T().Logf("SetCode Test10ExplicitLimitSkipsNodeInterface Result")
	s.T().Logf("\tExplicit limit %d sent as-is with a wrong NodeInterface and 1M extra gas ignored; used %d (tx %s)", limit, receipt.GasUsed, hash)
}
