package erc5564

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
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type ERC5564Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	ChainID             *big.Int
	AnnouncerHex        string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	FundValue           *big.Int
	SpendGasLimit       uint64

	ctx    context.Context
	cancel context.CancelFunc

	client       rpc.Client
	erc5564      *ERC5564
	key          *types.PrivateKey
	from         *types.Address
	announcer    *types.Address
	spending     *types.PrivateKey
	viewing      *types.PrivateKey
	meta         *MetaAddress
	stealth      *StealthAddress
	announceHash *types.Hash
	totalFee     *big.Int
}

func TestERC5564Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.ERC5564Announcer == "" {
		t.Skip("testenv: no ERC5564Announcer on this network")
	}

	suite.Run(t, &ERC5564Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		ChainID:             big.NewInt(int64(c.Constant.ChainID)),
		AnnouncerHex:        c.Addresses.Standard.ERC5564Announcer,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		FundValue:           big.NewInt(10_000_000_000_000),
		SpendGasLimit:       100_000,
	})
}

func (s *ERC5564Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.erc5564 = New(s.client)
	s.totalFee = big.NewInt(0)
	s.announcer = types.MustNewAddressFromHex(s.AnnouncerHex)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.spending, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.viewing, err = types.GeneratePrivateKey()
	s.Require().NoError(err)

	s.meta, err = ParseMetaAddress(NewMetaAddress(s.spending.PublicKey(), s.viewing.PublicKey()).URI("sep"))
	s.Require().NoError(err)
	s.Require().True(s.meta.Spending.Equal(s.spending.PublicKey()))
	s.Require().True(s.meta.Viewing.Equal(s.viewing.PublicKey()))

	var code string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", s.announcer.String(), "latest", &code)))
	s.Require().Greater(len(code), 2, "no announcer code at %s", s.announcer)

	s.T().Logf("SetupSuite: announcer %s, sender %s, recipient meta-address %s", s.announcer, s.from, s.meta.URI("sep"))
}

func (s *ERC5564Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("ERC5564Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *ERC5564Suite) Test01CallAnnounceSimulates() {
	sa, err := GenerateStealthAddress(s.meta)
	s.Require().NoError(err)
	metadata, err := EncodeMetadata(NewNativeMetadata(sa.ViewTag, big.NewInt(1)))
	s.Require().NoError(err)

	s.Require().NoError(s.erc5564.CallAnnounce(s.ctx, bind.NewCallOptions().WithFrom(s.from), NewAnnounceRequest(s.announcer, big.NewInt(SchemeIDSECP256k1), sa.Address, sa.EphemeralPublicKey.Bytes(), metadata)))
	s.Require().NoError(s.erc5564.CallAnnounce(s.ctx, nil, NewAnnounceRequest(s.announcer, new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)), sa.Address, nil, []byte{0x00})))
	s.Require().ErrorIs(s.erc5564.CallAnnounce(s.ctx, nil, NewAnnounceRequest(s.announcer, big.NewInt(1), sa.Address, nil, nil)), bind.ErrInvalidRequest)

	s.T().Logf("ERC5564 Test01CallAnnounceSimulates Result")
	s.T().Logf("\tannounce simulates for scheme 1 and max uint256 scheme; empty metadata rejected before the RPC")
}

