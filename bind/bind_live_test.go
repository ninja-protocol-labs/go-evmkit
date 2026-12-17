package bind

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type BindSuite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	ByteCode            string
	Name                string
	Symbol              string
	Decimals            uint8
	Salt                *types.Hash
	MintValue           *big.Int
	TransferValue       *big.Int
	RevertGasLimit      uint64

	client    rpc.Client
	signer    core.Signer
	from      *types.Address
	recipient *types.Address
	token     *types.Address

	mu       *sync.Mutex
	totalGas uint64
	totalFee *big.Int
}

func TestBindSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)

	suite.Run(t, &BindSuite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             5 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		ByteCode:            testenv.ERC20ByteCodeHex,
		Name:                "evmkit bind ERC20",
		Symbol:              "EVKB",
		Decimals:            18,
		Salt:                core.Keccak256([]byte("go-evmkit-bind")),
		MintValue:           new(big.Int).Mul(big.NewInt(1_000_000), big.NewInt(1_000_000_000_000_000_000)),
		TransferValue:       big.NewInt(100_000),
		RevertGasLimit:      100_000,
	})
}

func (s *BindSuite) SetupSuite() {
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mu = &sync.Mutex{}
	s.totalFee = big.NewInt(0)

	key, err := types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signer = key
	s.from = core.PubkeyToAddress(key.PublicKey())
	runtime := fmt.Appendf(nil, "%s-%d", s.Salt, time.Now().UnixNano())
	s.recipient = types.NewAddressFromBytes(core.Keccak256(fmt.Appendf(nil, "%s-recipient", runtime)).Bytes()[12:])
	s.T().Logf("SetupSuite: signing as %s, recipient %s", s.from, s.recipient)

	bytecode, err := encoding.Hex.Decode(s.ByteCode)
	s.Require().NoError(err)
	args, err := abi.Pack(abi.NewTypes(abi.String, abi.String, abi.Uint8), s.Name, s.Symbol, s.Decimals)
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	deployTx, err := Transact(s.T().Context(), s.client, NewTransactOptions(s.signer, tmpl), nil, append(append([]byte{}, bytecode...), args...))
	s.Require().NoError(err)
	deployHash, err := deployTx.Hash()
	s.Require().NoError(err)
	deployReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, deployHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(deployReceipt.Status, "deploy transaction reverted")
	deployPrice := deployReceipt.EffectiveGasPrice
	s.Require().NotNil(deployPrice)
	s.mu.Lock()
	s.totalGas += deployReceipt.GasUsed
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(deployPrice, new(big.Int).SetUint64(deployReceipt.GasUsed)))
	s.mu.Unlock()

	s.token, err = core.CreateAddress(s.from, deployTx.AddressNonce())
	s.Require().NoError(err)
	s.Require().NotNil(deployReceipt.ContractAddress, "deploy receipt has no contractAddress")
	s.Require().True(deployReceipt.ContractAddress.Equal(s.token), "receipt contractAddress %s, CreateAddress %s", deployReceipt.ContractAddress, s.token)
	s.T().Logf("SetupSuite: deployed %s %s (nonce %d, tx %s, block %d, gas %d)", s.Symbol, s.token, deployTx.AddressNonce(), deployHash, deployReceipt.BlockNumber, deployReceipt.GasUsed)

	balanceOfFn := abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	balanceOfData, err := balanceOfFn.EncodeCall(s.from)
	s.Require().NoError(err)
	s.Require().Eventually(func() bool {
		out, err := Call(s.T().Context(), s.client, nil, s.token, balanceOfData)
		return err == nil && len(out) == 32
	}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed token %s", s.token)

	mintData, err := abi.NewFunction("mint", abi.NewTypes(abi.Address, abi.Uint256), nil).EncodeCall(s.from, s.MintValue)
	s.Require().NoError(err)
	mintTx, err := Transact(s.T().Context(), s.client, NewTransactOptions(s.signer, tmpl), s.token, mintData)
	s.Require().NoError(err)
	mintHash, err := mintTx.Hash()
	s.Require().NoError(err)
	mintReceipt, err := tx.WaitForReceipt(s.T().Context(), s.client, mintHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(mintReceipt.Status, "mint transaction reverted")
	mintPrice := mintReceipt.EffectiveGasPrice
	s.Require().NotNil(mintPrice)
	s.mu.Lock()
	s.totalGas += mintReceipt.GasUsed
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(mintPrice, new(big.Int).SetUint64(mintReceipt.GasUsed)))
	s.mu.Unlock()
	s.T().Logf("SetupSuite: minted %s to %s (tx %s, block %d, gas %d)", s.MintValue, s.from, mintHash, mintReceipt.BlockNumber, mintReceipt.GasUsed)
}

