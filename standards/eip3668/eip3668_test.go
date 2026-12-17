package eip3668

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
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
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type EIP3668Suite struct {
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
	LookupCode          string
	MainnetRPCURL       string
	MainnetRegistryHex  string

	ctx    context.Context
	cancel context.CancelFunc

	client          rpc.Client
	key             *types.PrivateKey
	signerKey       *types.PrivateKey
	forgerKey       *types.PrivateKey
	outer           *types.Address
	inner           *types.Address
	eip3668         *EIP3668
	mainnet         *EIP3668
	mainnetRegistry *eip137.EIP137
	mainnetClient   rpc.Client
	mainnetENS      *types.Address
	gateway         *httptest.Server
	gatewayMu       sync.Mutex
	gatewayHits     []string
	expiresOffset   atomic.Int64
	forge           atomic.Bool
	lookupFn        *abi.Function
	nestedFn        *abi.Function
	resolveFn       *abi.Function
	totalFee        *big.Int
}

func TestEIP3668Suite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Testnet, testenv.UnknownNetwork)
	m := testenv.MustLoad(t, testenv.Mainnet, testenv.Ethereum)
	if c.Addresses.Standard.NicksFactory == "" {
		t.Skip("testenv: no Nick's factory configured for this network")
	}

	suite.Run(t, &EIP3668Suite{
		RPCURL:              c.RPCURL,
		PrivateKeyHex:       c.ActorPrivateKeyHex,
		NicksFactoryHex:     c.Addresses.Standard.NicksFactory,
		NativeSymbol:        c.Constant.NativeSymbol,
		NativeDecimals:      c.Constant.NativeDecimals,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      c.Constant.ReceiptTimeout,
		Salt:                "go-evmkit-eip3668",
		LookupCode:          testenv.EIP3668LookupMockByteCodeHex,
		MainnetRPCURL:       m.RPCURL,
		MainnetRegistryHex:  m.Addresses.Protocol.ENS.Registry,
	})
}