func (s *ERC5564Suite) Test02SenderFundsAndAnnounces() {
	var err error
	s.stealth, err = GenerateStealthAddress(s.meta)
	s.Require().NoError(err)

	fundTx, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)).WithValue(s.FundValue), s.stealth.Address, []byte{})
	s.Require().NoError(err)
	fundHash, err := fundTx.Hash()
	s.Require().NoError(err)
	fund, err := tx.WaitForReceipt(s.ctx, s.client, fundHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(fund.Status, "funding the stealth address reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(fund.EffectiveGasPrice, new(big.Int).SetUint64(fund.GasUsed)))

	metadata, err := EncodeMetadata(NewNativeMetadata(s.stealth.ViewTag, s.FundValue))
	s.Require().NoError(err)
	signed, err := s.erc5564.Announce(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), NewAnnounceRequest(s.announcer, big.NewInt(SchemeIDSECP256k1), s.stealth.Address, s.stealth.EphemeralPublicKey.Bytes(), metadata))
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "announce reverted")
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.announceHash = hash

	events, err := ExtractAnnouncements(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	ev := events[0]
	s.Require().True(ev.Contract.Equal(s.announcer))
	s.Require().Zero(ev.SchemeID.Cmp(big.NewInt(SchemeIDSECP256k1)))
	s.Require().True(ev.StealthAddress.Equal(s.stealth.Address))
	s.Require().True(ev.Caller.Equal(s.from))
	s.Require().Equal(s.stealth.EphemeralPublicKey.Bytes(), ev.EphemeralPubKey)
	s.Require().Equal(metadata, ev.Metadata)

	s.T().Logf("ERC5564 Test02SenderFundsAndAnnounces Result")
	s.T().Logf("\tstealth address %s funded with %s wei, view tag 0x%02x, ephemeral key %s", s.stealth.Address, s.FundValue, s.stealth.ViewTag, s.stealth.EphemeralPublicKey)
	s.T().Logf("\tTx: fund %s (gas %d), announce %s (block %d, gas %d)", fundHash, fund.GasUsed, hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5564Suite) Test03RecipientFindsTheAnnouncementInLogs() {
	s.Require().NotNil(s.announceHash, "Test02 must announce first")
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, s.announceHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)

	topic, ok := announcementEvent.Topic0()
	s.Require().True(ok)
	var logs []core.Log
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetLogs("logs", rpc.NewLogFilter().WithBlockHash(receipt.BlockHash).WithAddresses(s.announcer).WithTopic(0, types.NewHashFromBytes(topic[:])), &logs)))
	events, err := ExtractAnnouncements(logs)
	s.Require().NoError(err)
	s.Require().NotEmpty(events)

	stranger, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	var mine []AnnouncementEvent
	for i := range events {
		ok, err := CheckAnnouncement(&events[i], s.viewing, s.spending.PublicKey())
		s.Require().NoError(err)
		if ok {
			mine = append(mine, events[i])
		}
		ok, err = CheckAnnouncement(&events[i], stranger, s.spending.PublicKey())
		s.Require().NoError(err)
		s.Require().False(ok)
		ok, err = CheckAnnouncement(&events[i], s.viewing, stranger.PublicKey())
		s.Require().NoError(err)
		s.Require().False(ok)
	}
	s.Require().Len(mine, 1)
	s.Require().True(mine[0].StealthAddress.Equal(s.stealth.Address))

	ephemeral, err := types.NewPublicKeyFromBytes(mine[0].EphemeralPubKey)
	s.Require().NoError(err)
	ok, err = CheckStealthAddress(mine[0].StealthAddress, ephemeral, s.viewing, s.spending.PublicKey())
	s.Require().NoError(err)
	s.Require().True(ok)

	m, err := DecodeMetadata(mine[0].Metadata)
	s.Require().NoError(err)
	s.Require().Equal(NativeSelector(), m.Selector)
	s.Require().True(m.Token.Equal(NativeToken()))
	s.Require().Zero(m.Amount.Cmp(s.FundValue))

	var balanceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", mine[0].StealthAddress.String(), "latest", &balanceHex)))
	balance, err := encoding.Hex.DecodeBig(balanceHex)
	s.Require().NoError(err)
	s.Require().Zero(balance.Cmp(m.Amount))

	s.T().Logf("ERC5564 Test03RecipientFindsTheAnnouncementInLogs Result")
	s.T().Logf("\t%d announcement(s) in block %d; one matches the viewing key, none match a stranger's keys; metadata says %s wei native, balance %s wei", len(events), receipt.BlockNumber, m.Amount, balance)
}

