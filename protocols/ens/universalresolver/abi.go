package universalresolver

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// Interface ids the deployed UniversalResolverV2 reports through supportsInterface, not ENSIP-23's stale 0xcd191b34.
var (
	IUniversalResolverID                   = [4]byte{0x6c, 0xd2, 0xd0, 0x9b}
	IUniversalResolverExtendedID           = [4]byte{0x9e, 0x2a, 0xf8, 0x3e}
	INormalizedUniversalResolverID         = [4]byte{0xfe, 0x0b, 0xad, 0xd6}
	INormalizedUniversalResolverExtendedID = [4]byte{0x17, 0xcd, 0x12, 0xd9}
	IContractNamerID                       = [4]byte{0x6f, 0x3f, 0xf7, 0x26}
)

// ENSIP-19 coin types: 60 is Ethereum mainnet, 0x80000000 the default EVM primary name.
const (
	CoinTypeETH     uint64 = 60
	CoinTypeDefault uint64 = 1 << 31
)

var (
	resolverInfoT  = abi.Tuple(abi.Bytes, abi.Uint256, abi.Bytes32, abi.Address, abi.Bool)
	batchRequestT  = abi.Tuple(abi.Address, abi.Slice(abi.String), abi.Bytes)
	resolveOutputs = abi.NewTypes(abi.Bytes, abi.Address)
	reverseOutputs = abi.NewTypes(abi.String, abi.Address, abi.Address)

	findResolverFn                        = abi.NewFunction("findResolver", abi.NewTypes(abi.Bytes), abi.NewTypes(abi.Address, abi.Bytes32, abi.Uint256))
	requireResolverFn                     = abi.NewFunction("requireResolver", abi.NewTypes(abi.Bytes), abi.NewTypes(resolverInfoT))
	resolveFn                             = abi.NewFunction("resolve", abi.NewTypes(abi.Bytes, abi.Bytes), resolveOutputs)
	resolveWithGatewaysFn                 = abi.NewFunction("resolveWithGateways", abi.NewTypes(abi.Bytes, abi.Bytes, abi.Slice(abi.String)), resolveOutputs)
	resolveWithResolverFn                 = abi.NewFunction("resolveWithResolver", abi.NewTypes(abi.Address, abi.Bytes, abi.Bytes, abi.Slice(abi.String)), abi.NewTypes(abi.Bytes))
	resolveWithNormalizationFn            = abi.NewFunction("resolveWithNormalization", abi.NewTypes(abi.Bytes, abi.Bytes, abi.Address), resolveOutputs)
	resolveWithGatewaysAndNormalizationFn = abi.NewFunction("resolveWithGatewaysAndNormalization", abi.NewTypes(abi.Bytes, abi.Bytes, abi.Slice(abi.String), abi.Address), resolveOutputs)
	reverseFn                             = abi.NewFunction("reverse", abi.NewTypes(abi.Bytes, abi.Uint256), reverseOutputs)
	reverseWithGatewaysFn                 = abi.NewFunction("reverseWithGateways", abi.NewTypes(abi.Bytes, abi.Uint256, abi.Slice(abi.String)), reverseOutputs)
	reverseWithNormalizationFn            = abi.NewFunction("reverseWithNormalization", abi.NewTypes(abi.Bytes, abi.Uint256, abi.Address), reverseOutputs)
	reverseWithGatewaysAndNormalizationFn = abi.NewFunction("reverseWithGatewaysAndNormalization", abi.NewTypes(abi.Bytes, abi.Uint256, abi.Slice(abi.String), abi.Address), reverseOutputs)
	normalizeFn                           = abi.NewFunction("normalize", abi.NewTypes(abi.Bytes, abi.Address), abi.NewTypes(abi.Bool, abi.Bytes))
	isENSv2Fn                             = abi.NewFunction("isENSv2", nil, abi.NewTypes(abi.Bool))
	batchGatewayProviderFn                = abi.NewFunction("batchGatewayProvider", nil, abi.NewTypes(abi.Address))
	rootRegistryFn                        = abi.NewFunction("ROOT_REGISTRY", nil, abi.NewTypes(abi.Address))
	contractNamerFn                       = abi.NewFunction("CONTRACT_NAMER", nil, abi.NewTypes(abi.Address))
	isContractNamerFn                     = abi.NewFunction("isContractNamer", abi.NewTypes(abi.Address), abi.NewTypes(abi.Bool))
	implementationFn                      = abi.NewFunction("implementation", nil, abi.NewTypes(abi.Address))
	adminFn                               = abi.NewFunction("admin", nil, abi.NewTypes(abi.Address))
	multicallFn                           = abi.NewFunction("multicall", abi.NewTypes(abi.Slice(abi.Bytes)), abi.NewTypes(abi.Slice(abi.Bytes)))
	queryFn                               = abi.NewFunction("query", abi.NewTypes(abi.Slice(batchRequestT)), abi.NewTypes(abi.Slice(abi.Bool), abi.Slice(abi.Bytes)))

	errResolverNotFound           = abi.NewError("ResolverNotFound", abi.NewTypes(abi.Bytes))
	errResolverNotContract        = abi.NewError("ResolverNotContract", abi.NewTypes(abi.Bytes, abi.Address))
	errUnsupportedResolverProfile = abi.NewError("UnsupportedResolverProfile", abi.NewTypes(abi.Bytes4))
	errResolverError              = abi.NewError("ResolverError", abi.NewTypes(abi.Bytes))
	errReverseAddressMismatch     = abi.NewError("ReverseAddressMismatch", abi.NewTypes(abi.String, abi.Bytes))
	errHTTPError                  = abi.NewError("HttpError", abi.NewTypes(abi.Uint16, abi.String))
	errPrimaryNameNotNormalized   = abi.NewError("PrimaryNameNotNormalized", abi.NewTypes(abi.String))
	errNormalizationChangedName   = abi.NewError("NormalizationChangedName", abi.NewTypes(abi.Bytes, abi.Bytes, abi.Address))
	errCannotNormalize            = abi.NewError("CannotNormalize", abi.NewTypes(abi.String))
	errDNSDecodingFailed          = abi.NewError("DNSDecodingFailed", abi.NewTypes(abi.Bytes))
	errDNSEncodingFailed          = abi.NewError("DNSEncodingFailed", abi.NewTypes(abi.String))
	errLabelIsEmpty               = abi.NewError("LabelIsEmpty", nil)
	errLabelIsTooLong             = abi.NewError("LabelIsTooLong", abi.NewTypes(abi.String))
	errEmptyAddress               = abi.NewError("EmptyAddress", nil)
	errResolutionError            = abi.NewError("ResolutionError", abi.NewTypes(abi.Address, abi.Bytes))
	errInvalidOffchainLookup      = abi.NewError("InvalidOffchainLookup", nil)
	errReason                     = abi.NewError("Error", abi.NewTypes(abi.String))
)

