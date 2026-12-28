package calibur

import (
	"context"
	"encoding/json/v2"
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
	"github.com/ninja-protocol-labs/go-evmkit/protocols/arbitrum/nodeinterface"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip1014"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip7702"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc7821"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type CaliburSuite struct {
	suite.Suite

	FeePayerPrivateKeyHex string
	RPCURL                string
	ChainID               *big.Int
	CaliburHex            string
	NicksFactoryHex       string
	NativeSymbol          string
	NativeDecimals        int
	Timeout               time.Duration
	ReceiptPollInterval   time.Duration
	ReceiptTimeout        time.Duration
	LimitBuffer           uint64
	NodeInterfaceHex      string

	nodeInterface    *types.Address
	TokenByteCode    string
	TokenConstructor *abi.Function
	MintValue        *big.Int

	client    rpc.Client
	feePayer  *types.PrivateKey
	from      *types.Address
	calibur   *types.Address
	nicks     *types.Address
	token     *types.Address
	spender   *types.Address
	recipient *types.Address
	runtime   []byte

	mu          *sync.Mutex
	totalFee    *big.Int
	authorities []*types.PrivateKey
}

func TestCaliburSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Uniswap.Calibur == "" || c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Calibur or Nick's factory configured for this network")
	}

	suite.Run(t, &CaliburSuite{
		FeePayerPrivateKeyHex: c.ActorPrivateKeyHex,
		RPCURL:                c.RPCURL,
		ChainID:               big.NewInt(int64(c.Constant.ChainID)),
		CaliburHex:            c.Addresses.Protocol.Uniswap.Calibur,
		NicksFactoryHex:       c.Addresses.Standard.NicksFactory,
		NativeSymbol:          c.Constant.NativeSymbol,
		NativeDecimals:        c.Constant.NativeDecimals,
		Timeout:               10 * time.Minute,
		ReceiptPollInterval:   c.Constant.ReceiptPollInterval,
		ReceiptTimeout:        c.Constant.ReceiptTimeout,
		LimitBuffer:           130,
		NodeInterfaceHex:      c.Addresses.Protocol.Arbitrum.NodeInterface,
		TokenByteCode:         testenv.ERC20ByteCodeHex,
		TokenConstructor:      abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Uint8), nil),
		MintValue:             new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
	})
}

func (s *CaliburSuite) SetupSuite() {
	if s.NodeInterfaceHex != "" {
		nodeInterface, err := types.NewAddressFromHex(s.NodeInterfaceHex)
		s.Require().NoError(err)
		s.nodeInterface = nodeInterface
	}

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	var err error
	s.feePayer, err = types.NewPrivateKeyFromHex(s.FeePayerPrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.feePayer.PublicKey())
	s.calibur, err = types.NewAddressFromHex(s.CaliburHex)
	s.Require().NoError(err)
	s.nicks, err = types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	s.runtime = fmt.Appendf(nil, "go-evmkit-calibur-%d", time.Now().UnixNano())
	s.spender = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-spender", s.runtime)).Bytes()[12:])
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", s.runtime)).Bytes()[12:])

	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(s.calibur))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.ContractCode, code.Kind, "no Calibur code at %s", s.calibur)

	tokenCode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.TokenConstructor.Inputs(), "evmkit calibur test token", "EVCAL", uint8(18))
	s.Require().NoError(err)
	initCode := append(append([]byte{}, tokenCode...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-setup-token", s.runtime)).Bytes())
	deployCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.nicks, big.NewInt(0), append(append([]byte{}, salt[:]...), initCode...)).
		WithGasLimitBuffer(s.LimitBuffer)
	deployHash, err := tx.Submit(s.T().Context(), s.client, tx.NewDynamicFeeTxBuilder(), deployCfg, s.feePayer)
	s.Require().NoError(err)
	deployReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deployReceipt.Status, "token deploy reverted")
	deployPrice := deployReceipt.EffectiveGasPrice
	s.Require().NotNil(deployPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	s.token = eip1014.Address(s.nicks, salt, initCode)
	s.Require().Eventually(func() bool {
		code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), nil, eip7702.NewGetDelegationRequest(s.token))
		return err == nil && code.Kind == eip7702.ContractCode
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at token %s", s.token)
	s.T().Logf("SetupSuite: fee payer %s, Calibur %s, token %s", s.from, s.calibur, s.token)
}

