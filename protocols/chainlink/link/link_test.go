package link

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc20"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type LinkTokenSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	LINKHex             string
	MulticallHex        string
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	Amount              *big.Int

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	signer    core.Signer
	from      *types.Address
	contract  *types.Address
	multicall *types.Address

	l *LinkToken
}

func TestLinkTokenSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.Chainlink.LINK == "" {
		t.Skip("testenv: no LINK configured for this network")
	}

	suite.Run(t, &LinkTokenSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		LINKHex:             c.Addresses.Protocol.Chainlink.LINK,
		MulticallHex:        c.Addresses.Standard.Multicall,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		Amount:              big.NewInt(1_000_000_000_000),
	})
}

func (s *LinkTokenSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.l = New(s.client)

	privKey, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = privKey
	s.from = core.PubkeyToAddress(privKey.PublicKey())

	s.contract, err = types.NewAddressFromHex(s.LINKHex)
	s.Require().NoError(err)

	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
}

func (s *LinkTokenSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *LinkTokenSuite) Test01ReadMethods() {
	symbol, err := s.l.Symbol(s.ctx, nil, erc20.NewSymbolRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Equal("LINK", symbol)
	decimals, err := s.l.Decimals(s.ctx, nil, erc20.NewDecimalsRequest(s.contract))
	s.Require().NoError(err)
	s.Require().Equal(uint8(18), decimals)
	balance, err := s.l.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.contract, s.from))
	s.Require().NoError(err)

	s.T().Logf("LinkToken %s Test01ReadMethods Result", s.contract)
	s.T().Logf("\tSymbol: %s", symbol)
	s.T().Logf("\tDecimals: %d", decimals)
	s.T().Logf("\tBalanceOf(%s): %s", s.from, balance)
}

func (s *LinkTokenSuite) Test02TransferAndCallToEOA() {
	balance, err := s.l.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.contract, s.from))
	s.Require().NoError(err)
	if balance.Cmp(s.Amount) < 0 {
		s.T().Skipf("actor %s holds %s LINK wei, needs %s", s.from, balance, s.Amount)
	}

	data := []byte{0xca, 0xfe}
	signed, err := s.l.TransferAndCall(s.ctx, bind.NewTransactOptions(s.signer, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferAndCallRequest(s.contract, s.from, s.Amount, data))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)

	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transferAndCall transaction reverted")

	transfers, err := ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(transfers, 1)
	s.Require().True(transfers[0].Contract.Equal(s.contract))
	s.Require().True(transfers[0].From.Equal(s.from))
	s.Require().True(transfers[0].To.Equal(s.from))
	s.Require().Zero(s.Amount.Cmp(transfers[0].Value))
	s.Require().Equal(data, transfers[0].Data)
	erc20Transfers, err := erc20.ExtractTransfers(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(erc20Transfers, 1)
	s.Require().Zero(s.Amount.Cmp(erc20Transfers[0].Value))

	after, err := s.l.BalanceOf(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(receipt.BlockNumber)), erc20.NewBalanceOfRequest(s.contract, s.from))
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(after))

	s.T().Logf("LinkToken %s Test02TransferAndCallToEOA Result", s.contract)
	s.T().Logf("\tTx: %s (block %d, gas used %d)", hash, receipt.BlockNumber, receipt.GasUsed)
	s.T().Logf("\tERC-677 Transfer: %s -> %s value=%s data=%s", transfers[0].From, transfers[0].To, transfers[0].Value, encoding.Hex.EncodePrefixed(transfers[0].Data))
	s.T().Logf("\tLogs: %d (ERC-20 Transfer and ERC-677 Transfer)", len(receipt.Logs))
}

func (s *LinkTokenSuite) Test03TransferAndCallToNonReceiverReverts() {
	signed, err := s.l.TransferAndCall(s.ctx, bind.NewTransactOptions(s.signer, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferAndCallRequest(s.contract, s.multicall, big.NewInt(0), nil))
	s.Require().Nil(signed)
	s.Require().ErrorIs(err, ErrReverted)

	s.T().Logf("LinkToken %s Test03TransferAndCallToNonReceiverReverts Result", s.contract)
	s.T().Logf("\tTo: %s (Multicall3, no onTokenTransfer)", s.multicall)
	s.T().Logf("\tError: %v", err)
}

func (s *LinkTokenSuite) Test04TransferAndCallOverBalance() {
	balance, err := s.l.BalanceOf(s.ctx, nil, erc20.NewBalanceOfRequest(s.contract, s.from))
	s.Require().NoError(err)
	amount := new(big.Int).Add(balance, big.NewInt(1))

	signed, err := s.l.TransferAndCall(s.ctx, bind.NewTransactOptions(s.signer, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferAndCallRequest(s.contract, s.from, amount, nil))
	s.Require().Nil(signed)
	rpcErr, isRPC := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(errors.Is(err, erc20.ErrInsufficientBalance) || (isRPC && !rpcErr.Reverted()))

	s.T().Logf("LinkToken %s Test04TransferAndCallOverBalance Result", s.contract)
	s.T().Logf("\tAmount: %s (balance %s)", amount, balance)
	s.T().Logf("\tError: %v", err)
}

func (s *LinkTokenSuite) Test05TransferAndCallToZeroAddress() {
	signed, err := s.l.TransferAndCall(s.ctx, bind.NewTransactOptions(s.signer, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferAndCallRequest(s.contract, types.MustNewAddressFromHex("0x0000000000000000000000000000000000000000"), big.NewInt(0), nil))
	s.Require().Nil(signed)
	s.Require().True(errors.Is(err, erc20.ErrInvalidReceiver) || errors.Is(err, ErrReverted))

	s.T().Logf("LinkToken %s Test05TransferAndCallToZeroAddress Result", s.contract)
	s.T().Logf("\tError: %v", err)
}

func (s *LinkTokenSuite) Test06TransferAndCallToTokenReverts() {
	signed, err := s.l.TransferAndCall(s.ctx, bind.NewTransactOptions(s.signer, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewTransferAndCallRequest(s.contract, s.contract, big.NewInt(0), nil))
	s.Require().Nil(signed)
	s.Require().Error(err)
	s.Require().True(errors.Is(err, ErrReverted) || errors.Is(err, erc20.ErrInvalidReceiver))

	s.T().Logf("LinkToken %s Test06TransferAndCallToTokenReverts Result", s.contract)
	s.T().Logf("\tError: %v", err)
}