var (
	ErrResolverNotFound           = errors.New("resolver not found")
	ErrResolverNotContract        = errors.New("resolver is not a contract")
	ErrUnsupportedResolverProfile = errors.New("unsupported resolver profile")
	ErrResolverError              = errors.New("resolver reverted")
	ErrReverseAddressMismatch     = errors.New("reverse address mismatch")
	ErrHTTPError                  = errors.New("gateway http error")
	ErrPrimaryNameNotNormalized   = errors.New("primary name not normalized")
	ErrNormalizationChangedName   = errors.New("normalization changed name")
	ErrCannotNormalize            = errors.New("cannot normalize")
	ErrDNSDecodingFailed          = errors.New("dns decoding failed")
	ErrDNSEncodingFailed          = errors.New("dns encoding failed")
	ErrLabelIsEmpty               = errors.New("label is empty")
	ErrLabelIsTooLong             = errors.New("label is too long")
	ErrEmptyAddress               = errors.New("empty address")
	ErrResolutionError            = errors.New("registry reverted")
	ErrInvalidOffchainLookup      = errors.New("invalid offchain lookup")
	ErrUnknown                    = errors.New("unknown revert")
)

// EncodeName DNS-encodes an ENS name like NameCoder.encode: "" is the root, and every label must be 1-255 bytes.
func EncodeName(name string) ([]byte, error) {
	if name == "" {
		return []byte{0}, nil
	}
	labels := strings.Split(name, ".")
	encoded := make([]byte, 0, len(name)+2)
	for _, label := range labels {
		if len(label) == 0 || len(label) > 255 {
			return nil, fmt.Errorf("universalresolver: encodeName: %w: %q", ErrDNSEncodingFailed, name)
		}
		encoded = append(append(encoded, byte(len(label))), label...)
	}
	return append(encoded, 0), nil
}

