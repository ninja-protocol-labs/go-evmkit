package universalresolver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip137"
	"github.com/ninja-protocol-labs/go-evmkit/standards/eip3668"
	eip3668mocks "github.com/ninja-protocol-labs/go-evmkit/standards/eip3668/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type UniversalResolverSuite struct {
	suite.Suite

	RPCURL               string
	UniversalResolverHex string
	ResolverMockCode     string
	ENSIP15MockCode      string
	Timeout              time.Duration

	ctx         context.Context
	cancel      context.CancelFunc
	client      rpc.Client
	ur          *UniversalResolver
	contract    *types.Address
	mock        *types.Address
	ensip15     *types.Address
	answer      *types.Address
	mockOpts    *bind.CallOptions
	gateway     *httptest.Server
	gatewayMu   sync.Mutex
	gatewayHits []string
	textFn      *abi.Function
}

func TestUniversalResolverSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	if c.Addresses.Protocol.ENS.UniversalResolver == "" {
		t.Skip("testenv: no UniversalResolver configured for this network")
	}

	suite.Run(t, &UniversalResolverSuite{
		RPCURL:               c.RPCURL,
		UniversalResolverHex: c.Addresses.Protocol.ENS.UniversalResolver,
		ResolverMockCode:     testenv.OffchainResolverMockRuntimeHex,
		ENSIP15MockCode:      testenv.ENSIP15MockRuntimeHex,
		Timeout:              5 * time.Minute,
	})
}

func (s *UniversalResolverSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)
	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.ur = New(s.client)
	s.contract = types.MustNewAddressFromHex(s.UniversalResolverHex)
	s.mock = types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1135")
	s.ensip15 = types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1515")
	s.answer = types.MustNewAddressFromHex("0x1111111111111111111111111111111111111111")
	s.textFn = abi.NewFunction("text", abi.NewTypes(abi.Bytes32, abi.String), abi.NewTypes(abi.String))

	s.gateway = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimSuffix(r.URL.Path, ".json"), "/")
		data, err := encoding.Hex.Decode(parts[len(parts)-1])
		s.gatewayMu.Lock()
		s.gatewayHits = append(s.gatewayHits, r.Method+" "+encoding.Hex.EncodePrefixed(data[:min(len(data), 4)]))
		s.gatewayMu.Unlock()
		if err != nil || len(data) < 4 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var answer []byte
		switch [4]byte(data[:4]) {
		case [4]byte{0x3b, 0x3b, 0x57, 0xde}:
			answer, err = abi.Pack(abi.NewTypes(abi.Address), s.answer)
		case [4]byte{0x59, 0xd1, 0xd4, 0x3c}:
			vals, decErr := s.textFn.DecodeCall(data)
			if decErr != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			switch vals[1].(string) {
			case "http404":
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = io.WriteString(w, `{"message":"no such record"}`)
				return
			case "garbage":
				_, _ = io.WriteString(w, `{"nope":1}`)
				return
			}
			answer, err = abi.Pack(abi.NewTypes(abi.String), "value:"+vals[1].(string))
		default:
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"data": encoding.Hex.EncodePrefixed(answer)})
	}))

	resolverCode, err := encoding.Hex.Decode(s.ResolverMockCode)
	s.Require().NoError(err)
	ensip15Code, err := encoding.Hex.Decode(s.ENSIP15MockCode)
	s.Require().NoError(err)
	url := s.gateway.URL + "/{sender}/{data}.json"
	override := rpc.NewStateOverride().WithCode(s.mock, resolverCode).WithCode(s.ensip15, ensip15Code)
	var length [32]byte
	big.NewInt(int64(len(url)*2 + 1)).FillBytes(length[:])
	override.WithState(s.mock, [32]byte{}, length)
	base := new(big.Int).SetBytes(core.Keccak256(make([]byte, 32)).Bytes())
	for i := 0; i*32 < len(url); i++ {
		var slot, chunk [32]byte
		new(big.Int).Add(base, big.NewInt(int64(i))).FillBytes(slot[:])
		copy(chunk[:], url[i*32:min(len(url), i*32+32)])
		override.WithState(s.mock, slot, chunk)
	}
	s.mockOpts = bind.NewCallOptions().WithStateOverride(override)

	var chainID string
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHChainID("chain", &chainID)))
	s.T().Logf("UniversalResolverSuite ready: chain %s, universal resolver %s, mock gateway %s", chainID, s.contract, s.gateway.URL)
}