func (s *BindSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.Background(), s.Timeout)
	defer cancel()

	if s.token != nil {
		balanceOfFn := abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
		burnFn := abi.NewFunction("burn", abi.NewTypes(abi.Address, abi.Uint256), nil)
		tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)

		for _, holder := range []*types.Address{s.from, s.recipient} {
			balanceData, err := balanceOfFn.EncodeCall(holder)
			s.Require().NoError(err)
			out, err := Call(ctx, s.client, nil, s.token, balanceData)
			s.Require().NoError(err)
			balance, err := balanceOfFn.DecodeSingleReturn[*big.Int](out)
			s.Require().NoError(err)
			if balance.Sign() == 0 {
				continue
			}

			burnData, err := burnFn.EncodeCall(holder, balance)
			s.Require().NoError(err)
			burnTx, err := Transact(ctx, s.client, NewTransactOptions(s.signer, tmpl), s.token, burnData)
			s.Require().NoError(err)
			burnHash, err := burnTx.Hash()
			s.Require().NoError(err)
			burnReceipt, err := tx.WaitForReceipt(ctx, s.client, burnHash, s.ReceiptPollInterval, s.ReceiptTimeout)
			s.Require().NoError(err)
			s.Require().True(burnReceipt.Status, "burn transaction reverted")
			burnPrice := burnReceipt.EffectiveGasPrice
			s.Require().NotNil(burnPrice)
			s.mu.Lock()
			s.totalGas += burnReceipt.GasUsed
			s.totalFee.Add(s.totalFee, new(big.Int).Mul(burnPrice, new(big.Int).SetUint64(burnReceipt.GasUsed)))
			s.mu.Unlock()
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
		s.T().Logf("BindSuite total gas used: %d", s.totalGas)
		s.T().Logf("BindSuite total fee spent: %s %s", decimal, s.NativeSymbol)
	}
}

func (s *BindSuite) Test01CallMetadata() {
	nameFn := abi.NewFunction("name", nil, abi.NewTypes(abi.String))
	symbolFn := abi.NewFunction("symbol", nil, abi.NewTypes(abi.String))
	decimalsFn := abi.NewFunction("decimals", nil, abi.NewTypes(abi.Uint8))

	nameOut, err := Call(s.T().Context(), s.client, nil, s.token, nameFn.SelectorBytes())
	s.Require().NoError(err)
	name, err := nameFn.DecodeSingleReturn[string](nameOut)
	s.Require().NoError(err)
	s.Require().Equal(s.Name, name)

	symbolOut, err := Call(s.T().Context(), s.client, NewCallOptions().WithBlock(rpc.BlockTagLatest), s.token, symbolFn.SelectorBytes())
	s.Require().NoError(err)
	symbol, err := symbolFn.DecodeSingleReturn[string](symbolOut)
	s.Require().NoError(err)
	s.Require().Equal(s.Symbol, symbol)

	decimalsOut, err := Call(s.T().Context(), s.client, NewCallOptions().WithFrom(s.recipient), s.token, decimalsFn.SelectorBytes())
	s.Require().NoError(err)
	decimals, err := decimalsFn.DecodeSingleReturn[uint8](decimalsOut)
	s.Require().NoError(err)
	s.Require().Equal(s.Decimals, decimals)

	s.T().Logf("Bind %s Test01CallMetadata Result", s.token)
	s.T().Logf("\tname() with nil options: %q", name)
	s.T().Logf("\tsymbol() at %s: %q", rpc.BlockTagLatest, symbol)
	s.T().Logf("\tdecimals() from %s: %d", s.recipient, decimals)
}

