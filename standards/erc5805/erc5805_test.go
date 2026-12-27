package erc5805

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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip712"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc5267"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc6372"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC5805Suite struct {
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
	TokenName           string
	TokenByteCode       string
	TokenConstructor    *abi.Function
	MintValue           *big.Int
	DelegatorMintValue  *big.Int
	TransferValue       *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	key             *types.PrivateKey
	from            *types.Address
	delegatorKey    *types.PrivateKey
	delegator       *types.Address
	recipient       *types.Address
	zero            *types.Address
	chainID         *big.Int
	blockToken      *types.Address
	timestampToken  *types.Address
	selfDelegatedAt uint64
	erc5805         *ERC5805
	erc20           *erc20.ERC20
	totalFee        *big.Int
}

func TestERC5805Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &ERC5805Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         200,
		Salt:                "go-evmkit-erc5805",
		TokenName:           "evmkit votes",
		TokenByteCode:       testenv.ERC5805TokenMockByteCodeHex,
		TokenConstructor:    abi.NewFunction("constructor", abi.NewTypes(abi.String, abi.String, abi.Bool), nil),
		MintValue:           new(big.Int).Exp(big.NewInt(10), big.NewInt(21), nil),
		DelegatorMintValue:  new(big.Int).Mul(big.NewInt(3), new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil)),
		TransferValue:       new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil),
	})
}

func (s *ERC5805Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc5805 = New(s.client)
	s.erc20 = erc20.New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.delegatorKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.delegator = core.PubkeyToAddress(s.delegatorKey.PublicKey())
	recipientKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.recipient = core.PubkeyToAddress(recipientKey.PublicKey())
	s.zero = types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000")
	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)

	var chainIDHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chainId", &chainIDHex)))
	s.chainID, err = encoding.Hex.DecodeBig(chainIDHex)
	s.Require().NoError(err)

	code, err := encoding.Hex.Decode(s.TokenByteCode)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	mintFn := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, timestampClock := range []bool{false, true} {
		deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, s.TokenConstructor.Inputs(), []any{s.TokenName, "EV5805", timestampClock}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%t", runtime, timestampClock)).Bytes()))
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "token deploy reverted")
		s.Require().NotNil(receipt.EffectiveGasPrice)
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		token, err := deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", token.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", token)
		if timestampClock {
			s.timestampToken = token
		} else {
			s.blockToken = token
		}
		s.T().Logf("SetupSuite: deployed ERC5805TokenMock (timestamp clock %t) %s (tx %s, block %d, gas %d)", timestampClock, token, hash, receipt.BlockNumber, receipt.GasUsed)

		for _, mint := range []struct {
			to     *types.Address
			amount *big.Int
		}{{s.from, s.MintValue}, {s.delegator, s.DelegatorMintValue}} {
			mintData, err := mintFn.EncodeCall(mint.to, mint.amount)
			s.Require().NoError(err)
			mintCfg := tx.NewDynamicFeeTxConfigurator(s.from, token, big.NewInt(0), mintData).WithGasLimitBuffer(s.LimitBuffer)
			mintHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), mintCfg, s.key)
			s.Require().NoError(err)
			mintReceipt, err := tx.WaitForReceipt(s.ctx, s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(mintReceipt.Status, "mint reverted")
			s.Require().NotNil(mintReceipt.EffectiveGasPrice)
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintReceipt.EffectiveGasPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
			s.T().Logf("SetupSuite: minted %s to %s (tx %s)", mint.amount, mint.to, mintHash)
		}
	}
	s.T().Logf("SetupSuite: delegator %s and recipient %s are fresh keys; the actor relays every transaction", s.delegator, s.recipient)
}

