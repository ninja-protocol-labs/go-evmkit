package eip7951

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/multicall3"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
	"github.com/ninja-protocol-labs/go-lib-cryptography/secp256r1"
)

type EIP7951Suite struct {
	suite.Suite

	RPCURL              string
	PrivateKeyHex       string
	MulticallHex        string
	NativeSymbol        string
	NativeDecimals      int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	ProbeRuntime        string

	ctx    context.Context
	cancel context.CancelFunc

	client    rpc.Client
	key       *types.PrivateKey
	from      *types.Address
	multicall *types.Address
	p256      *secp256r1.PrivateKey
	eip7951   *EIP7951
	totalFee  *big.Int
}

func TestEIP7951Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	if c.Addresses.Standard.Multicall == "" {
		t.Skip("testenv: no Multicall3 configured for this network")
	}

	suite.Run(t, &EIP7951Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		MulticallHex:        c.Addresses.Standard.Multicall,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		LimitBuffer:         130,
		ProbeRuntime:        testenv.P256VerifyGasProbeRuntimeHex,
	})
}

func (s *EIP7951Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip7951 = New(s.client)
	s.totalFee = big.NewInt(0)

	var err error
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.from = core.PubkeyToAddress(s.key.PublicKey())
	s.multicall, err = types.NewAddressFromHex(s.MulticallHex)
	s.Require().NoError(err)
	s.p256, err = secp256r1.GeneratePrivateKey()
	s.Require().NoError(err)

	s.T().Logf("SetupSuite: fresh secp256r1 key %s; P256VERIFY at %s", s.p256.PublicKey(), Address())
}

func (s *EIP7951Suite) TearDownSuite() {
	if s.totalFee != nil {
		base := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(s.NativeDecimals)), nil)
		whole, frac := new(big.Int), new(big.Int)
		whole.DivMod(s.totalFee, base, frac)
		fracStr := strings.TrimRight(fmt.Sprintf("%0*s", s.NativeDecimals, frac.String()), "0")
		decimal := whole.String()
		if fracStr != "" {
			decimal += "." + fracStr
		}
		s.T().Logf("EIP7951Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP7951Suite) Test01ChainSupportsP256Verify() {
	supported, err := s.eip7951.Supported(s.ctx, nil)
	s.Require().NoError(err)
	s.Require().True(supported)

	var code string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetCode("code", Address().String(), rpc.BlockTagLatest, &code)))
	s.Require().Equal("0x", code, "a precompile has no code, so detection must verify a known vector")

	s.T().Logf("EIP7951 Test01ChainSupportsP256Verify Result")
	s.T().Logf("\tSupported %t, eth_getCode(0x100) %s", supported, code)
}

func (s *EIP7951Suite) Test02FreshSignatureVerifies() {
	hash := sha256.Sum256([]byte("go-evmkit eip7951 live"))
	sig, err := secp256r1.Sign(s.p256, hash[:])
	s.Require().NoError(err)
	in, err := NewInput(hash, sig, s.p256.PublicKey())
	s.Require().NoError(err)

	valid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(in))
	s.Require().NoError(err)
	s.Require().True(valid)
	s.Require().True(in.VerifyOffchain())

	s.T().Logf("EIP7951 Test02FreshSignatureVerifies Result")
	s.T().Logf("\thash 0x%x, r 0x%x, s 0x%x", in.Hash, in.R, in.S)
	s.T().Logf("\tonchain %t, offchain %t", valid, in.VerifyOffchain())
}