// DecodeName turns a DNS-encoded name back into an ENS name like NameCoder.decode, rejecting labels that contain ".".
func DecodeName(dns []byte) (string, error) {
	var labels []string
	for offset := 0; ; {
		if offset >= len(dns) {
			return "", fmt.Errorf("universalresolver: decodeName: %w: 0x%x", ErrDNSDecodingFailed, dns)
		}
		size := int(dns[offset])
		next := offset + 1 + size
		if size == 0 {
			if next != len(dns) {
				return "", fmt.Errorf("universalresolver: decodeName: %w: 0x%x", ErrDNSDecodingFailed, dns)
			}
			return strings.Join(labels, "."), nil
		}
		if next >= len(dns) || strings.Contains(string(dns[offset+1:next]), ".") {
			return "", fmt.Errorf("universalresolver: decodeName: %w: 0x%x", ErrDNSDecodingFailed, dns)
		}
		labels = append(labels, string(dns[offset+1:next]))
		offset = next
	}
}

// EVMCoinType returns the ENSIP-11 coin type of an EVM chain: 60 for chain 1, else 0x80000000 | chainID.
func EVMCoinType(chainID uint64) (*big.Int, error) {
	if chainID == 1 {
		return new(big.Int).SetUint64(CoinTypeETH), nil
	}
	if chainID >= CoinTypeDefault {
		return nil, fmt.Errorf("universalresolver: evmCoinType: chain id %d does not fit in 31 bits", chainID)
	}
	return new(big.Int).SetUint64(CoinTypeDefault | chainID), nil
}

// EncodeMulticall returns multicall(calls), the data that makes resolve answer several profiles at once.
func EncodeMulticall(calls [][]byte) ([]byte, error) {
	items := make([]any, len(calls))
	for i, call := range calls {
		items[i] = call
	}
	calldata, err := multicallFn.EncodeCall(items)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeMulticall: %w", err)
	}
	return calldata, nil
}

// DecodeMulticall splits a multicall resolve result into one item per call, each to be checked with MulticallItemError.
func DecodeMulticall(result []byte) ([][]byte, error) {
	vals, err := abi.Unpack(abi.NewTypes(abi.Slice(abi.Bytes)), result)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeMulticall: %w", err)
	}
	raw, ok := vals[0].([]any)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeMulticall: unexpected decoded type for results: %T", vals[0])
	}
	items := make([][]byte, len(raw))
	for i, item := range raw {
		if items[i], ok = item.([]byte); !ok {
			return nil, fmt.Errorf("universalresolver: decodeMulticall: unexpected decoded type for results[%d]: %T", i, item)
		}
	}
	return items, nil
}

// MulticallItemError returns nil for an answer, ErrUnsupportedResolverProfile for an empty item, else the item's decoded revert.
func MulticallItemError(item []byte) error {
	if len(item) == 0 {
		return ErrUnsupportedResolverProfile
	}
	if len(item)%32 == 0 {
		return nil
	}
	return DecodeError(item)
}

// EncodeFindResolver returns the calldata for findResolver(name).
func EncodeFindResolver(name []byte) ([]byte, error) {
	calldata, err := findResolverFn.EncodeCall(name)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeFindResolver: %w", err)
	}
	return calldata, nil
}