func (s *ERC5564Suite) Test04RecipientSpendsFromTheStealthAddress() {
	s.Require().NotNil(s.stealth, "Test02 must fund first")
	stealthKey, err := ComputeStealthKey(s.stealth.Address, s.stealth.EphemeralPublicKey, s.viewing, s.spending)
	s.Require().NoError(err)
	s.Require().True(core.PubkeyToAddress(stealthKey.PublicKey()).Equal(s.stealth.Address))

	var gasPriceHex, balanceHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGasPrice("gasPrice", &gasPriceHex)))
	gasPrice, err := encoding.Hex.DecodeBig(gasPriceHex)
	s.Require().NoError(err)
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.stealth.Address.String(), "latest", &balanceHex)))
	balance, err := encoding.Hex.DecodeBig(balanceHex)
	s.Require().NoError(err)
	feeCap := new(big.Int).Mul(gasPrice, big.NewInt(2))
	tip := new(big.Int).Set(gasPrice)
	value := new(big.Int).Sub(balance, new(big.Int).Mul(feeCap, new(big.Int).SetUint64(s.SpendGasLimit)))
	s.Require().Positive(value.Sign(), "stealth balance %s cannot cover the fee", balance)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithChainID(s.ChainID).WithGasLimit(s.SpendGasLimit).WithGasFeeCap(feeCap).WithGasTipCap(tip)
	signed, err := bind.Transact(s.ctx, s.client, bind.NewTransactOptions(stealthKey, tmpl).WithValue(value), s.from, []byte{})
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "spend from the stealth address reverted")
	s.Require().True(receipt.From.Equal(s.stealth.Address))

	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBalance("balance", s.stealth.Address.String(), "latest", &balanceHex)))
	left, err := encoding.Hex.DecodeBig(balanceHex)
	s.Require().NoError(err)
	spentFee := new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed))
	s.Require().Zero(new(big.Int).Sub(balance, new(big.Int).Add(value, spentFee)).Cmp(left))

	s.T().Logf("ERC5564 Test04RecipientSpendsFromTheStealthAddress Result")
	s.T().Logf("\tstealth key derived; %s sent %s wei back to %s, %s wei left", s.stealth.Address, value, s.from, left)
	s.T().Logf("\tTx: %s (block %d, gas %d)", hash, receipt.BlockNumber, receipt.GasUsed)
}

func (s *ERC5564Suite) Test05ForeignAnnouncementsAreIgnored() {
	sa, err := GenerateStealthAddress(s.meta)
	s.Require().NoError(err)
	other, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	metadata := []byte{sa.ViewTag, 0x01, 0x02}

	var hashes []*types.Hash
	for _, req := range []*AnnounceRequest{
		NewAnnounceRequest(s.announcer, big.NewInt(2), sa.Address, sa.EphemeralPublicKey.Bytes(), metadata),
		NewAnnounceRequest(s.announcer, big.NewInt(SchemeIDSECP256k1), sa.Address, other.PublicKey().Bytes(), metadata),
		NewAnnounceRequest(s.announcer, big.NewInt(SchemeIDSECP256k1), sa.Address, []byte{0xde, 0xad}, metadata),
		NewAnnounceRequest(s.announcer, big.NewInt(SchemeIDSECP256k1), sa.Address, sa.EphemeralPublicKey.Bytes(), metadata),
	} {
		signed, err := s.erc5564.Announce(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), req)
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		hashes = append(hashes, hash)
	}

	var got []bool
	for _, hash := range hashes {
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "announce reverted")
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		events, err := ExtractAnnouncements(receipt.Logs)
		s.Require().NoError(err)
		s.Require().Len(events, 1)
		s.Require().True(events[0].Caller.Equal(s.from))
		ok, err := CheckAnnouncement(&events[0], s.viewing, s.spending.PublicKey())
		s.Require().NoError(err)
		got = append(got, ok)
	}
	s.Require().Equal([]bool{false, false, false, true}, got)

	s.T().Logf("ERC5564 Test05ForeignAnnouncementsAreIgnored Result")
	s.T().Logf("\tsame stealth address announced under scheme 2, with another ephemeral key and with a 2-byte key: all skipped; the genuine one matches")
}