func (s *EIP7951Suite) Test03TamperedFieldsFail() {
	hash := sha256.Sum256([]byte("tamper"))
	sig, err := secp256r1.Sign(s.p256, hash[:])
	s.Require().NoError(err)
	in, err := NewInput(hash, sig, s.p256.PublicKey())
	s.Require().NoError(err)
	other, err := secp256r1.GeneratePrivateKey()
	s.Require().NoError(err)
	otherPoint := other.PublicKey().BytesUncompressed()

	hashFlipped := *in
	hashFlipped.Hash[0] ^= 0x80
	hashValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&hashFlipped))
	s.Require().NoError(err)
	s.Require().False(hashValid)
	rFlipped := *in
	rFlipped.R[31] ^= 0x01
	rValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&rFlipped))
	s.Require().NoError(err)
	s.Require().False(rValid)
	sFlipped := *in
	sFlipped.S[31] ^= 0x01
	sValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&sFlipped))
	s.Require().NoError(err)
	s.Require().False(sValid)
	otherKey := *in
	otherKey.X, otherKey.Y = [32]byte(otherPoint[1:33]), [32]byte(otherPoint[33:65])
	keyValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&otherKey))
	s.Require().NoError(err)
	s.Require().False(keyValid)

	s.T().Logf("EIP7951 Test03TamperedFieldsFail Result")
	s.T().Logf("\thash %t, r %t, s %t, other key %t", hashValid, rValid, sValid, keyValid)
}

func (s *EIP7951Suite) Test04HighSIsAccepted() {
	hash := sha256.Sum256([]byte("malleable"))
	sig, err := secp256r1.Sign(s.p256, hash[:])
	s.Require().NoError(err)
	in, err := NewInput(hash, sig, s.p256.PublicKey())
	s.Require().NoError(err)
	order := secp256r1.Order()
	flipped := *in
	new(big.Int).Sub(new(big.Int).SetBytes(order[:]), new(big.Int).SetBytes(in.S[:])).FillBytes(flipped.S[:])

	original, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(in))
	s.Require().NoError(err)
	s.Require().True(original)
	malleated, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&flipped))
	s.Require().NoError(err)
	s.Require().True(malleated, "P256VERIFY does not enforce low s; apps needing unique signatures must")
	s.Require().True(flipped.VerifyOffchain())

	s.T().Logf("EIP7951 Test04HighSIsAccepted Result")
	s.T().Logf("\ts 0x%x %t, n-s 0x%x %t", in.S, original, flipped.S, malleated)
}

func (s *EIP7951Suite) Test05OutOfRangeInputsFailWithoutReverting() {
	hash := sha256.Sum256([]byte("ranges"))
	sig, err := secp256r1.Sign(s.p256, hash[:])
	s.Require().NoError(err)
	in, err := NewInput(hash, sig, s.p256.PublicKey())
	s.Require().NoError(err)
	order := secp256r1.Order()

	zeroR := *in
	zeroR.R = [32]byte{}
	zeroRValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&zeroR))
	s.Require().NoError(err)
	s.Require().False(zeroRValid)
	orderR := *in
	orderR.R = order
	orderRValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&orderR))
	s.Require().NoError(err)
	s.Require().False(orderRValid)
	orderS := *in
	orderS.S = order
	orderSValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&orderS))
	s.Require().NoError(err)
	s.Require().False(orderSValid)
	modulusX := *in
	modulusX.X = FieldModulus()
	modulusXValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&modulusX))
	s.Require().NoError(err)
	s.Require().False(modulusXValid)
	offCurve := *in
	offCurve.Y[31] ^= 0x01
	offCurveValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&offCurve))
	s.Require().NoError(err)
	s.Require().False(offCurveValid)
	infinity := *in
	infinity.X, infinity.Y = [32]byte{}, [32]byte{}
	infinityValid, err := s.eip7951.Verify(s.ctx, nil, NewVerifyRequest(&infinity))
	s.Require().NoError(err)
	s.Require().False(infinityValid)

	s.T().Logf("EIP7951 Test05OutOfRangeInputsFailWithoutReverting Result")
	s.T().Logf("\tr=0 %t, r=n %t, s=n %t, qx=p %t, off curve %t, infinity %t", zeroRValid, orderRValid, orderSValid, modulusXValid, offCurveValid, infinityValid)
}