func (s *EIP3668Suite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.eip3668 = New(s.client)
	s.mainnetClient = rpc.NewClient(s.MainnetRPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.mainnet = New(s.mainnetClient)
	s.mainnetRegistry = eip137.New(s.mainnetClient)
	s.lookupFn = abi.NewFunction("lookup", abi.NewTypes(abi.Slice(abi.String), abi.Bytes, abi.Uint256), abi.NewTypes(abi.Bytes))
	s.nestedFn = abi.NewFunction("nested", abi.NewTypes(abi.Address, abi.Slice(abi.String), abi.Bytes), abi.NewTypes(abi.Bytes))
	s.resolveFn = abi.NewFunction("resolve", abi.NewTypes(abi.Bytes, abi.Bytes), abi.NewTypes(abi.Bytes))
	s.totalFee = big.NewInt(0)
	s.expiresOffset.Store(300)

	var err error
	s.mainnetENS, err = types.NewAddressFromHex(s.MainnetRegistryHex)
	s.Require().NoError(err)
	s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
	s.Require().NoError(err)
	s.signerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	s.forgerKey, err = types.GeneratePrivateKey()
	s.Require().NoError(err)
	signer := core.PubkeyToAddress(s.signerKey.PublicKey())

	factory, err := types.NewAddressFromHex(s.NicksFactoryHex)
	s.Require().NoError(err)
	deployer := deploy.NewNicksDeployer(s.client)
	run := time.Now().UnixNano()
	code, err := encoding.Hex.Decode(s.LookupCode)
	s.Require().NoError(err)
	var deployed []*types.Address
	for _, role := range []string{"outer", "inner"} {
		deployment := deploy.NewDeterministicContractDeployment(deploy.NewContractDeployment(code, abi.NewTypes(abi.Address), []any{signer}), [32]byte(core.Keccak256(fmt.Appendf(nil, "%s-%s-%d", s.Salt, role, run)).Bytes()))
		signed, err := deployer.Deploy(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)), deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		hash, err := signed.Hash()
		s.Require().NoError(err)
		receipt, err := tx.WaitForReceipt(s.ctx, s.client, hash, s.ReceiptPollInterval, s.ReceiptTimeout)
		s.Require().NoError(err)
		s.Require().True(receipt.Status, "EIP3668LookupMock deploy reverted")
		s.totalFee.Add(s.totalFee, new(big.Int).Mul(receipt.EffectiveGasPrice, new(big.Int).SetUint64(receipt.GasUsed)))
		address, err := deployer.DeployAddress(deploy.NewCreate2Request(factory, deployment))
		s.Require().NoError(err)
		s.Require().Eventually(func() bool {
			var codeHex string
			if err := s.client.Call(s.ctx, rpc.ETHGetCode("code", address.String(), rpc.BlockTagLatest, &codeHex)); err != nil {
				return false
			}
			return codeHex != "0x"
		}, 20*time.Second, s.ReceiptPollInterval, "no code visible at deployed mock %s", address)
		deployed = append(deployed, address)
	}
	s.outer, s.inner = deployed[0], deployed[1]

	s.gateway = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.gatewayMu.Lock()
		s.gatewayHits = append(s.gatewayHits, r.Method+" "+r.URL.Path)
		s.gatewayMu.Unlock()

		switch {
		case strings.HasPrefix(r.URL.Path, "/fail"):
			w.WriteHeader(http.StatusBadGateway)
			return
		case strings.HasPrefix(r.URL.Path, "/reject"):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"sender not served"}`))
			return
		}

		parts := strings.Split(r.URL.Path, "/")
		senderHex, dataHex := parts[len(parts)-1], ""
		if r.Method == http.MethodGet {
			senderHex, dataHex = parts[len(parts)-2], strings.TrimSuffix(parts[len(parts)-1], ".json")
		} else {
			var body struct {
				Data   string `json:"data"`
				Sender string `json:"sender"`
			}
			raw, err := io.ReadAll(r.Body)
			if err != nil || json.Unmarshal(raw, &body) != nil || body.Sender != senderHex {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			dataHex = body.Data
		}
		sender, err := types.NewAddressFromHex(senderHex)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		query, err := encoding.Hex.Decode(dataHex)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		result := append([]byte("echo:"), query...)
		expires := uint64(time.Now().Unix() + s.expiresOffset.Load())
		digest := core.Keccak256(slices.Concat([]byte{0x19, 0x00}, sender.Bytes(), new(big.Int).SetUint64(expires).FillBytes(make([]byte, 8)), core.Keccak256(query).Bytes(), core.Keccak256(result).Bytes()))
		signingKey := s.signerKey
		if s.forge.Load() {
			signingKey = s.forgerKey
		}
		sig, err := signingKey.Sign(digest)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		response, err := abi.Pack(abi.NewTypes(abi.Bytes, abi.Uint64, abi.Bytes), result, expires, sig.LegacyBytes())
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"data":"%s"}`, encoding.Hex.EncodePrefixed(response))
	}))

	s.T().Logf("SetupSuite: lookup mocks outer %s and inner %s trust signer %s; gateway %s", s.outer, s.inner, signer, s.gateway.URL)
}

func (s *EIP3668Suite) TearDownSuite() {
	if s.gateway != nil {
		s.gateway.Close()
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
		s.T().Logf("EIP3668Suite total fee spent: %s %s", decimal, s.NativeSymbol)
	}

	if s.cancel != nil {
		s.cancel()
	}
}

func (s *EIP3668Suite) SetupTest() {
	s.gatewayMu.Lock()
	s.gatewayHits = nil
	s.gatewayMu.Unlock()
	s.expiresOffset.Store(300)
	s.forge.Store(false)
}

func (s *EIP3668Suite) Test01PlainCallTakesNoLookup() {
	signerFn := abi.NewFunction("signer", nil, abi.NewTypes(abi.Address))
	calldata, err := signerFn.EncodeCall()
	s.Require().NoError(err)
	result, err := s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().NoError(err)
	s.Require().Zero(result.Lookups)
	s.Require().Equal(calldata, result.Calldata)
	signer, err := signerFn.DecodeSingleReturn[*types.Address](result.Return)
	s.Require().NoError(err)
	s.Require().True(signer.Equal(core.PubkeyToAddress(s.signerKey.PublicKey())))
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Empty(hits)

	s.T().Logf("EIP3668 Test01PlainCallTakesNoLookup Result")
	s.T().Logf("\tsigner() = %s with no gateway request", signer)
}