func (s *CaliburSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if len(s.authorities) > 0 {
		revocations := make([]core.Authorization, len(s.authorities))
		for i, authorityKey := range s.authorities {
			authority := core.PubkeyToAddress(authorityKey.PublicKey())
			var nonceHex string
			s.Require().NoError(s.client.Call(ctx, rpc.ETHGetTransactionCount("nonce", authority.String(), rpc.BlockTagLatest, &nonceHex)))
			nonce, err := encoding.Hex.DecodeBig(nonceHex)
			s.Require().NoError(err)
			revocation, err := eip7702.NewRevocation(s.ChainID, nonce.Uint64())
			s.Require().NoError(err)
			s.Require().NoError(revocation.Sign(authorityKey))
			revocations[i] = *revocation
		}
		revokeCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, revocations).WithGasLimitBuffer(s.LimitBuffer)
		var revokeBuilder tx.Builder = tx.NewSetCodeTxBuilder()
		if s.nodeInterface != nil {
			revokeBuilder = nodeinterface.NewSetCodeTxBuilder(s.nodeInterface)
		}
		revokeHash, err := tx.Submit(ctx, s.client, revokeBuilder, revokeCfg, s.feePayer)
		s.Require().NoError(err)
		revokeReceipt, err := tx.WaitForReceipt(ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(revokeReceipt.Status, "revocation transaction reverted")
		revokePrice := revokeReceipt.EffectiveGasPrice
		s.Require().NotNil(revokePrice)
		s.mu.Lock()
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(revokePrice, new(big.Int).SetUint64(revokeReceipt.GasUsed)))
		s.mu.Unlock()
		s.T().Logf("TearDownSuite: revoked %d delegations (tx %s)", len(revocations), revokeHash)
	}

	if s.token != nil {
		holders := []*types.Address{s.from, s.recipient}
		for _, authorityKey := range s.authorities {
			holders = append(holders, core.PubkeyToAddress(authorityKey.PublicKey()))
		}
		burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
		for _, holder := range holders {
			balance, err := erc20.New(s.client).BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(s.token, holder))
			s.Require().NoError(err)
			if balance.Sign() == 0 {
				continue
			}
			burnData, err := burnFn.EncodeCall(holder, balance)
			s.Require().NoError(err)
			burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, s.token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
			burnHash, err := tx.Submit(ctx, s.client, tx.NewDynamicFeeTxBuilder(), burnCfg, s.feePayer)
			s.Require().NoError(err)
			burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.mu.Lock()
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.mu.Unlock()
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
		s.T().Logf("CaliburSuite total fee spent by the fee payer: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *CaliburSuite) Test01DomainSeparatorMatchesLocalDomain() {
	onchain, err := New(s.client).DomainSeparator(s.T().Context(), nil, NewDomainSeparatorRequest(s.calibur))
	s.Require().NoError(err)
	local, err := eip712.DomainSeparator(NewCaliburDomain(s.ChainID, s.calibur, s.calibur, 0))
	s.Require().NoError(err)
	s.Require().True(onchain.Equal(local))

	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	delegated, err := New(s.client).DomainSeparator(s.T().Context(), bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator)), NewDomainSeparatorRequest(authority))
	s.Require().NoError(err)
	delegatedLocal, err := eip712.DomainSeparator(NewCaliburDomain(s.ChainID, authority, s.calibur, 0))
	s.Require().NoError(err)
	s.Require().True(delegated.Equal(delegatedLocal))
	s.Require().False(onchain.Equal(delegated))

	s.T().Logf("Calibur Test01DomainSeparatorMatchesLocalDomain Result")
	s.T().Logf("\tImplementation %s, delegated %s %s", onchain, authority, delegated)
}