func (s *BindSuite) Test02CallSimulatesTransfer() {
	transferFn := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))

	data, err := transferFn.EncodeCall(s.recipient, s.TransferValue)
	s.Require().NoError(err)
	out, err := Call(s.T().Context(), s.client, NewCallOptions().WithFrom(s.from), s.token, data)
	s.Require().NoError(err)
	ok, err := transferFn.DecodeSingleReturn[bool](out)
	s.Require().NoError(err)
	s.Require().True(ok)

	huge := new(big.Int).Add(s.MintValue, big.NewInt(1))
	hugeData, err := transferFn.EncodeCall(s.recipient, huge)
	s.Require().NoError(err)
	out, err = Call(s.T().Context(), s.client, NewCallOptions().WithFrom(s.from), s.token, hugeData)
	s.Require().Error(err)
	s.Require().Nil(out)

	rpcErr, isRPCErr := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPCErr, "error must be the raw *rpc.ResponseError, got %T", err)
	s.Require().NotEmpty(rpcErr.Data)
	var revertHex string
	s.Require().NoError(json.Unmarshal(rpcErr.Data, &revertHex))
	revert, err := encoding.Hex.Decode(revertHex)
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(len(revert), 4)
	s.Require().Equal([]byte{0xe4, 0x50, 0xd3, 0x8c}, revert[:4])

	s.T().Logf("Bind %s Test02CallSimulatesTransfer Result", s.token)
	s.T().Logf("\ttransfer(%s, %s) from %s: %v", s.recipient, s.TransferValue, s.from, ok)
	s.T().Logf("\ttransfer(%s, %s) from %s: code %d, %s", s.recipient, huge, s.from, rpcErr.Code, rpcErr.Message)
	s.T().Logf("\trevert data: %s (ERC20InsufficientBalance selector 0xe450d38c)", revertHex)
}

func (s *BindSuite) Test03TransactTransfer() {
	balanceOfFn := abi.NewFunction("balanceOf", abi.NewTypes(abi.Address), abi.NewTypes(abi.Uint256))
	transferFn := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))

	balanceData, err := balanceOfFn.EncodeCall(s.recipient)
	s.Require().NoError(err)
	beforeOut, err := Call(s.T().Context(), s.client, nil, s.token, balanceData)
	s.Require().NoError(err)
	before, err := balanceOfFn.DecodeSingleReturn[*big.Int](beforeOut)
	s.Require().NoError(err)

	data, err := transferFn.EncodeCall(s.recipient, s.TransferValue)
	s.Require().NoError(err)
	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)
	signed, err := Transact(s.T().Context(), s.client, NewTransactOptions(s.signer, tmpl), s.token, data)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.T().Logf("Test03TransactTransfer: sent transfer, tx %s", hash)

	signedHash, err := signed.Hash()
	s.Require().NoError(err)
	s.Require().True(hash.Equal(signedHash))
	sender, err := signed.Sender()
	s.Require().NoError(err)
	s.Require().True(sender.Equal(s.from))

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status, "transfer transaction reverted")
	s.Require().True(receipt.TxHash.Equal(hash))
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalGas += receipt.GasUsed
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.Require().Len(receipt.Logs, 1)
	log := receipt.Logs[0]
	s.Require().True(log.Address.Equal(s.token))
	s.Require().Len(log.Topics, 3)
	s.Require().True(log.Topics[0].Equal(core.Keccak256([]byte("Transfer(address,address,uint256)"))))
	s.Require().True(types.NewAddressFromBytes(log.Topics[1].Bytes()[12:]).Equal(s.from))
	s.Require().True(types.NewAddressFromBytes(log.Topics[2].Bytes()[12:]).Equal(s.recipient))
	s.Require().Zero(s.TransferValue.Cmp(new(big.Int).SetBytes(log.Data)))

	want := new(big.Int).Add(before, s.TransferValue)
	var after *big.Int
	s.Require().Eventually(func() bool {
		out, err := Call(s.T().Context(), s.client, nil, s.token, balanceData)
		if err != nil {
			return false
		}
		after, err = balanceOfFn.DecodeSingleReturn[*big.Int](out)
		return err == nil && want.Cmp(after) == 0
	}, 20*time.Second, s.ReceiptPollInterval, "balance not visible after transfer")

	s.T().Logf("Bind %s Test03TransactTransfer Result", s.token)
	s.T().Logf("\tTransfer %s from %s to %s", s.TransferValue, s.from, s.recipient)
	s.T().Logf("\tNonce %d, gas %d / limit %d, max fee %s, effective price %s", signed.AddressNonce(), receipt.GasUsed, signed.Gas(), signed.MaxFee(), price)
	s.T().Logf("\tRecipient balance %s -> %s", before, after)
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}