func (s *UniversalResolverSuite) TearDownSuite() {
	if s.gateway != nil {
		s.gateway.Close()
	}
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *UniversalResolverSuite) SetupTest() {
	s.gatewayMu.Lock()
	s.gatewayHits = nil
	s.gatewayMu.Unlock()
}

func (s *UniversalResolverSuite) Test01ProxyReportsTheENSv2Deployment() {
	req := NewContractRequest(s.contract)
	implementation, err := s.ur.Implementation(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(implementation.IsZero())
	inner, err := s.ur.Implementation(s.ctx, nil, NewContractRequest(implementation))
	s.Require().NoError(err)
	admin, err := s.ur.Admin(s.ctx, nil, req)
	s.Require().NoError(err)
	isV2, err := s.ur.IsENSv2(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().True(isV2)
	root, err := s.ur.RootRegistry(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(root.IsZero())
	provider, err := s.ur.BatchGatewayProvider(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(provider.IsZero())
	namer, err := s.ur.ContractNamer(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(namer.IsZero())

	for _, id := range []erc165.InterfaceID{IUniversalResolverID, IUniversalResolverExtendedID, INormalizedUniversalResolverID, INormalizedUniversalResolverExtendedID, IContractNamerID} {
		supported, err := s.ur.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, id))
		s.Require().NoError(err)
		s.Require().True(supported, "0x%x", id)
	}
	stale, err := s.ur.SupportsInterface(s.ctx, nil, erc165.NewSupportsInterfaceRequest(s.contract, erc165.InterfaceID{0xcd, 0x19, 0x1b, 0x34}))
	s.Require().NoError(err)
	s.Require().False(stale)

	s.T().Logf("UniversalResolver Test01ProxyReportsTheENSv2Deployment Result")
	s.T().Logf("\tproxy %s -> %s -> %s, admin %s", s.contract, implementation, inner, admin)
	s.T().Logf("\tisENSv2 true, root registry %s, batch gateway provider %s, contract namer %s", root, provider, namer)
	s.T().Logf("\tsupports 0x6cd2d09b 0x9e2af83e 0xfe0badd6 0x17cd12d9 0x6f3ff726, not ENSIP-23's 0xcd191b34")
}

func (s *UniversalResolverSuite) Test02OnchainNameResolvesWithoutLookups() {
	name, err := EncodeName("vitalik.eth")
	s.Require().NoError(err)
	data, err := eip137.EncodeAddr(eip137.Namehash("vitalik.eth"))
	s.Require().NoError(err)

	result, err := s.ur.Resolve(s.ctx, nil, NewResolveRequest(s.contract, name, data))
	s.Require().NoError(err)
	s.Require().Zero(result.Lookups)
	resolved, err := eip137.DecodeAddr(result.Result)
	s.Require().NoError(err)
	s.Require().Equal("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", resolved.String())
	found, err := s.ur.FindResolver(s.ctx, nil, NewNameRequest(s.contract, name))
	s.Require().NoError(err)
	s.Require().True(found.Resolver.Equal(result.Resolver))
	s.Require().Equal(eip137.Namehash("vitalik.eth").String(), found.Node.String())
	s.Require().Zero(found.ResolverOffset.Sign())

	s.T().Logf("UniversalResolver Test02OnchainNameResolvesWithoutLookups Result")
	s.T().Logf("\taddr(vitalik.eth) = %s via %s with no lookup", resolved, result.Resolver)
}

func (s *UniversalResolverSuite) Test03FindResolverWalksUpToTheParent() {
	name, err := EncodeName("sub.nick.eth")
	s.Require().NoError(err)
	parent, err := EncodeName("nick.eth")
	s.Require().NoError(err)

	found, err := s.ur.FindResolver(s.ctx, nil, NewNameRequest(s.contract, name))
	s.Require().NoError(err)
	s.Require().Equal("0xe3d81fd7b7e26b124642b4f160ea05f65a28ecfac48ab767c02530f7865e1c4c", found.Node.String())
	s.Require().Equal("4", found.ResolverOffset.String())
	fromParent, err := s.ur.FindResolver(s.ctx, nil, NewNameRequest(s.contract, parent))
	s.Require().NoError(err)
	s.Require().True(found.Resolver.Equal(fromParent.Resolver))
	s.Require().Zero(fromParent.ResolverOffset.Sign())
	missing, err := EncodeName("go-evmkit-no-such-name-7f3a9c.eth")
	s.Require().NoError(err)
	none, err := s.ur.FindResolver(s.ctx, nil, NewNameRequest(s.contract, missing))
	s.Require().NoError(err)
	s.Require().True(none.Resolver.IsZero())

	s.T().Logf("UniversalResolver Test03FindResolverWalksUpToTheParent Result")
	s.T().Logf("\tsub.nick.eth uses nick.eth's resolver %s at offset %s (the ENSIP-23 example); an unregistered name has none", found.Resolver, found.ResolverOffset)
}

func (s *UniversalResolverSuite) Test04RequireResolverFlagsExtendedResolvers() {
	name, err := EncodeName("jesse.base.eth")
	s.Require().NoError(err)

	info, err := s.ur.RequireResolver(s.ctx, nil, NewNameRequest(s.contract, name))
	s.Require().NoError(err)
	s.Require().Equal(name, info.Name)
	s.Require().Equal(eip137.Namehash("jesse.base.eth").String(), info.Node.String())
	s.Require().True(info.Extended)
	s.Require().False(info.Resolver.IsZero())
	missing, err := EncodeName("go-evmkit-no-such-name-7f3a9c.eth")
	s.Require().NoError(err)
	_, err = s.ur.RequireResolver(s.ctx, nil, NewNameRequest(s.contract, missing))
	s.Require().ErrorIs(err, ErrResolverNotFound)

	s.T().Logf("UniversalResolver Test04RequireResolverFlagsExtendedResolvers Result")
	s.T().Logf("\tjesse.base.eth: ENSIP-10 resolver %s at offset %s; an unregistered name reverts ResolverNotFound", info.Resolver, info.Offset)
}

func (s *UniversalResolverSuite) Test05BaseNameResolvesThroughTheLocalBatchGateway() {
	name, err := EncodeName("jesse.base.eth")
	s.Require().NoError(err)
	data, err := eip137.EncodeAddr(eip137.Namehash("jesse.base.eth"))
	s.Require().NoError(err)
	var seen []string
	var senders []*types.Address
	var seenMu sync.Mutex
	inner := eip3668mocks.NewGateway(s.T())
	inner.EXPECT().Query(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, lookup *eip3668.OffchainLookup) ([]byte, error) {
		seenMu.Lock()
		seen = append(seen, lookup.URLs...)
		senders = append(senders, lookup.Sender)
		seenMu.Unlock()
		return eip3668.NewHTTPGateway(nil).Query(ctx, lookup)
	})

	result, err := New(s.client, WithGateway(inner)).Resolve(s.ctx, nil, NewResolveRequest(s.contract, name, data))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	resolved, err := eip137.DecodeAddr(result.Result)
	s.Require().NoError(err)
	s.Require().False(resolved.IsZero())
	s.Require().NotEmpty(seen)
	s.Require().NotContains(seen, LocalBatchGatewayURL)
	s.Require().NotContains(seen, "https://ccip-v3.ens.xyz")
	for _, sender := range senders {
		s.Require().False(sender.Equal(s.contract), "the lookup reached the inner gateway unbatched")
		s.Require().False(sender.IsZero())
	}

	s.T().Logf("UniversalResolver Test05BaseNameResolvesThroughTheLocalBatchGateway Result")
	s.T().Logf("\taddr(jesse.base.eth) = %s after %d lookup; fetched locally from %v, never from ccip-v3.ens.xyz", resolved, result.Lookups, seen)
	s.T().Logf("\tresolver %s, batched lookups sent by %v", result.Resolver, senders)
}

func (s *UniversalResolverSuite) Test06ExternalBatchGatewayAgrees() {
	name, err := EncodeName("jesse.base.eth")
	s.Require().NoError(err)
	data, err := eip137.EncodeAddr(eip137.Namehash("jesse.base.eth"))
	s.Require().NoError(err)

	local, err := s.ur.Resolve(s.ctx, nil, NewResolveRequest(s.contract, name, data))
	s.Require().NoError(err)
	external, err := s.ur.ResolveWithGateways(s.ctx, nil, NewResolveWithGatewaysRequest(s.contract, name, data, []string{"https://ccip-v3.ens.xyz"}))
	if errors.Is(err, eip3668.ErrGatewayUnavailable) {
		s.T().Skipf("ccip-v3.ens.xyz did not answer: %v", err)
	}
	s.Require().NoError(err)
	s.Require().Equal(local.Result, external.Result)
	s.Require().True(local.Resolver.Equal(external.Resolver))
	s.Require().Equal(1, external.Lookups)

	s.T().Logf("UniversalResolver Test06ExternalBatchGatewayAgrees Result")
	s.T().Logf("\tccip-v3.ens.xyz and the local batch gateway both answer 0x%x", external.Result)
}

func (s *UniversalResolverSuite) Test07OffchainExampleThroughExtendedResolver() {
	name, err := EncodeName("offchainexample.eth")
	s.Require().NoError(err)
	data, err := eip137.EncodeAddr(eip137.Namehash("offchainexample.eth"))
	s.Require().NoError(err)

	result, err := s.ur.Resolve(s.ctx, nil, NewResolveRequest(s.contract, name, data))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	resolved, err := eip137.DecodeAddr(result.Result)
	s.Require().NoError(err)
	s.Require().Equal("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", resolved.String())

	s.T().Logf("UniversalResolver Test07OffchainExampleThroughExtendedResolver Result")
	s.T().Logf("\taddr(offchainexample.eth) = %s via %s after %d lookup", resolved, result.Resolver, result.Lookups)
}

func (s *UniversalResolverSuite) Test08MulticallAnswersSeveralProfiles() {
	node := eip137.Namehash("nick.eth")
	name, err := EncodeName("nick.eth")
	s.Require().NoError(err)
	addr, err := eip137.EncodeAddr(node)
	s.Require().NoError(err)
	url, err := s.textFn.EncodeCall(node.Bytes(), "url")
	s.Require().NoError(err)
	data, err := EncodeMulticall([][]byte{addr, url, {0x00, 0x00, 0x00, 0x00}})
	s.Require().NoError(err)

	result, err := s.ur.Resolve(s.ctx, nil, NewResolveRequest(s.contract, name, data))
	s.Require().NoError(err)
	items, err := DecodeMulticall(result.Result)
	s.Require().NoError(err)
	s.Require().Len(items, 3)
	s.Require().NoError(MulticallItemError(items[0]))
	resolved, err := eip137.DecodeAddr(items[0])
	s.Require().NoError(err)
	s.Require().Equal("0xb8c2C29ee19D8307cb7255e1Cd9CbDE883A267d5", resolved.String())
	s.Require().NoError(MulticallItemError(items[1]))
	text, err := s.textFn.DecodeSingleReturn[string](items[1])
	s.Require().NoError(err)
	s.Require().Error(MulticallItemError(items[2]))

	s.T().Logf("UniversalResolver Test08MulticallAnswersSeveralProfiles Result")
	s.T().Logf("\tnick.eth: addr %s, url %q, selector 0x00000000 -> %v", resolved, text, MulticallItemError(items[2]))
}

func (s *UniversalResolverSuite) Test09ReverseVerifiesThePrimaryName() {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")

	result, err := s.ur.Reverse(s.ctx, nil, NewReverseRequest(s.contract, vitalik.Bytes(), new(big.Int).SetUint64(CoinTypeETH)))
	s.Require().NoError(err)
	s.Require().Equal("vitalik.eth", result.Primary)
	s.Require().False(result.Resolver.IsZero())
	s.Require().False(result.ReverseResolver.IsZero())
	gateways, err := s.ur.ReverseWithGateways(s.ctx, nil, NewReverseWithGatewaysRequest(s.contract, vitalik.Bytes(), new(big.Int).SetUint64(CoinTypeETH), []string{LocalBatchGatewayURL}))
	s.Require().NoError(err)
	s.Require().Equal(result.Primary, gateways.Primary)

	s.T().Logf("UniversalResolver Test09ReverseVerifiesThePrimaryName Result")
	s.T().Logf("\treverse(%s, 60) = %q, forward resolver %s, reverse resolver %s", vitalik, result.Primary, result.Resolver, result.ReverseResolver)
}

func (s *UniversalResolverSuite) Test10ReverseWithoutPrimaryNameIsEmpty() {
	unnamed := types.MustNewAddressFromHex("0x00000000000000000000000000000000000E1135")

	result, err := s.ur.Reverse(s.ctx, nil, NewReverseRequest(s.contract, unnamed.Bytes(), new(big.Int).SetUint64(CoinTypeETH)))
	s.Require().NoError(err)
	s.Require().Empty(result.Primary)
	s.Require().True(result.Resolver.IsZero())
	_, err = s.ur.Reverse(s.ctx, nil, NewReverseRequest(s.contract, []byte{}, new(big.Int).SetUint64(CoinTypeETH)))
	s.Require().ErrorIs(err, bind.ErrInvalidRequest)

	s.T().Logf("UniversalResolver Test10ReverseWithoutPrimaryNameIsEmpty Result")
	s.T().Logf("\treverse(%s, 60) = %q with reverse resolver %s", unnamed, result.Primary, result.ReverseResolver)
}

func (s *UniversalResolverSuite) Test11UnknownNameAndNonContractResolverRevert() {
	missing, err := EncodeName("go-evmkit-no-such-name-7f3a9c.eth")
	s.Require().NoError(err)
	data, err := eip137.EncodeAddr(eip137.Namehash("go-evmkit-no-such-name-7f3a9c.eth"))
	s.Require().NoError(err)

	_, err = s.ur.Resolve(s.ctx, nil, NewResolveRequest(s.contract, missing, data))
	s.Require().ErrorIs(err, ErrResolverNotFound)
	_, eoaErr := s.ur.ResolveWithResolver(s.ctx, nil, NewResolveWithResolverRequest(s.contract, types.MustNewAddressFromHex("0x000000000000000000000000000000000000dEaD"), missing, data, []string{LocalBatchGatewayURL}))
	s.Require().ErrorIs(eoaErr, ErrResolverNotContract)

	s.T().Logf("UniversalResolver Test11UnknownNameAndNonContractResolverRevert Result")
	s.T().Logf("\tunregistered name: %v", errors.Unwrap(err))
	s.T().Logf("\tEOA resolver: ResolverNotContract")
}

func (s *UniversalResolverSuite) Test12OverriddenResolverAnswersThroughOurGateway() {
	name, err := EncodeName("mock.eth")
	s.Require().NoError(err)
	data, err := eip137.EncodeAddr(eip137.Namehash("mock.eth"))
	s.Require().NoError(err)

	result, err := s.ur.ResolveWithResolver(s.ctx, s.mockOpts, NewResolveWithResolverRequest(s.contract, s.mock, name, data, []string{LocalBatchGatewayURL}))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	resolved, err := eip137.DecodeAddr(result.Result)
	s.Require().NoError(err)
	s.Require().True(resolved.Equal(s.answer))
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	s.Require().Equal([]string{"GET 0x3b3b57de"}, hits)

	s.T().Logf("UniversalResolver Test12OverriddenResolverAnswersThroughOurGateway Result")
	s.T().Logf("\tmock resolver %s answered %s through %s", s.mock, resolved, s.gateway.URL)
}

func (s *UniversalResolverSuite) Test13GatewayHTTPErrorSurfacesAsHttpError() {
	node := eip137.Namehash("mock.eth")
	name, err := EncodeName("mock.eth")
	s.Require().NoError(err)
	data, err := s.textFn.EncodeCall(node.Bytes(), "http404")
	s.Require().NoError(err)

	_, err = s.ur.ResolveWithResolver(s.ctx, s.mockOpts, NewResolveWithResolverRequest(s.contract, s.mock, name, data, []string{LocalBatchGatewayURL}))
	s.Require().ErrorIs(err, ErrHTTPError)
	httpErr, ok := errors.AsType[*HTTPError](err)
	s.Require().True(ok)
	s.Require().Equal(NewHTTPError(404, "no such record"), httpErr)

	s.T().Logf("UniversalResolver Test13GatewayHTTPErrorSurfacesAsHttpError Result")
	s.T().Logf("\t%v", httpErr)
}

func (s *UniversalResolverSuite) Test14MalformedGatewayAnswerSurfacesAsErrorString() {
	node := eip137.Namehash("mock.eth")
	name, err := EncodeName("mock.eth")
	s.Require().NoError(err)
	data, err := s.textFn.EncodeCall(node.Bytes(), "garbage")
	s.Require().NoError(err)

	_, err = s.ur.ResolveWithResolver(s.ctx, s.mockOpts, NewResolveWithResolverRequest(s.contract, s.mock, name, data, []string{LocalBatchGatewayURL}))
	s.Require().ErrorIs(err, ErrUnknown)
	s.Require().ErrorContains(err, "eip3668: invalid gateway response")

	s.T().Logf("UniversalResolver Test14MalformedGatewayAnswerSurfacesAsErrorString Result")
	s.T().Logf("\tthe batch gateway's Error(string) came back from the contract: %v", errors.Unwrap(err))
}

func (s *UniversalResolverSuite) Test15ResolverRevertAndUnsupportedProfile() {
	node := eip137.Namehash("mock.eth")
	name, err := EncodeName("mock.eth")
	s.Require().NoError(err)
	contenthash := append([]byte{0xbc, 0x1c, 0x58, 0xd1}, node.Bytes()...)
	nameCall := append([]byte{0x69, 0x1f, 0x34, 0x31}, node.Bytes()...)

	_, err = s.ur.ResolveWithResolver(s.ctx, s.mockOpts, NewResolveWithResolverRequest(s.contract, s.mock, name, contenthash, []string{LocalBatchGatewayURL}))
	reverted, ok := errors.AsType[*ResolverRevertError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal(append([]byte{0x13, 0x4d, 0xe5, 0xf5}, node.Bytes()...), reverted.ErrorData)
	_, err = s.ur.ResolveWithResolver(s.ctx, s.mockOpts, NewResolveWithResolverRequest(s.contract, s.mock, name, nameCall, []string{LocalBatchGatewayURL}))
	unsupported, ok := errors.AsType[*UnsupportedResolverProfileError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal([4]byte{0x90, 0x61, 0xb9, 0x23}, unsupported.Selector)

	s.T().Logf("UniversalResolver Test15ResolverRevertAndUnsupportedProfile Result")
	s.T().Logf("\tcontenthash: %v", reverted)
	s.T().Logf("\tname(): %v (the extended resolve() selector)", unsupported)
}

func (s *UniversalResolverSuite) Test16MulticallRunsLookupsInOneBatch() {
	node := eip137.Namehash("mock.eth")
	name, err := EncodeName("mock.eth")
	s.Require().NoError(err)
	addr, err := eip137.EncodeAddr(node)
	s.Require().NoError(err)
	avatar, err := s.textFn.EncodeCall(node.Bytes(), "avatar")
	s.Require().NoError(err)
	missing, err := s.textFn.EncodeCall(node.Bytes(), "http404")
	s.Require().NoError(err)
	contenthash := append([]byte{0xbc, 0x1c, 0x58, 0xd1}, node.Bytes()...)
	nameCall := append([]byte{0x69, 0x1f, 0x34, 0x31}, node.Bytes()...)
	data, err := EncodeMulticall([][]byte{addr, avatar, missing, contenthash, nameCall})
	s.Require().NoError(err)

	result, err := s.ur.ResolveWithResolver(s.ctx, s.mockOpts, NewResolveWithResolverRequest(s.contract, s.mock, name, data, []string{LocalBatchGatewayURL}))
	s.Require().NoError(err)
	s.Require().Equal(1, result.Lookups)
	items, err := DecodeMulticall(result.Result)
	s.Require().NoError(err)
	s.Require().Len(items, 5)
	resolved, err := eip137.DecodeAddr(items[0])
	s.Require().NoError(err)
	s.Require().True(resolved.Equal(s.answer))
	text, err := s.textFn.DecodeSingleReturn[string](items[1])
	s.Require().NoError(err)
	s.Require().Equal("value:avatar", text)
	httpErr, ok := errors.AsType[*HTTPError](MulticallItemError(items[2]))
	s.Require().True(ok)
	s.Require().Equal(uint16(404), httpErr.Status)
	s.Require().ErrorIs(MulticallItemError(items[3]), ErrUnknown)
	s.Require().ErrorIs(MulticallItemError(items[4]), ErrUnsupportedResolverProfile)
	s.gatewayMu.Lock()
	hits := slices.Clone(s.gatewayHits)
	s.gatewayMu.Unlock()
	slices.Sort(hits)
	s.Require().Equal([]string{"GET 0x3b3b57de", "GET 0x59d1d43c", "GET 0x59d1d43c"}, hits)

	s.T().Logf("UniversalResolver Test16MulticallRunsLookupsInOneBatch Result")
	s.T().Logf("\t5 profiles in 1 lookup: addr %s, avatar %q, %v, %v, %v", resolved, text, httpErr, MulticallItemError(items[3]), MulticallItemError(items[4]))
}

func (s *UniversalResolverSuite) Test17NormalizeWithAnENSIP15Contract() {
	upper, err := EncodeName("VITALIK.eth")
	s.Require().NoError(err)
	lower, err := EncodeName("vitalik.eth")
	s.Require().NoError(err)
	bad, err := EncodeName("bad!.eth")
	s.Require().NoError(err)

	changed, err := s.ur.Normalize(s.ctx, s.mockOpts, NewNormalizeRequest(s.contract, upper, s.ensip15))
	s.Require().NoError(err)
	s.Require().False(changed.WasNormalized)
	s.Require().Equal(lower, changed.NormalizedName)
	same, err := s.ur.Normalize(s.ctx, s.mockOpts, NewNormalizeRequest(s.contract, lower, s.ensip15))
	s.Require().NoError(err)
	s.Require().True(same.WasNormalized)
	s.Require().Equal(lower, same.NormalizedName)
	_, err = s.ur.Normalize(s.ctx, s.mockOpts, NewNormalizeRequest(s.contract, bad, s.ensip15))
	s.Require().ErrorIs(err, ErrCannotNormalize)

	s.T().Logf("UniversalResolver Test17NormalizeWithAnENSIP15Contract Result")
	s.T().Logf("\tVITALIK.eth -> 0x%x (was normalized: false); bad!.eth -> CannotNormalize", changed.NormalizedName)
}

func (s *UniversalResolverSuite) Test18ResolveWithNormalizationHandsBackTheAnswer() {
	upper, err := EncodeName("VITALIK.eth")
	s.Require().NoError(err)
	lower, err := EncodeName("vitalik.eth")
	s.Require().NoError(err)
	stale, err := eip137.EncodeAddr(eip137.Namehash("VITALIK.eth"))
	s.Require().NoError(err)

	_, err = s.ur.ResolveWithNormalization(s.ctx, s.mockOpts, NewResolveWithNormalizationRequest(s.contract, upper, stale, s.ensip15))
	changed, ok := errors.AsType[*NormalizationChangedNameError](err)
	s.Require().True(ok, "%v", err)
	s.Require().Equal(lower, changed.NormalizedName)
	resolved, err := eip137.DecodeAddr(changed.Result)
	s.Require().NoError(err)
	s.Require().Equal("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", resolved.String())
	result, err := s.ur.ResolveWithGatewaysAndNormalization(s.ctx, s.mockOpts, NewResolveWithGatewaysAndNormalizationRequest(s.contract, lower, stale, []string{LocalBatchGatewayURL}, s.ensip15))
	s.Require().NoError(err)
	again, err := eip137.DecodeAddr(result.Result)
	s.Require().NoError(err)
	s.Require().True(again.Equal(resolved))

	s.T().Logf("UniversalResolver Test18ResolveWithNormalizationHandsBackTheAnswer Result")
	s.T().Logf("\tVITALIK.eth reverts NormalizationChangedName carrying %s; vitalik.eth with a stale node resolves the same", resolved)
}

func (s *UniversalResolverSuite) Test19ReverseWithNormalization() {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")

	result, err := s.ur.ReverseWithNormalization(s.ctx, s.mockOpts, NewReverseWithNormalizationRequest(s.contract, vitalik.Bytes(), new(big.Int).SetUint64(CoinTypeETH), s.ensip15))
	s.Require().NoError(err)
	s.Require().Equal("vitalik.eth", result.Primary)
	gateways, err := s.ur.ReverseWithGatewaysAndNormalization(s.ctx, s.mockOpts, NewReverseWithGatewaysAndNormalizationRequest(s.contract, vitalik.Bytes(), new(big.Int).SetUint64(CoinTypeETH), []string{LocalBatchGatewayURL}, s.ensip15))
	s.Require().NoError(err)
	s.Require().Equal(result.Primary, gateways.Primary)

	s.T().Logf("UniversalResolver Test19ReverseWithNormalization Result")
	s.T().Logf("\treverse with normalization keeps %q", result.Primary)
}

func (s *UniversalResolverSuite) Test20ContractNamerDelegates() {
	namer, err := s.ur.ContractNamer(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")

	isNamer, err := s.ur.IsContractNamer(s.ctx, nil, NewIsContractNamerRequest(s.contract, vitalik))
	s.Require().NoError(err)
	s.Require().False(isNamer)

	s.T().Logf("UniversalResolver Test20ContractNamerDelegates Result")
	s.T().Logf("\tCONTRACT_NAMER %s says %s is not a contract namer", namer, vitalik)
}

func (s *UniversalResolverSuite) Test21ReverseRejectsAPrimaryNameThatDoesNotResolveBack() {
	registry := types.MustNewAddressFromHex("0x314159265dD8dbb310642f98f50C066173C1259b")

	result, err := s.ur.Reverse(s.ctx, nil, NewReverseRequest(s.contract, registry.Bytes(), new(big.Int).SetUint64(CoinTypeETH)))
	s.Require().NoError(err)
	s.Require().Empty(result.Primary)
	s.Require().True(result.Resolver.IsZero())
	s.Require().False(result.ReverseResolver.IsZero())

	s.T().Logf("UniversalResolver Test21ReverseRejectsAPrimaryNameThatDoesNotResolveBack Result")
	s.T().Logf("\treverse(%s, 60) = %q: its reverse record does not resolve back, reverse resolver %s", registry, result.Primary, result.ReverseResolver)
}

func (s *UniversalResolverSuite) Test22ReverseOnBaseSurfacesTheResolverError() {
	vitalik := types.MustNewAddressFromHex("0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045")
	coinType, err := EVMCoinType(8453)
	s.Require().NoError(err)

	_, err = s.ur.Reverse(s.ctx, nil, NewReverseRequest(s.contract, vitalik.Bytes(), coinType))
	s.Require().ErrorIs(err, ErrResolverError)
	reverted, ok := errors.AsType[*ResolverRevertError](err)
	s.Require().True(ok, "%v", err)
	s.Require().GreaterOrEqual(len(reverted.ErrorData), 4)

	s.T().Logf("UniversalResolver Test22ReverseOnBaseSurfacesTheResolverError Result")
	s.T().Logf("\treverse(%s, %s) = %v", vitalik, coinType, reverted)
}

func (s *UniversalResolverSuite) Test23ENSv1UniversalResolverIsNotENSv2() {
	v1 := types.MustNewAddressFromHex("0x804bf0d289c8353a0bafdaaf9069ab14c92b2099")

	isV2, err := s.ur.IsENSv2(s.ctx, nil, NewContractRequest(v1))
	s.Require().NoError(err)
	s.Require().False(isV2)
	v2, err := s.ur.IsENSv2(s.ctx, nil, NewContractRequest(s.contract))
	s.Require().NoError(err)
	s.Require().True(v2)

	s.T().Logf("UniversalResolver Test23ENSv1UniversalResolverIsNotENSv2 Result")
	s.T().Logf("\tisENSv2: v1 universal resolver %s false, %s true", v1, s.contract)
}