func (s *CaliburSuite) Test02FeePayerRunsTokenLifecycle() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	auth, err := eip7702.NewAuthorization(s.ChainID, s.calibur, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(authorityKey))
	s.Require().NoError(eip7702.CheckAuthorization(auth, authority, s.ChainID, s.calibur))

	tokenCode, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(s.TokenConstructor.Inputs(), "evmkit calibur batch token", "EVCB", uint8(18))
	s.Require().NoError(err)
	initCode := append(append([]byte{}, tokenCode...), args...)
	var salt [32]byte
	copy(salt[:], core.Keccak256(fmt.Appendf(nil, "%s-batch-token", s.runtime)).Bytes())
	batchToken := eip1014.Address(s.nicks, salt, initCode)

	mintValue := big.NewInt(1_000_000)
	approveValue := big.NewInt(400_000)
	transferValue := big.NewInt(300_000)
	burnValue := big.NewInt(100_000)
	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(authority, mintValue)
	s.Require().NoError(err)
	approveData, err := erc20.EncodeApprove(s.spender, approveValue)
	s.Require().NoError(err)
	transferData, err := erc20.EncodeTransfer(s.recipient, transferValue)
	s.Require().NoError(err)
	burnData, err := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(authority, burnValue)
	s.Require().NoError(err)

	nonce, err := PackNonce(big.NewInt(0), 0)
	s.Require().NoError(err)
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{
		*erc7821.NewCall(s.nicks, nil, append(append([]byte{}, salt[:]...), initCode...)),
		*erc7821.NewCall(batchToken, nil, mintData),
		*erc7821.NewCall(batchToken, nil, approveData),
		*erc7821.NewCall(batchToken, nil, transferData),
		*erc7821.NewCall(batchToken, nil, burnData),
	}, true), nonce, RootKeyHash(), s.from, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), authorityKey)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	cfg := tx.NewSetCodeTxConfigurator(nil, nil, nil, nil, []core.Authorization{*auth}).
		WithGasLimitBuffer(s.LimitBuffer)
	var tmpl tx.Template = cfg
	if s.nodeInterface != nil {
		tmpl = nodeinterface.NewSetCodeTemplate(s.nodeInterface, cfg)
	}
	signed, err := New(s.client).ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.feePayer, tmpl), NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.T().Logf("Test02FeePayerRunsTokenLifecycle: fee payer sent delegate+signed batch for %s, tx %s", authority, hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "fee-paid batch reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 3)
	s.Require().True(transfers[0].From.IsZero())
	s.Require().True(transfers[0].To.Equal(authority))
	s.Require().Zero(transfers[0].Value.Cmp(mintValue))
	s.Require().True(transfers[1].From.Equal(authority))
	s.Require().True(transfers[1].To.Equal(s.recipient))
	s.Require().Zero(transfers[1].Value.Cmp(transferValue))
	s.Require().True(transfers[2].From.Equal(authority))
	s.Require().True(transfers[2].To.IsZero())
	s.Require().Zero(transfers[2].Value.Cmp(burnValue))
	for _, transfer := range transfers {
		s.Require().True(transfer.Contract.Equal(batchToken))
	}
	approvals, err := erc20.ExtractApprovals(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(approvals, 1)
	s.Require().True(approvals[0].Owner.Equal(authority))
	s.Require().True(approvals[0].Spender.Equal(s.spender))
	s.Require().Zero(approvals[0].Value.Cmp(approveValue))

	atBlock := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	balance, err := erc20.New(s.client).BalanceOf(s.T().Context(), atBlock, erc20.NewBalanceOfRequest(batchToken, authority))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(new(big.Int).Sub(new(big.Int).Sub(mintValue, transferValue), burnValue)))

	var nativeHex, nonceHex string
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetBalance("native", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nativeHex)))
	s.Require().Equal("0x0", nativeHex, "the account must not pay anything")
	s.Require().NoError(s.client.Call(s.T().Context(), rpc.ETHGetTransactionCount("nonce", authority.String(), encoding.Hex.EncodeUint64(receipt.BlockNumber), &nonceHex)))
	s.Require().Equal("0x1", nonceHex, "only the authorization advances the account nonce")

	seq, err := New(s.client).GetSeq(s.T().Context(), atBlock, NewGetSeqRequest(authority, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), seq.Int64())
	code, err := eip7702.NewEIP7702(s.client).GetDelegation(s.T().Context(), atBlock, eip7702.NewGetDelegationRequest(authority))
	s.Require().NoError(err)
	s.Require().Equal(eip7702.DelegatedCode, code.Kind)
	s.Require().True(s.calibur.Equal(code.Delegate))

	s.T().Logf("Calibur Test02FeePayerRunsTokenLifecycle Result")
	s.T().Logf("\tAccount %s (0 native) deployed %s, minted %s, approved %s, transferred %s, burned %s", authority, batchToken, mintValue, approveValue, transferValue, burnValue)
	s.T().Logf("\tFee payer %s paid for tx %s (block %d, gas %d)", s.from, hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *CaliburSuite) Test03SignedBatchCannotBeReplayed() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())

	auth, err := eip7702.NewAuthorization(s.ChainID, s.calibur, 0)
	s.Require().NoError(err)
	s.Require().NoError(auth.Sign(authorityKey))
	delegateCfg := tx.NewSetCodeTxConfigurator(s.from, s.recipient, big.NewInt(0), nil, []core.Authorization{*auth}).WithGasLimitBuffer(s.LimitBuffer)
	var delegateBuilder tx.Builder = tx.NewSetCodeTxBuilder()
	if s.nodeInterface != nil {
		delegateBuilder = nodeinterface.NewSetCodeTxBuilder(s.nodeInterface)
	}
	delegateHash, err := tx.Submit(s.T().Context(), s.client, delegateBuilder, delegateCfg, s.feePayer)
	s.Require().NoError(err)
	delegateReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, delegateHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(delegateReceipt.Status, "delegation reverted")
	delegatePrice := delegateReceipt.EffectiveGasPrice
	s.Require().NotNil(delegatePrice)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(delegatePrice, new(big.Int).SetUint64(delegateReceipt.GasUsed)))
	s.authorities = append(s.authorities, authorityKey)
	s.mu.Unlock()

	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(42))
	s.Require().NoError(err)
	nonce, err := PackNonce(big.NewInt(0), 0)
	s.Require().NoError(err)
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), nonce, RootKeyHash(), nil, nil)
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), authorityKey)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)
	req := NewExecuteSignedRequest(authority, signedCall, wrapped)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	var hash *types.Hash
	s.Require().Eventually(func() bool {
		var sentTx core.Transaction
		sentTx, err = New(s.client).ExecuteSigned(s.T().Context(), bind.NewTransactOptions(s.feePayer, tmpl), req)
		if err == nil {
			hash, err = sentTx.Hash()
		}
		return err == nil
	}, 20*time.Second, s.ReceiptPollInterval, "signed batch not accepted after delegation")
	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "signed batch reverted")
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	atBlock := bind.NewCallOptions().WithFrom(s.from).WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	err = New(s.client).CallExecuteSigned(s.T().Context(), atBlock, req)
	s.Require().ErrorIs(err, ErrInvalidNonce)
	seq, err := New(s.client).GetSeq(s.T().Context(), atBlock, NewGetSeqRequest(authority, big.NewInt(0)))
	s.Require().NoError(err)
	s.Require().Equal(int64(1), seq.Int64())

	s.T().Logf("Calibur Test03SignedBatchCannotBeReplayed Result")
	s.T().Logf("\tAccount %s ran nonce 0 once (tx %s); replay: %v", authority, hash, err)
}