func (s *BindSuite) Test04CallUnknownSelector() {
	out, err := Call(s.T().Context(), s.client, NewCallOptions().WithFrom(s.from), s.token, []byte{0xde, 0xad, 0xbe, 0xef})
	s.Require().Error(err)
	s.Require().Nil(out)

	rpcErr, isRPCErr := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(isRPCErr, "error must be the raw *rpc.ResponseError, got %T", err)
	s.Require().NotErrorIs(err, rpc.ErrInvalidResponse)

	s.T().Logf("Bind %s Test04CallUnknownSelector Result", s.token)
	s.T().Logf("\tCode %d, message %q, data %s", rpcErr.Code, rpcErr.Message, rpcErr.Data)
}

func (s *BindSuite) Test05TransactRevertsOnChain() {
	transferFn := abi.NewFunction("transfer", abi.NewTypes(abi.Address, abi.Uint256), abi.NewTypes(abi.Bool))

	huge := new(big.Int).Add(s.MintValue, big.NewInt(1))
	data, err := transferFn.EncodeCall(s.recipient, huge)
	s.Require().NoError(err)

	tmpl := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimit(s.RevertGasLimit)
	signed, err := Transact(s.T().Context(), s.client, NewTransactOptions(s.signer, tmpl), s.token, data)
	s.Require().NoError(err)
	hash, err := signed.Hash()
	s.Require().NoError(err)
	s.Require().Equal(s.RevertGasLimit, signed.Gas())
	s.T().Logf("Test05TransactRevertsOnChain: sent oversized transfer with an explicit limit, tx %s", hash)

	receipt, err := tx.WaitForReceipt(s.T().Context(), s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Mined())
	s.Require().False(receipt.Success(), "oversized transfer must revert on chain")
	s.Require().Empty(receipt.Logs)
	price := receipt.EffectiveGasPrice
	s.Require().NotNil(price)
	s.mu.Lock()
	s.totalGas += receipt.GasUsed
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(price, new(big.Int).SetUint64(receipt.GasUsed)))
	s.mu.Unlock()

	s.T().Logf("Bind %s Test05TransactRevertsOnChain Result", s.token)
	s.T().Logf("\tTransfer %s (minted %s) reverted with status %v", huge, s.MintValue, receipt.Status)
	s.T().Logf("\tNonce %d, gas %d / limit %d", signed.AddressNonce(), receipt.GasUsed, signed.Gas())
	s.T().Logf("\tTx: %s (block %d)", hash, receipt.BlockNumber)
}