func (s *EIP7951Suite) Test06WrongLengthsReturnEmpty() {
	valid, err := encoding.Hex.Decode(supportInput)
	s.Require().NoError(err)

	empty, err := bind.Call(s.ctx, s.client, nil, Address(), []byte{})
	s.Require().NoError(err)
	s.Require().Empty(empty)
	short, err := bind.Call(s.ctx, s.client, nil, Address(), valid[:InputLength-1])
	s.Require().NoError(err)
	s.Require().Empty(short)
	long, err := bind.Call(s.ctx, s.client, nil, Address(), append(append([]byte{}, valid...), 0x00))
	s.Require().NoError(err)
	s.Require().Empty(long, "a valid vector with one trailing byte still fails")
	exact, err := bind.Call(s.ctx, s.client, nil, Address(), valid)
	s.Require().NoError(err)
	exactValid, err := DecodeVerify(exact)
	s.Require().NoError(err)
	s.Require().True(exactValid)

	s.T().Logf("EIP7951 Test06WrongLengthsReturnEmpty Result")
	s.T().Logf("\t0 bytes 0x%x, 159 bytes 0x%x, 161 bytes 0x%x, 160 bytes 0x%x", empty, short, long, exact)
}

func (s *EIP7951Suite) Test07EverySpecVectorMatchesOnchain() {
	raw, err := os.ReadFile("testdata/test-vectors.json")
	s.Require().NoError(err)
	var vectors []struct {
		Input    string
		Expected string
		Name     string
	}
	s.Require().NoError(json.Unmarshal(raw, &vectors))
	s.Require().Len(vectors, 781)

	calls := make([]multicall3.Call3, 0, len(vectors))
	inputs := make([]*Input, 0, len(vectors))
	for _, v := range vectors {
		data, err := encoding.Hex.Decode(v.Input)
		s.Require().NoError(err, v.Name)
		in, err := DecodeInput(data)
		s.Require().NoError(err, v.Name)
		calls = append(calls, multicall3.NewCall3(Address(), true, data))
		inputs = append(inputs, in)
	}

	results := make([]multicall3.Result, 0, len(calls))
	for start := 0; start < len(calls); start += 200 {
		end := min(start+200, len(calls))
		calldata, err := multicall3.EncodeAggregate3(calls[start:end])
		s.Require().NoError(err)
		out, err := bind.Call(s.ctx, s.client, nil, s.multicall, calldata)
		s.Require().NoError(err)
		batch, err := multicall3.DecodeResults(out)
		s.Require().NoError(err)
		s.Require().Len(batch, end-start)
		results = append(results, batch...)
	}

	accepted, rejected := 0, 0
	for i, v := range vectors {
		s.Require().True(results[i].Success, "%s: P256VERIFY never reverts", v.Name)
		onchain, err := DecodeVerify(results[i].ReturnData)
		s.Require().NoError(err, v.Name)
		s.Require().Equal(v.Expected != "", onchain, v.Name)
		s.Require().Equal(inputs[i].VerifyOffchain(), onchain, v.Name)
		if onchain {
			accepted++
		} else {
			rejected++
		}
	}
	s.Require().Equal(566, accepted)
	s.Require().Equal(215, rejected)

	s.T().Logf("EIP7951 Test07EverySpecVectorMatchesOnchain Result")
	s.T().Logf("\t%d vectors through Multicall3 %s: %d accepted, %d rejected, onchain = expected = VerifyOffchain for all", len(vectors), s.multicall, accepted, rejected)
}