func (s *CaliburSuite) Test04AcceptsBatchForNamedExecutor() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer := authorityKey
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), big.NewInt(0), RootKeyHash(), s.from, big.NewInt(time.Now().Add(time.Hour).Unix()))
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().NoError(err)
	s.T().Logf("Calibur Test04AcceptsBatchForNamedExecutor Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test05RejectsOtherSigner() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), big.NewInt(0), RootKeyHash(), nil, nil)
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("Calibur Test05RejectsOtherSigner Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test06RejectsOtherExecutor() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer := authorityKey
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), big.NewInt(0), RootKeyHash(), s.recipient, nil)
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().ErrorIs(err, ErrUnauthorized)
	s.T().Logf("Calibur Test06RejectsOtherExecutor Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test07RejectsExpiredBatch() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer := authorityKey
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), big.NewInt(0), RootKeyHash(), nil, big.NewInt(1))
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().ErrorIs(err, ErrSignatureExpired)
	s.T().Logf("Calibur Test07RejectsExpiredBatch Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test08RejectsFutureNonce() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer := authorityKey
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), big.NewInt(1), RootKeyHash(), nil, nil)
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().ErrorIs(err, ErrInvalidNonce)
	s.T().Logf("Calibur Test08RejectsFutureNonce Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test09RejectsCallsChangedAfterSigning() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer := authorityKey
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData)}, true), big.NewInt(0), RootKeyHash(), nil, nil)
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)
	transferData, err := erc20.EncodeTransfer(s.recipient, big.NewInt(1))
	s.Require().NoError(err)
	signedCall.BatchedCall.Calls = []erc7821.Call{*erc7821.NewCall(s.token, nil, transferData)}

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().ErrorIs(err, ErrInvalidSignature)
	s.T().Logf("Calibur Test09RejectsCallsChangedAfterSigning Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test10InnerRevertUnwrapsToTokenError() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithFrom(s.from).WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))
	approveData, err := erc20.EncodeApprove(s.spender, big.NewInt(1))
	s.Require().NoError(err)
	signer := authorityKey
	transferData, err := erc20.EncodeTransfer(s.recipient, big.NewInt(1))
	s.Require().NoError(err)
	signedCall := NewSignedBatchedCall(*NewBatchedCall([]erc7821.Call{*erc7821.NewCall(s.token, nil, approveData), *erc7821.NewCall(s.token, nil, transferData)}, true), big.NewInt(0), RootKeyHash(), nil, nil)
	sig, err := signedCall.Sign(NewCaliburDomain(s.ChainID, authority, s.calibur, 0), signer)
	s.Require().NoError(err)
	wrapped, err := WrapSignature(sig.LegacyBytes(), nil)
	s.Require().NoError(err)

	err = New(s.client).CallExecuteSigned(s.T().Context(), opts, NewExecuteSignedRequest(authority, signedCall, wrapped))
	s.Require().ErrorIs(err, ErrCallFailed)
	reason, ok := CallFailedReason(err)
	s.Require().True(ok)
	raw, marshalErr := json.Marshal(encoding.Hex.EncodePrefixed(reason))
	s.Require().NoError(marshalErr)
	s.Require().ErrorIs(erc20.MapRevertError(&rpc.ResponseError{Code: 3, Message: "execution reverted", Data: raw}), erc20.ErrInsufficientBalance)
	s.T().Logf("Calibur Test10InnerRevertUnwrapsToTokenError Result")
	s.T().Logf("\tAccount %s (override-delegated): %v", authority, err)
}