// DecodeFindResolver decodes findResolver's (resolver, node, resolverOffset).
func DecodeFindResolver(data []byte) (*FindResolverResult, error) {
	vals, err := findResolverFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeFindResolver: %w", err)
	}
	resolver, ok := vals[0].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeFindResolver: unexpected decoded type for resolver: %T", vals[0])
	}
	node, ok := vals[1].([]byte)
	if !ok || len(node) != types.HashLength {
		return nil, fmt.Errorf("universalresolver: decodeFindResolver: unexpected decoded type for node: %T", vals[1])
	}
	offset, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeFindResolver: unexpected decoded type for resolverOffset: %T", vals[2])
	}
	return NewFindResolverResult(resolver, types.NewHashFromBytes(node), offset), nil
}

// EncodeRequireResolver returns the calldata for requireResolver(name).
func EncodeRequireResolver(name []byte) ([]byte, error) {
	calldata, err := requireResolverFn.EncodeCall(name)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeRequireResolver: %w", err)
	}
	return calldata, nil
}

// DecodeRequireResolver decodes requireResolver's ResolverInfo.
func DecodeRequireResolver(data []byte) (*ResolverInfo, error) {
	vals, err := requireResolverFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: %w", err)
	}
	fields, ok := vals[0].([]any)
	if !ok || len(fields) != 5 {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: unexpected decoded type for info: %T", vals[0])
	}
	name, ok := fields[0].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: unexpected decoded type for name: %T", fields[0])
	}
	offset, ok := fields[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: unexpected decoded type for offset: %T", fields[1])
	}
	node, ok := fields[2].([]byte)
	if !ok || len(node) != types.HashLength {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: unexpected decoded type for node: %T", fields[2])
	}
	resolver, ok := fields[3].(*types.Address)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: unexpected decoded type for resolver: %T", fields[3])
	}
	extended, ok := fields[4].(bool)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeRequireResolver: unexpected decoded type for extended: %T", fields[4])
	}
	return NewResolverInfo(name, offset, types.NewHashFromBytes(node), resolver, extended), nil
}

// EncodeResolve returns the calldata for resolve(name, data).
func EncodeResolve(name, data []byte) ([]byte, error) {
	calldata, err := resolveFn.EncodeCall(name, data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeResolve: %w", err)
	}
	return calldata, nil
}

// EncodeResolveWithGateways returns the calldata for resolveWithGateways(name, data, gateways).
func EncodeResolveWithGateways(name, data []byte, gateways []string) ([]byte, error) {
	urls := make([]any, len(gateways))
	for i, gateway := range gateways {
		urls[i] = gateway
	}
	calldata, err := resolveWithGatewaysFn.EncodeCall(name, data, urls)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeResolveWithGateways: %w", err)
	}
	return calldata, nil
}

// EncodeResolveWithResolver returns the calldata for resolveWithResolver(resolver, name, data, gateways).
func EncodeResolveWithResolver(resolver *types.Address, name, data []byte, gateways []string) ([]byte, error) {
	urls := make([]any, len(gateways))
	for i, gateway := range gateways {
		urls[i] = gateway
	}
	calldata, err := resolveWithResolverFn.EncodeCall(resolver, name, data, urls)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeResolveWithResolver: %w", err)
	}
	return calldata, nil
}

// EncodeResolveWithNormalization returns the calldata for resolveWithNormalization(name, data, ensip15).
func EncodeResolveWithNormalization(name, data []byte, ensip15 *types.Address) ([]byte, error) {
	calldata, err := resolveWithNormalizationFn.EncodeCall(name, data, ensip15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeResolveWithNormalization: %w", err)
	}
	return calldata, nil
}

// EncodeResolveWithGatewaysAndNormalization returns the calldata for resolveWithGatewaysAndNormalization(name, data, gateways, ensip15).
func EncodeResolveWithGatewaysAndNormalization(name, data []byte, gateways []string, ensip15 *types.Address) ([]byte, error) {
	urls := make([]any, len(gateways))
	for i, gateway := range gateways {
		urls[i] = gateway
	}
	calldata, err := resolveWithGatewaysAndNormalizationFn.EncodeCall(name, data, urls, ensip15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeResolveWithGatewaysAndNormalization: %w", err)
	}
	return calldata, nil
}