func (s *ERC5805Suite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
	for _, token := range []*types.Address{s.blockToken, s.timestampToken} {
		for _, holder := range []*types.Address{s.from, s.delegator, s.recipient} {
			if token == nil || holder == nil {
				continue
			}
			balance, err := s.erc20.BalanceOf(ctx, nil, erc20.NewBalanceOfRequest(token, holder))
			if !s.Assert().NoError(err) || balance.Sign() == 0 {
				continue
			}
			burnData, err := burnFn.EncodeCall(holder, balance)
			if !s.Assert().NoError(err) {
				continue
			}
			burnCfg := tx.NewDynamicFeeTxConfigurator(s.from, token, big.NewInt(0), burnData).WithGasLimitBuffer(s.LimitBuffer)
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
			if !s.Assert().True(burnReceipt.Status, "burn of %s held by %s reverted (tx %s)", token, holder, burnHash) {
				continue
			}
			s.T().Logf("TearDownSuite: burned %s of %s held by %s (tx %s)", balance, token, holder, burnHash)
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
		s.T().Logf("ERC5805Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC5805Suite) Test01ReportsClockAndDelegationDomain() {
	clock, err := s.erc5805.Clock(s.ctx, nil, erc6372.NewClockRequest(s.blockToken))
	s.Require().NoError(err)
	raw, err := s.erc5805.ClockMode(s.ctx, nil, erc6372.NewClockModeRequest(s.blockToken))
	s.Require().NoError(err)
	mode, err := erc6372.ParseClockMode(raw)
	s.Require().NoError(err)
	s.Require().True(mode.IsBlockNumber())

	timestampRaw, err := s.erc5805.ClockMode(s.ctx, nil, erc6372.NewClockModeRequest(s.timestampToken))
	s.Require().NoError(err)
	timestampMode, err := erc6372.ParseClockMode(timestampRaw)
	s.Require().NoError(err)
	s.Require().True(timestampMode.IsTimestamp())

	onchain, err := erc5267.New(s.client).EIP712Domain(s.ctx, nil, erc5267.NewEIP712DomainRequest(s.blockToken))
	s.Require().NoError(err)
	s.Require().Equal(s.TokenName, onchain.Name)
	s.Require().Equal(DefaultVersion, onchain.Version)
	s.Require().Zero(s.chainID.Cmp(onchain.ChainID))
	s.Require().True(onchain.VerifyingContract.Equal(s.blockToken))
	domain, err := onchain.Domain()
	s.Require().NoError(err)
	separator, err := eip712.DomainSeparator(domain)
	s.Require().NoError(err)
	expected, err := eip712.DomainSeparator(eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.blockToken, nil))
	s.Require().NoError(err)
	s.Require().Equal(expected.String(), separator.String())

	s.T().Logf("ERC5805 Test01ReportsClockAndDelegationDomain Result")
	s.T().Logf("\tblock token %s: clock %d, CLOCK_MODE %q; timestamp token %s: CLOCK_MODE %q", s.blockToken, clock, raw, s.timestampToken, timestampRaw)
	s.T().Logf("\tEIP-712 domain %q v%s chain %s, separator %s", onchain.Name, onchain.Version, onchain.ChainID, separator)
}

func (s *ERC5805Suite) Test02UndelegatedBalanceHasNoVotes() {
	balance, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(balance))

	votes, err := s.erc5805.GetVotes(s.ctx, nil, NewGetVotesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(votes.Sign(), "a balance counts only once delegated, even to oneself")
	delegate, err := s.erc5805.Delegates(s.ctx, nil, NewDelegatesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().True(delegate.Equal(s.zero))
	zeroVotes, err := s.erc5805.GetVotes(s.ctx, nil, NewGetVotesRequest(s.blockToken, s.zero))
	s.Require().NoError(err)
	s.Require().Zero(zeroVotes.Sign(), "getVotes(0) SHOULD always be 0")
	nonce, err := s.erc5805.Nonces(s.ctx, nil, NewNoncesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	s.Require().Zero(nonce.Sign())

	s.T().Logf("ERC5805 Test02UndelegatedBalanceHasNoVotes Result")
	s.T().Logf("\tactor balance %s, votes %s, delegate %s; delegator nonce %s", balance, votes, delegate, nonce)
}

func (s *ERC5805Suite) Test03CurrentAndFutureTimepointsRevert() {
	var latestHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("latest", &latestHex)))
	latest, err := encoding.Hex.DecodeUint64(latestHex)
	s.Require().NoError(err)
	atLatest := bind.NewCallOptions().WithBlock(latestHex)

	current, err := s.erc5805.GetPastVotes(s.ctx, atLatest, NewGetPastVotesRequest(s.blockToken, s.from, new(big.Int).SetUint64(latest)))
	s.Require().ErrorIs(err, ErrFutureLookup, "timepoint == clock() is not yet final")
	s.Require().Nil(current)
	future, err := s.erc5805.GetPastTotalSupply(s.ctx, atLatest, NewGetPastTotalSupplyRequest(s.blockToken, new(big.Int).SetUint64(latest+1000)))
	s.Require().ErrorIs(err, ErrFutureLookup)
	s.Require().Nil(future)
	beyond, err := s.erc5805.GetPastVotes(s.ctx, atLatest, NewGetPastVotesRequest(s.blockToken, s.from, new(big.Int).Lsh(big.NewInt(1), 48)))
	s.Require().ErrorIs(err, ErrFutureLookup, "timepoints >= 2^48 SHOULD revert")
	s.Require().Nil(beyond)

	past, err := s.erc5805.GetPastVotes(s.ctx, atLatest, NewGetPastVotesRequest(s.blockToken, s.from, new(big.Int).SetUint64(latest-1)))
	s.Require().NoError(err)
	s.Require().Zero(past.Sign())
	zeroPast, err := s.erc5805.GetPastVotes(s.ctx, atLatest, NewGetPastVotesRequest(s.blockToken, s.zero, new(big.Int).SetUint64(latest-1)))
	s.Require().NoError(err)
	s.Require().Zero(zeroPast.Sign())

	s.T().Logf("ERC5805 Test03CurrentAndFutureTimepointsRevert Result")
	s.T().Logf("\tat block %d: getPastVotes(%d) -> %v", latest, latest, err)
	s.T().Logf("\tgetPastVotes(%d) -> %s", latest-1, past)
}

func (s *ERC5805Suite) Test04SelfDelegationActivatesVotes() {
	s.Require().NoError(s.erc5805.CallDelegate(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDelegateRequest(s.blockToken, s.from)))

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc5805.Delegate(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewDelegateRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegate reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.selfDelegatedAt = receipt.BlockNumber

	changes, err := ExtractDelegateChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Contract.Equal(s.blockToken))
	s.Require().True(changes[0].Delegator.Equal(s.from))
	s.Require().True(changes[0].FromDelegate.Equal(s.zero))
	s.Require().True(changes[0].ToDelegate.Equal(s.from))
	votesChanges, err := ExtractDelegateVotesChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(votesChanges, 1)
	s.Require().True(votesChanges[0].Delegate.Equal(s.from))
	s.Require().Zero(votesChanges[0].PreviousBalance.Sign())
	s.Require().Zero(s.MintValue.Cmp(votesChanges[0].NewBalance))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	votes, err := s.erc5805.GetVotes(s.ctx, atReceipt, NewGetVotesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(votes))
	delegate, err := s.erc5805.Delegates(s.ctx, atReceipt, NewDelegatesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().True(delegate.Equal(s.from))

	s.Require().Eventually(func() bool {
		var latestHex string
		if err := s.client.Call(s.ctx, rpc.ETHBlockNumber("latest", &latestHex)); err != nil {
			return false
		}
		latest, err := encoding.Hex.DecodeUint64(latestHex)
		return err == nil && latest > receipt.BlockNumber
	}, 2*time.Minute, s.ReceiptPollInterval, "no block after %d", receipt.BlockNumber)
	afterReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber + 1))
	pastAtDelegation, err := s.erc5805.GetPastVotes(s.ctx, afterReceipt, NewGetPastVotesRequest(s.blockToken, s.from, new(big.Int).SetUint64(receipt.BlockNumber)))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(pastAtDelegation), "getPastVotes reads the end of the timepoint")
	pastBefore, err := s.erc5805.GetPastVotes(s.ctx, afterReceipt, NewGetPastVotesRequest(s.blockToken, s.from, new(big.Int).SetUint64(receipt.BlockNumber-1)))
	s.Require().NoError(err)
	s.Require().Zero(pastBefore.Sign())
	supply, err := s.erc5805.GetPastTotalSupply(s.ctx, afterReceipt, NewGetPastTotalSupplyRequest(s.blockToken, new(big.Int).SetUint64(receipt.BlockNumber)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(s.MintValue, s.DelegatorMintValue).Cmp(supply), "past total supply counts undelegated balances too")

	s.T().Logf("ERC5805 Test04SelfDelegationActivatesVotes Result")
	s.T().Logf("\tDelegateChanged %s: %s -> %s; DelegateVotesChanged %s: %s -> %s", changes[0].Delegator, changes[0].FromDelegate, changes[0].ToDelegate, votesChanges[0].Delegate, votesChanges[0].PreviousBalance, votesChanges[0].NewBalance)
	s.T().Logf("\tgetPastVotes(%d) %s, getPastVotes(%d) %s, getPastTotalSupply %s", receipt.BlockNumber, pastAtDelegation, receipt.BlockNumber-1, pastBefore, supply)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5805Suite) Test05TransferMovesVotesWithTheBalance() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc20.Transfer(s.ctx, bind.NewTransactOptions(s.key, tmpl), erc20.NewTransferRequest(s.blockToken, s.recipient, s.TransferValue))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := ExtractDelegateChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Empty(changes, "a transfer does not change delegation")
	votesChanges, err := ExtractDelegateVotesChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(votesChanges, 1, "only the sender's delegate moves; the recipient never delegated")
	s.Require().True(votesChanges[0].Delegate.Equal(s.from))
	s.Require().Zero(s.MintValue.Cmp(votesChanges[0].PreviousBalance))
	s.Require().Zero(new(big.Int).Sub(s.MintValue, s.TransferValue).Cmp(votesChanges[0].NewBalance))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	votes, err := s.erc5805.GetVotes(s.ctx, atReceipt, NewGetVotesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Sub(s.MintValue, s.TransferValue).Cmp(votes))
	recipientVotes, err := s.erc5805.GetVotes(s.ctx, atReceipt, NewGetVotesRequest(s.blockToken, s.recipient))
	s.Require().NoError(err)
	s.Require().Zero(recipientVotes.Sign())
	recipientBalance, err := s.erc20.BalanceOf(s.ctx, atReceipt, erc20.NewBalanceOfRequest(s.blockToken, s.recipient))
	s.Require().NoError(err)
	s.Require().Zero(s.TransferValue.Cmp(recipientBalance))

	s.T().Logf("ERC5805 Test05TransferMovesVotesWithTheBalance Result")
	s.T().Logf("\tactor votes %s -> %s; recipient balance %s, votes %s", votesChanges[0].PreviousBalance, votesChanges[0].NewBalance, recipientBalance, recipientVotes)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5805Suite) Test06DelegateBySigIsRelayedByAnyone() {
	nonce, err := s.erc5805.Nonces(s.ctx, nil, NewNoncesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	expiry := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewDelegation(s.from, nonce, expiry).Sign(eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.blockToken, nil), s.delegatorKey)
	s.Require().NoError(err)
	req := NewDelegateBySigRequest(s.blockToken, s.from, nonce, expiry, sig)
	s.Require().NoError(s.erc5805.CallDelegateBySig(s.ctx, bind.NewCallOptions().WithFrom(s.from), req))

	votesBefore, err := s.erc5805.GetVotes(s.ctx, nil, NewGetVotesRequest(s.blockToken, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc5805.DelegateBySig(s.ctx, bind.NewTransactOptions(s.key, tmpl), req)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegateBySig reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := ExtractDelegateChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].Delegator.Equal(s.delegator), "the signer, not the relayer, delegates")
	s.Require().True(changes[0].FromDelegate.Equal(s.zero))
	s.Require().True(changes[0].ToDelegate.Equal(s.from))
	votesChanges, err := ExtractDelegateVotesChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(votesChanges, 1)
	s.Require().True(votesChanges[0].Delegate.Equal(s.from))
	s.Require().Zero(votesBefore.Cmp(votesChanges[0].PreviousBalance))
	s.Require().Zero(new(big.Int).Add(votesBefore, s.DelegatorMintValue).Cmp(votesChanges[0].NewBalance))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	nonceAfter, err := s.erc5805.Nonces(s.ctx, atReceipt, NewNoncesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(nonce, big.NewInt(1)).Cmp(nonceAfter))
	delegate, err := s.erc5805.Delegates(s.ctx, atReceipt, NewDelegatesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	s.Require().True(delegate.Equal(s.from))
	relayerNonce, err := s.erc5805.Nonces(s.ctx, atReceipt, NewNoncesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(relayerNonce.Sign(), "the relayer's nonce is untouched")

	s.T().Logf("ERC5805 Test06DelegateBySigIsRelayedByAnyone Result")
	s.T().Logf("\tdelegator %s -> %s, nonce %s -> %s; actor votes %s -> %s", s.delegator, delegate, nonce, nonceAfter, votesChanges[0].PreviousBalance, votesChanges[0].NewBalance)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5805Suite) Test07ReplayedSignatureReverts() {
	expiry := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewDelegation(s.from, big.NewInt(0), expiry).Sign(eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.blockToken, nil), s.delegatorKey)
	s.Require().NoError(err)

	err = s.erc5805.CallDelegateBySig(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDelegateBySigRequest(s.blockToken, s.from, big.NewInt(0), expiry, sig))
	s.Require().ErrorIs(err, ErrInvalidAccountNonce)

	s.T().Logf("ERC5805 Test07ReplayedSignatureReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC5805Suite) Test08SkippedNonceReverts() {
	expiry := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewDelegation(s.from, big.NewInt(5), expiry).Sign(eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.blockToken, nil), s.delegatorKey)
	s.Require().NoError(err)

	err = s.erc5805.CallDelegateBySig(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDelegateBySigRequest(s.blockToken, s.from, big.NewInt(5), expiry, sig))
	s.Require().ErrorIs(err, ErrInvalidAccountNonce)

	s.T().Logf("ERC5805 Test08SkippedNonceReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC5805Suite) Test09ExpiredSignatureReverts() {
	nonce, err := s.erc5805.Nonces(s.ctx, nil, NewNoncesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	expiry := big.NewInt(time.Now().Add(-time.Hour).Unix())
	sig, err := NewDelegation(s.recipient, nonce, expiry).Sign(eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.blockToken, nil), s.delegatorKey)
	s.Require().NoError(err)

	err = s.erc5805.CallDelegateBySig(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDelegateBySigRequest(s.blockToken, s.recipient, nonce, expiry, sig))
	s.Require().ErrorIs(err, ErrExpiredSignature)

	s.T().Logf("ERC5805 Test09ExpiredSignatureReverts Result")
	s.T().Logf("\t%v", err)
}

func (s *ERC5805Suite) Test10MalformedSignaturesRevert() {
	nonce, err := s.erc5805.Nonces(s.ctx, nil, NewNoncesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	expiry := big.NewInt(time.Now().Add(time.Hour).Unix())
	sig, err := NewDelegation(s.recipient, nonce, expiry).Sign(eip712.NewDomain(s.TokenName, DefaultVersion, s.chainID, s.blockToken, nil), s.delegatorKey)
	s.Require().NoError(err)
	r := make([]byte, 32)
	sig.R().FillBytes(r)
	lowS := make([]byte, 32)
	sig.S().FillBytes(lowS)
	highS := make([]byte, 32)
	new(big.Int).Sub(types.MustNewHashFromHex("0xfffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141").Big(), sig.S()).FillBytes(highS)

	highSData, err := delegateBySigFn.EncodeCall(s.recipient, nonce, expiry, uint8(55-sig.LegacyV().Uint64()), r, highS)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.blockToken, highSData)
	highSErr := MapRevertError(err)
	s.Require().ErrorIs(highSErr, ErrInvalidSignature, "the malleable high-s twin is rejected")

	badVData, err := delegateBySigFn.EncodeCall(s.recipient, nonce, expiry, uint8(29), r, lowS)
	s.Require().NoError(err)
	_, err = bind.Call(s.ctx, s.client, bind.NewCallOptions().WithFrom(s.from), s.blockToken, badVData)
	badVErr := MapRevertError(err)
	s.Require().ErrorIs(badVErr, ErrInvalidSignature, "v outside 27/28 recovers nothing")

	s.T().Logf("ERC5805 Test10MalformedSignaturesRevert Result")
	s.T().Logf("\thigh s: %v", highSErr)
	s.T().Logf("\tv = 29: %v", badVErr)
}

func (s *ERC5805Suite) Test11WrongDomainRecoversAnotherSigner() {
	expiry := big.NewInt(time.Now().Add(time.Hour).Unix())
	wrongChain := eip712.NewDomain(s.TokenName, DefaultVersion, new(big.Int).Add(s.chainID, big.NewInt(1)), s.blockToken, nil)
	sig, err := NewDelegation(s.recipient, big.NewInt(1), expiry).Sign(wrongChain, s.delegatorKey)
	s.Require().NoError(err)
	err = s.erc5805.CallDelegateBySig(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDelegateBySigRequest(s.blockToken, s.recipient, big.NewInt(1), expiry, sig))
	s.Require().ErrorIs(err, ErrInvalidAccountNonce, "the digest differs, so ecrecover yields an unrelated address whose nonce is 0")

	zeroNonceSig, err := NewDelegation(s.recipient, big.NewInt(0), expiry).Sign(wrongChain, s.delegatorKey)
	s.Require().NoError(err)
	s.Require().NoError(s.erc5805.CallDelegateBySig(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewDelegateBySigRequest(s.blockToken, s.recipient, big.NewInt(0), expiry, zeroNonceSig)),
		"with nonce 0 the unrelated address delegates instead and nothing reverts; check Delegates afterwards")
	delegate, err := s.erc5805.Delegates(s.ctx, nil, NewDelegatesRequest(s.blockToken, s.delegator))
	s.Require().NoError(err)
	s.Require().True(delegate.Equal(s.from))

	s.T().Logf("ERC5805 Test11WrongDomainRecoversAnotherSigner Result")
	s.T().Logf("\tnonce 1: %v", err)
	s.T().Logf("\tnonce 0: no revert; delegator %s still delegates to %s", s.delegator, delegate)
}

func (s *ERC5805Suite) Test12UndelegatingToZeroDropsVotes() {
	votesBefore, err := s.erc5805.GetVotes(s.ctx, nil, NewGetVotesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	balance, err := s.erc20.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.blockToken, s.from))
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc5805.Delegate(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewDelegateRequest(s.blockToken, s.zero))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegate(0) reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	changes, err := ExtractDelegateChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(changes, 1)
	s.Require().True(changes[0].FromDelegate.Equal(s.from))
	s.Require().True(changes[0].ToDelegate.Equal(s.zero))
	votesChanges, err := ExtractDelegateVotesChanges(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(votesChanges, 1, "votes delegated to the zero address are not checkpointed")
	s.Require().True(votesChanges[0].Delegate.Equal(s.from))
	s.Require().Zero(new(big.Int).Sub(votesBefore, balance).Cmp(votesChanges[0].NewBalance))

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	votes, err := s.erc5805.GetVotes(s.ctx, atReceipt, NewGetVotesRequest(s.blockToken, s.from))
	s.Require().NoError(err)
	s.Require().Zero(s.DelegatorMintValue.Cmp(votes), "only the delegator's balance still counts for the actor")
	zeroVotes, err := s.erc5805.GetVotes(s.ctx, atReceipt, NewGetVotesRequest(s.blockToken, s.zero))
	s.Require().NoError(err)
	s.Require().Zero(zeroVotes.Sign())

	s.T().Logf("ERC5805 Test12UndelegatingToZeroDropsVotes Result")
	s.T().Logf("\tactor votes %s -> %s (own balance %s removed); getVotes(0) %s", votesBefore, votes, balance, zeroVotes)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5805Suite) Test13PastVotesStayFixed() {
	past, err := s.erc5805.GetPastVotes(s.ctx, nil, NewGetPastVotesRequest(s.blockToken, s.from, new(big.Int).SetUint64(s.selfDelegatedAt)))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(past), "getPastVotes MUST be constant once the timepoint is past")
	supply, err := s.erc5805.GetPastTotalSupply(s.ctx, nil, NewGetPastTotalSupplyRequest(s.blockToken, new(big.Int).SetUint64(s.selfDelegatedAt)))
	s.Require().NoError(err)
	s.Require().Zero(new(big.Int).Add(s.MintValue, s.DelegatorMintValue).Cmp(supply))

	s.T().Logf("ERC5805 Test13PastVotesStayFixed Result")
	s.T().Logf("\tgetPastVotes(%d) %s, getPastTotalSupply(%d) %s", s.selfDelegatedAt, past, s.selfDelegatedAt, supply)
}

func (s *ERC5805Suite) Test14TimestampTokenCheckpointsBySeconds() {
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := s.erc5805.Delegate(s.ctx, bind.NewTransactOptions(s.key, tmpl), NewDelegateRequest(s.timestampToken, s.from))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "delegate reverted")
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", encoding.Hex.EncodeUint64(receipt.BlockNumber), false, &block)))
	delegatedAt := block.Timestamp

	atReceipt := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber))
	clock, err := s.erc5805.Clock(s.ctx, atReceipt, erc6372.NewClockRequest(s.timestampToken))
	s.Require().NoError(err)
	s.Require().Equal(delegatedAt, clock)
	current, err := s.erc5805.GetPastVotes(s.ctx, atReceipt, NewGetPastVotesRequest(s.timestampToken, s.from, new(big.Int).SetUint64(delegatedAt)))
	s.Require().ErrorIs(err, ErrFutureLookup)
	s.Require().Nil(current)

	var next core.Block
	s.Require().Eventually(func() bool {
		var latestHex string
		if err := s.client.Call(s.ctx, rpc.ETHBlockNumber("latest", &latestHex)); err != nil {
			return false
		}
		latest, err := encoding.Hex.DecodeUint64(latestHex)
		if err != nil || latest <= receipt.BlockNumber {
			return false
		}
		if err := s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("block", latestHex, false, &next)); err != nil {
			return false
		}
		return next.Timestamp > delegatedAt
	}, 2*time.Minute, s.ReceiptPollInterval, "no block later than timestamp %d", delegatedAt)
	atNext := bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(next.Number))

	atDelegation, err := s.erc5805.GetPastVotes(s.ctx, atNext, NewGetPastVotesRequest(s.timestampToken, s.from, new(big.Int).SetUint64(delegatedAt)))
	s.Require().NoError(err)
	s.Require().Zero(s.MintValue.Cmp(atDelegation))
	beforeDelegation, err := s.erc5805.GetPastVotes(s.ctx, atNext, NewGetPastVotesRequest(s.timestampToken, s.from, new(big.Int).SetUint64(delegatedAt-1)))
	s.Require().NoError(err)
	s.Require().Zero(beforeDelegation.Sign())
	byBlockNumber, err := s.erc5805.GetPastVotes(s.ctx, atNext, NewGetPastVotesRequest(s.timestampToken, s.from, new(big.Int).SetUint64(receipt.BlockNumber)))
	s.Require().NoError(err)
	s.Require().Zero(byBlockNumber.Sign(), "a block number read as a timestamp lands long before the token existed")

	s.T().Logf("ERC5805 Test14TimestampTokenCheckpointsBySeconds Result")
	s.T().Logf("\tdelegated at timestamp %d (block %d): getPastVotes(%d) %s, getPastVotes(%d) %s, getPastVotes(block %d) %s", delegatedAt, receipt.BlockNumber, delegatedAt, atDelegation, delegatedAt-1, beforeDelegation, receipt.BlockNumber, byBlockNumber)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}