func (s *CaliburSuite) Test11EIP712DomainMatchesLocalDomain() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(authority, designator))

	reported, err := New(s.client).EIP712Domain(s.T().Context(), opts, erc5267.NewEIP712DomainRequest(authority))
	s.Require().NoError(err)
	domain, err := reported.Domain()
	s.Require().NoError(err)
	local := NewCaliburDomain(s.ChainID, authority, s.calibur, 0)
	s.Require().Equal(local.Name, domain.Name)
	s.Require().Equal(local.Version, domain.Version)
	s.Require().Zero(local.ChainID.Cmp(domain.ChainID))
	s.Require().True(local.VerifyingContract.Equal(domain.VerifyingContract))
	s.Require().True(local.Salt.Equal(domain.Salt))

	reportedSeparator, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)
	localSeparator, err := eip712.DomainSeparator(local)
	s.Require().NoError(err)
	s.Require().True(localSeparator.Equal(reportedSeparator))
	onchain, err := New(s.client).DomainSeparator(s.T().Context(), opts, NewDomainSeparatorRequest(authority))
	s.Require().NoError(err)
	s.Require().True(onchain.Equal(reportedSeparator))

	s.T().Logf("Calibur Test11EIP712DomainMatchesLocalDomain Result")
	s.T().Logf("\tAccount %s (override-delegated): fields 0x%02x, name %q, version %q, salt %s -> separator %s", authority, reported.Fields, reported.Name, reported.Version, reported.Salt, onchain)
}