// DecodeResolve decodes the (result, resolver) every resolve variant except resolveWithResolver returns.
func DecodeResolve(data []byte) ([]byte, *types.Address, error) {
	vals, err := abi.Unpack(resolveOutputs, data)
	if err != nil {
		return nil, nil, fmt.Errorf("universalresolver: decodeResolve: %w", err)
	}
	result, ok := vals[0].([]byte)
	if !ok {
		return nil, nil, fmt.Errorf("universalresolver: decodeResolve: unexpected decoded type for result: %T", vals[0])
	}
	resolver, ok := vals[1].(*types.Address)
	if !ok {
		return nil, nil, fmt.Errorf("universalresolver: decodeResolve: unexpected decoded type for resolver: %T", vals[1])
	}
	return result, resolver, nil
}

// DecodeResolveWithResolver decodes resolveWithResolver's result bytes.
func DecodeResolveWithResolver(data []byte) ([]byte, error) {
	result, err := resolveWithResolverFn.DecodeSingleReturn[[]byte](data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeResolveWithResolver: %w", err)
	}
	return result, nil
}

// EncodeReverse returns the calldata for reverse(lookupAddress, coinType).
func EncodeReverse(lookupAddress []byte, coinType *big.Int) ([]byte, error) {
	calldata, err := reverseFn.EncodeCall(lookupAddress, coinType)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeReverse: %w", err)
	}
	return calldata, nil
}

// EncodeReverseWithGateways returns the calldata for reverseWithGateways(lookupAddress, coinType, gateways).
func EncodeReverseWithGateways(lookupAddress []byte, coinType *big.Int, gateways []string) ([]byte, error) {
	urls := make([]any, len(gateways))
	for i, gateway := range gateways {
		urls[i] = gateway
	}
	calldata, err := reverseWithGatewaysFn.EncodeCall(lookupAddress, coinType, urls)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeReverseWithGateways: %w", err)
	}
	return calldata, nil
}

// EncodeReverseWithNormalization returns the calldata for reverseWithNormalization(lookupAddress, coinType, ensip15).
func EncodeReverseWithNormalization(lookupAddress []byte, coinType *big.Int, ensip15 *types.Address) ([]byte, error) {
	calldata, err := reverseWithNormalizationFn.EncodeCall(lookupAddress, coinType, ensip15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeReverseWithNormalization: %w", err)
	}
	return calldata, nil
}

// EncodeReverseWithGatewaysAndNormalization returns the calldata for reverseWithGatewaysAndNormalization(lookupAddress, coinType, gateways, ensip15).
func EncodeReverseWithGatewaysAndNormalization(lookupAddress []byte, coinType *big.Int, gateways []string, ensip15 *types.Address) ([]byte, error) {
	urls := make([]any, len(gateways))
	for i, gateway := range gateways {
		urls[i] = gateway
	}
	calldata, err := reverseWithGatewaysAndNormalizationFn.EncodeCall(lookupAddress, coinType, urls, ensip15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeReverseWithGatewaysAndNormalization: %w", err)
	}
	return calldata, nil
}

// DecodeReverse decodes the (primary, resolver, reverseResolver) every reverse variant returns.
func DecodeReverse(data []byte) (string, *types.Address, *types.Address, error) {
	vals, err := abi.Unpack(reverseOutputs, data)
	if err != nil {
		return "", nil, nil, fmt.Errorf("universalresolver: decodeReverse: %w", err)
	}
	primary, ok := vals[0].(string)
	if !ok {
		return "", nil, nil, fmt.Errorf("universalresolver: decodeReverse: unexpected decoded type for primary: %T", vals[0])
	}
	resolver, ok := vals[1].(*types.Address)
	if !ok {
		return "", nil, nil, fmt.Errorf("universalresolver: decodeReverse: unexpected decoded type for resolver: %T", vals[1])
	}
	reverseResolver, ok := vals[2].(*types.Address)
	if !ok {
		return "", nil, nil, fmt.Errorf("universalresolver: decodeReverse: unexpected decoded type for reverseResolver: %T", vals[2])
	}
	return primary, resolver, reverseResolver, nil
}