func (s *EIP7951Suite) Test08ChargesTheEIP7951PriceEvenOnFailure() {
	runtime, err := encoding.Hex.Decode(s.ProbeRuntime)
	s.Require().NoError(err)
	probeKey, err := types.GeneratePrivateKey()
	s.Require().NoError(err)
	probe := core.PubkeyToAddress(probeKey.PublicKey())
	opts := bind.NewCallOptions().WithStateOverride(rpc.NewStateOverride().WithCode(probe, runtime))
	measure := abi.NewFunction("measure", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Bool, abi.Bytes, abi.Uint256))
	valid, err := encoding.Hex.Decode(supportInput)
	s.Require().NoError(err)
	invalid := append([]byte{}, valid...)
	invalid[0] ^= 0x01

	validData, err := measure.EncodeCall(valid)
	s.Require().NoError(err)
	validOut, err := bind.Call(s.ctx, s.client, opts, probe, validData)
	s.Require().NoError(err)
	validResult, err := measure.DecodeReturn(validOut)
	s.Require().NoError(err)
	invalidData, err := measure.EncodeCall(invalid)
	s.Require().NoError(err)
	invalidOut, err := bind.Call(s.ctx, s.client, opts, probe, invalidData)
	s.Require().NoError(err)
	invalidResult, err := measure.DecodeReturn(invalidOut)
	s.Require().NoError(err)
	shortData, err := measure.EncodeCall([]byte{0x01})
	s.Require().NoError(err)
	shortOut, err := bind.Call(s.ctx, s.client, opts, probe, shortData)
	s.Require().NoError(err)
	shortResult, err := measure.DecodeReturn(shortOut)
	s.Require().NoError(err)

	s.Require().Equal(true, validResult[0])
	s.Require().Len(validResult[1], 32)
	s.Require().Equal(true, invalidResult[0])
	s.Require().Empty(invalidResult[1])
	s.Require().Equal(true, shortResult[0])
	s.Require().Empty(shortResult[1])
	validGas, invalidGas, shortGas := validResult[2].(*big.Int).Int64(), invalidResult[2].(*big.Int).Int64(), shortResult[2].(*big.Int).Int64()
	s.Require().GreaterOrEqual(validGas, int64(Gas))
	s.Require().Less(validGas, int64(Gas+1000), "the call costs 6900 plus call overhead, not RIP-7212's 3450")
	s.Require().GreaterOrEqual(invalidGas, int64(Gas))
	s.Require().Less(invalidGas, int64(Gas+1000))
	s.Require().GreaterOrEqual(shortGas, int64(Gas))
	s.Require().Less(shortGas, int64(Gas+1000))

	s.T().Logf("EIP7951 Test08ChargesTheEIP7951PriceEvenOnFailure Result")
	s.T().Logf("\tstaticcall gas incl. overhead: valid %d, invalid signature %d, 1-byte input %d (spec price %d, RIP-7212 %d)", validGas, invalidGas, shortGas, Gas, RIP7212Gas)
}

func (s *EIP7951Suite) Test09TransactionToThePrecompileSucceeds() {
	hash := sha256.Sum256([]byte("go-evmkit eip7951 tx"))
	sig, err := secp256r1.Sign(s.p256, hash[:])
	s.Require().NoError(err)
	in, err := NewInput(hash, sig, s.p256.PublicKey())
	s.Require().NoError(err)

	txCfg := tx.NewDynamicFeeTxConfigurator(s.from, Address(), big.NewInt(0), in.Encode()).WithGasLimitBuffer(s.LimitBuffer)
	txHash, err := tx.Submit(s.ctx, s.client, tx.NewDynamicFeeTxBuilder(), txCfg, s.key)
	s.Require().NoError(err)
	receipt, err := tx.WaitForReceipt(s.ctx, s.client, txHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(receipt.Status)
	s.Require().NotNil(receipt.EffectiveGasPrice)
	s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
	s.Require().GreaterOrEqual(receipt.GasUsed, uint64(21000+Gas))
	s.Require().Empty(receipt.Logs)

	atBlock, err := s.eip7951.Verify(s.ctx, bind.NewCallOptions().WithBlock(fmt.Sprintf("0x%x", receipt.BlockNumber)), NewVerifyRequest(in))
	s.Require().NoError(err)
	s.Require().True(atBlock)

	s.T().Logf("EIP7951 Test09TransactionToThePrecompileSucceeds Result")
	s.T().Logf("\ttx %s, block %d, gas used %d (21000 + calldata + %d)", txHash, receipt.BlockNumber, receipt.GasUsed, Gas)
	s.T().Logf("\tVerify at that block %t", atBlock)
}