func (s *EIP3668Suite) Test02GETLookupReturnsTheSignedAnswer() {
	calldata, err := s.lookupFn.EncodeCall([]any{s.gateway.URL + "/get/{sender}/{data}.json"}, []byte("hi"), big.NewInt(1))
	s.Require().NoError(err)
	var blockHex string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHBlockNumber("block", &blockHex)))
	at := bind.NewCallOptions().WithBlock(blockHex)
	result, err := s.eip3668.Call(s.ctx, at, NewCallRequest(s.outer, calldata))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	answer, err := s.lookupFn.DecodeSingleReturn[[]byte](result.Return)
	s.Require().NoError(err)
	s.Require().Equal("echo:hi", string(answer))
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Equal([]string{"GET /get/" + strings.ToLower(s.outer.String()) + "/0x6869.json"}, hits)

	replay, err := bind.Call(s.ctx, s.client, at, s.outer, result.Calldata)
	s.Require().NoError(err)
	s.Require().Equal(result.Return, replay)
	_, err = bind.Call(s.ctx, s.client, at, s.outer, calldata)
	lookup, ok := OffchainLookupFromError(err)
	s.Require().True(ok, "%v", err)
	s.Require().True(lookup.Sender.Equal(s.outer))
	s.Require().Equal([]byte("hi"), lookup.CallData)
	s.Require().Equal([]string{s.gateway.URL + "/get/{sender}/{data}.json"}, lookup.URLs)

	s.T().Logf("EIP3668 Test02GETLookupReturnsTheSignedAnswer Result")
	s.T().Logf("\tlookup(hi) at block %s -> %q after 1 lookup; the callback calldata (%d bytes) replays to the same answer", blockHex, answer, len(result.Calldata))
}

func (s *EIP3668Suite) Test03POSTLookupsChainThreeRounds() {
	calldata, err := s.lookupFn.EncodeCall([]any{s.gateway.URL + "/post/{sender}"}, []byte("hi"), big.NewInt(3))
	s.Require().NoError(err)
	result, err := s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().NoError(err)
	s.Require().Equal(3, result.Lookups)
	answer, err := s.lookupFn.DecodeSingleReturn[[]byte](result.Return)
	s.Require().NoError(err)
	s.Require().Equal("echo:echo:echo:hi", string(answer))
	post := "POST /post/" + strings.ToLower(s.outer.String())
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Equal([]string{post, post, post}, hits)

	s.T().Logf("EIP3668 Test03POSTLookupsChainThreeRounds Result")
	s.T().Logf("\tlookup(hi, 3) -> %q via 3 POSTs", answer)
}

func (s *EIP3668Suite) Test04FailingGatewaysAreSkipped() {
	calldata, err := s.lookupFn.EncodeCall([]any{"ipfs://bafy/{data}", s.gateway.URL + "/fail/{data}", s.gateway.URL + "/get/{sender}/{data}"}, []byte("hi"), big.NewInt(1))
	s.Require().NoError(err)
	result, err := s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().NoError(err)
	answer, err := s.lookupFn.DecodeSingleReturn[[]byte](result.Return)
	s.Require().NoError(err)
	s.Require().Equal("echo:hi", string(answer))
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Equal([]string{"GET /fail/0x6869", "GET /get/" + strings.ToLower(s.outer.String()) + "/0x6869"}, hits)

	s.T().Logf("EIP3668 Test04FailingGatewaysAreSkipped Result")
	s.T().Logf("\tipfs:// skipped, 502 skipped, third URL answered %q", answer)
}

func (s *EIP3668Suite) Test05GatewayRejectionStops() {
	calldata, err := s.lookupFn.EncodeCall([]any{s.gateway.URL + "/reject/{data}", s.gateway.URL + "/get/{sender}/{data}"}, []byte("hi"), big.NewInt(1))
	s.Require().NoError(err)
	result, err := s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().ErrorIs(err, ErrGatewayRejected)
	s.Require().ErrorContains(err, "answered 404: sender not served")
	s.Require().Nil(result)
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Equal([]string{"GET /reject/0x6869"}, hits)

	s.T().Logf("EIP3668 Test05GatewayRejectionStops Result")
	s.T().Logf("\t%v", err)
}

func (s *EIP3668Suite) Test06LookupLimit() {
	calldata, err := s.lookupFn.EncodeCall([]any{s.gateway.URL + "/post/{sender}"}, []byte("hi"), big.NewInt(5))
	s.Require().NoError(err)
	result, err := s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().ErrorIs(err, ErrTooManyLookups)
	s.Require().Nil(result)
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Len(hits, DefaultMaxLookups)
	result, err = New(s.client, WithMaxLookups(5)).Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().NoError(err)
	s.Require().Equal(5, result.Lookups)
	answer, err := s.lookupFn.DecodeSingleReturn[[]byte](result.Return)
	s.Require().NoError(err)
	s.Require().Equal("echo:echo:echo:echo:echo:hi", string(answer))

	s.T().Logf("EIP3668 Test06LookupLimit Result")
	s.T().Logf("\t5 rounds stop at the default %d lookups; WithMaxLookups(5) reaches %q", DefaultMaxLookups, answer)
}