// EncodeNormalize returns the calldata for normalize(name, ensip15).
func EncodeNormalize(name []byte, ensip15 *types.Address) ([]byte, error) {
	calldata, err := normalizeFn.EncodeCall(name, ensip15)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeNormalize: %w", err)
	}
	return calldata, nil
}

// DecodeNormalize decodes normalize's (wasNormalized, normalizedName).
func DecodeNormalize(data []byte) (*NormalizeResult, error) {
	vals, err := normalizeFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeNormalize: %w", err)
	}
	wasNormalized, ok := vals[0].(bool)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeNormalize: unexpected decoded type for wasNormalized: %T", vals[0])
	}
	normalizedName, ok := vals[1].([]byte)
	if !ok {
		return nil, fmt.Errorf("universalresolver: decodeNormalize: unexpected decoded type for normalizedName: %T", vals[1])
	}
	return NewNormalizeResult(wasNormalized, normalizedName), nil
}

// EncodeIsENSv2 returns the calldata for isENSv2().
func EncodeIsENSv2() []byte {
	return isENSv2Fn.SelectorBytes()
}

// DecodeIsENSv2 decodes isENSv2's bool.
func DecodeIsENSv2(data []byte) (bool, error) {
	v, err := isENSv2Fn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("universalresolver: decodeIsENSv2: %w", err)
	}
	return v, nil
}

// EncodeBatchGatewayProvider returns the calldata for batchGatewayProvider().
func EncodeBatchGatewayProvider() []byte {
	return batchGatewayProviderFn.SelectorBytes()
}

// EncodeRootRegistry returns the calldata for ROOT_REGISTRY().
func EncodeRootRegistry() []byte {
	return rootRegistryFn.SelectorBytes()
}

// EncodeContractNamer returns the calldata for CONTRACT_NAMER().
func EncodeContractNamer() []byte {
	return contractNamerFn.SelectorBytes()
}

// EncodeImplementation returns the calldata for the proxy's implementation().
func EncodeImplementation() []byte {
	return implementationFn.SelectorBytes()
}

// EncodeAdmin returns the calldata for the proxy's admin().
func EncodeAdmin() []byte {
	return adminFn.SelectorBytes()
}

// DecodeAddress decodes the single address batchGatewayProvider, ROOT_REGISTRY, CONTRACT_NAMER, implementation and admin return.
func DecodeAddress(data []byte) (*types.Address, error) {
	v, err := implementationFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: decodeAddress: %w", err)
	}
	return v, nil
}

// EncodeIsContractNamer returns the calldata for isContractNamer(namer).
func EncodeIsContractNamer(namer *types.Address) ([]byte, error) {
	calldata, err := isContractNamerFn.EncodeCall(namer)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeIsContractNamer: %w", err)
	}
	return calldata, nil
}

// DecodeIsContractNamer decodes isContractNamer's bool.
func DecodeIsContractNamer(data []byte) (bool, error) {
	v, err := isContractNamerFn.DecodeSingleReturn[bool](data)
	if err != nil {
		return false, fmt.Errorf("universalresolver: decodeIsContractNamer: %w", err)
	}
	return v, nil
}

// EncodeHTTPError returns HttpError(status, message) revert data, how a batch gateway reports an HTTP failure.
func EncodeHTTPError(status uint16, message string) ([]byte, error) {
	args, err := abi.Pack(errHTTPError.Inputs, status, message)
	if err != nil {
		return nil, fmt.Errorf("universalresolver: encodeHTTPError: %w", err)
	}
	selector := errHTTPError.Selector()
	return append(selector[:], args...), nil
}