func (s *CaliburSuite) Test12ERC7821SurfaceIsPromoted() {
	authorityKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	authority := core.PubkeyToAddress(authorityKey.PublicKey())
	designator, err := eip7702.EncodeDelegation(s.calibur)
	s.Require().NoError(err)
	override := rpc.NewStateOverride().WithCode(authority, designator)
	opts := bind.NewCallOptions().WithStateOverride(override)

	var client ICalibur = New(s.client)
	batch, err := client.SupportsExecutionMode(s.T().Context(), opts, erc7821.NewSupportsExecutionModeRequest(authority, erc7821.ModeBatch()))
	s.Require().NoError(err)
	s.Require().True(batch)
	withOpData, err := client.SupportsExecutionMode(s.T().Context(), opts, erc7821.NewSupportsExecutionModeRequest(authority, erc7821.ModeBatchWithOpData()))
	s.Require().NoError(err)
	s.Require().False(withOpData)
	batchOfBatches, err := client.SupportsExecutionMode(s.T().Context(), opts, erc7821.NewSupportsExecutionModeRequest(authority, erc7821.ModeBatchOfBatches()))
	s.Require().NoError(err)
	s.Require().False(batchOfBatches)

	balanceOfData, err := erc20.EncodeBalanceOf(authority)
	s.Require().NoError(err)
	executionData, err := erc7821.EncodeExecutionData([]erc7821.Call{*erc7821.NewCall(s.token, nil, balanceOfData)})
	s.Require().NoError(err)
	selfOpts := bind.NewCallOptions().WithFrom(authority).WithStateOverride(override)
	s.Require().NoError(client.CallExecute(s.T().Context(), selfOpts, erc7821.NewExecuteRequest(authority, erc7821.ModeBatch(), executionData)))

	opDataExecution, err := erc7821.EncodeExecutionDataWithOpData([]erc7821.Call{*erc7821.NewCall(s.token, nil, balanceOfData)}, []byte{0x01})
	s.Require().NoError(err)
	err = client.CallExecute(s.T().Context(), selfOpts, erc7821.NewExecuteRequest(authority, erc7821.ModeBatchWithOpData(), opDataExecution))
	s.Require().ErrorIs(err, erc7821.ErrUnsupportedExecutionMode)

	s.T().Logf("Calibur Test12ERC7821SurfaceIsPromoted Result")
	s.T().Logf("\tAccount %s (override-delegated): batch %t, withOpData %t, batchOfBatches %t", authority, batch, withOpData, batchOfBatches)
}