func (s *EIP3668Suite) Test07NestedLookupIsRejected() {
	calldata, err := s.nestedFn.EncodeCall(s.inner, []any{s.gateway.URL + "/get/{sender}/{data}"}, []byte("hi"))
	s.Require().NoError(err)
	result, err := s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	s.Require().ErrorIs(err, ErrSenderMismatch)
	s.Require().Nil(result)
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Empty(hits)

	s.T().Logf("EIP3668 Test07NestedLookupIsRejected Result")
	s.T().Logf("\t%v", err)
}

func (s *EIP3668Suite) Test08ContractRejectsForgedAndExpiredAnswers() {
	calldata, err := s.lookupFn.EncodeCall([]any{s.gateway.URL + "/get/{sender}/{data}"}, []byte("hi"), big.NewInt(1))
	s.Require().NoError(err)

	s.forge.Store(true)
	_, err = s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	forged, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Contains(string(forged.Data), "0xbf18af43")
	s.Require().Contains(strings.ToLower(string(forged.Data)), strings.TrimPrefix(strings.ToLower(core.PubkeyToAddress(s.forgerKey.PublicKey()).String()), "0x"))

	s.forge.Store(false)
	s.expiresOffset.Store(-3600)
	_, err = s.eip3668.Call(s.ctx, nil, NewCallRequest(s.outer, calldata))
	expired, ok := errors.AsType[*rpc.ResponseError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Contains(string(expired.Data), "0xbd5e8a47")

	s.T().Logf("EIP3668 Test08ContractRejectsForgedAndExpiredAnswers Result")
	s.T().Logf("\tforged signer: InvalidSigner %s", forged.Data)
	s.T().Logf("\texpired: ResponseExpired %s", expired.Data)
}

func (s *EIP3668Suite) Test09MainnetOffchainExampleEth() {
	var dnsName []byte
	for _, label := range strings.Split("offchainexample.eth", ".") {
		dnsName = append(append(dnsName, byte(len(label))), label...)
	}
	dnsName = append(dnsName, 0)
	node := eip137.Namehash("offchainexample.eth")
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, node))
	s.Require().NoError(err)
	addr, err := eip137.EncodeAddr(node)
	s.Require().NoError(err)
	calldata, err := s.resolveFn.EncodeCall(dnsName, addr)
	s.Require().NoError(err)

	result, err := s.mainnet.Call(s.ctx, nil, NewCallRequest(resolver, calldata))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	inner, err := s.resolveFn.DecodeSingleReturn[[]byte](result.Return)
	s.Require().NoError(err)
	resolved, err := eip137.DecodeAddr(inner)
	s.Require().NoError(err)
	s.Require().Equal("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", resolved.String())

	s.T().Logf("EIP3668 Test09MainnetOffchainExampleEth Result")
	s.T().Logf("\tresolver %s answered addr(offchainexample.eth) = %s through its gateway", resolver, resolved)
}

func (s *EIP3668Suite) Test10MainnetBaseNameThroughCoinbaseGateway() {
	var dnsName []byte
	for _, label := range strings.Split("jesse.base.eth", ".") {
		dnsName = append(append(dnsName, byte(len(label))), label...)
	}
	dnsName = append(dnsName, 0)
	resolver, err := s.mainnetRegistry.Resolver(s.ctx, nil, eip137.NewNodeRequest(s.mainnetENS, eip137.Namehash("base.eth")))
	s.Require().NoError(err)
	addr, err := eip137.EncodeAddr(eip137.Namehash("jesse.base.eth"))
	s.Require().NoError(err)
	calldata, err := s.resolveFn.EncodeCall(dnsName, addr)
	s.Require().NoError(err)

	_, err = bind.Call(s.ctx, s.mainnetClient, nil, resolver, calldata)
	lookup, ok := OffchainLookupFromError(err)
	s.Require().True(ok, "%v", err)
	s.Require().True(lookup.Sender.Equal(resolver))
	result, err := s.mainnet.Call(s.ctx, nil, NewCallRequest(resolver, calldata))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	inner, err := s.resolveFn.DecodeSingleReturn[[]byte](result.Return)
	s.Require().NoError(err)
	resolved, err := eip137.DecodeAddr(inner)
	s.Require().NoError(err)
	s.Require().False(resolved.IsZero())

	s.T().Logf("EIP3668 Test10MainnetBaseNameThroughCoinbaseGateway Result")
	s.T().Logf("\tbase.eth resolver %s sent %v; addr(jesse.base.eth) = %s", resolver, lookup.URLs, resolved)
}