// DecodeError maps UniversalResolver revert data to its sentinel or typed error, and Error(string) and Panic keep their reason.
func DecodeError(data []byte) error {
	if len(data) < 4 {
		return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
	}

	var sel abi.Selector
	copy(sel[:], data[:4])

	switch sel {
	case errResolverNotFound.Selector():
		return ErrResolverNotFound
	case errResolverNotContract.Selector():
		return ErrResolverNotContract
	case errPrimaryNameNotNormalized.Selector():
		return ErrPrimaryNameNotNormalized
	case errCannotNormalize.Selector():
		return ErrCannotNormalize
	case errDNSDecodingFailed.Selector():
		return ErrDNSDecodingFailed
	case errDNSEncodingFailed.Selector():
		return ErrDNSEncodingFailed
	case errLabelIsEmpty.Selector():
		return ErrLabelIsEmpty
	case errLabelIsTooLong.Selector():
		return ErrLabelIsTooLong
	case errEmptyAddress.Selector():
		return ErrEmptyAddress
	case errInvalidOffchainLookup.Selector():
		return ErrInvalidOffchainLookup
	case errResolutionError.Selector():
		vals, err := errResolutionError.Decode(data)
		if err != nil {
			return ErrResolutionError
		}
		registry, ok := vals[0].(*types.Address)
		if !ok {
			return ErrResolutionError
		}
		errorData, ok := vals[1].([]byte)
		if !ok {
			return ErrResolutionError
		}
		return NewResolutionError(registry, errorData)
	case errUnsupportedResolverProfile.Selector():
		vals, err := errUnsupportedResolverProfile.Decode(data)
		if err != nil {
			return ErrUnsupportedResolverProfile
		}
		selector, ok := vals[0].([]byte)
		if !ok || len(selector) != 4 {
			return ErrUnsupportedResolverProfile
		}
		return NewUnsupportedResolverProfileError([4]byte(selector))
	case errResolverError.Selector():
		vals, err := errResolverError.Decode(data)
		if err != nil {
			return ErrResolverError
		}
		errorData, ok := vals[0].([]byte)
		if !ok {
			return ErrResolverError
		}
		return NewResolverRevertError(errorData)
	case errReverseAddressMismatch.Selector():
		vals, err := errReverseAddressMismatch.Decode(data)
		if err != nil {
			return ErrReverseAddressMismatch
		}
		primary, ok := vals[0].(string)
		if !ok {
			return ErrReverseAddressMismatch
		}
		primaryAddress, ok := vals[1].([]byte)
		if !ok {
			return ErrReverseAddressMismatch
		}
		return NewReverseAddressMismatchError(primary, primaryAddress)
	case errHTTPError.Selector():
		vals, err := errHTTPError.Decode(data)
		if err != nil {
			return ErrHTTPError
		}
		status, ok := vals[0].(uint16)
		if !ok {
			return ErrHTTPError
		}
		message, ok := vals[1].(string)
		if !ok {
			return ErrHTTPError
		}
		return NewHTTPError(status, message)
	case errNormalizationChangedName.Selector():
		vals, err := errNormalizationChangedName.Decode(data)
		if err != nil {
			return ErrNormalizationChangedName
		}
		normalizedName, ok := vals[0].([]byte)
		if !ok {
			return ErrNormalizationChangedName
		}
		result, ok := vals[1].([]byte)
		if !ok {
			return ErrNormalizationChangedName
		}
		resolver, ok := vals[2].(*types.Address)
		if !ok {
			return ErrNormalizationChangedName
		}
		return NewNormalizationChangedNameError(normalizedName, result, resolver)
	}

	if reason, err := abi.DecodeRevert(data); err == nil {
		return fmt.Errorf("%w: %s", ErrUnknown, reason)
	}
	return fmt.Errorf("%w: 0x%x", ErrUnknown, data)
}

// MapRevertError maps a UniversalResolver revert in err to DecodeError's result, keeping err in the chain.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || len(rpcErr.Data) == 0 {
		return err
	}

	var hexData string
	if jsonErr := json.Unmarshal(rpcErr.Data, &hexData); jsonErr != nil {
		return err
	}

	data, decErr := encoding.Hex.Decode(hexData)
	if decErr != nil || len(data) < 4 {
		return err
	}
	return fmt.Errorf("%w: %w", DecodeError(data), err)
}
