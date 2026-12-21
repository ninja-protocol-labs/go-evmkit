package universalresolver

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ContractRequest names the UniversalResolver (or its proxy) a no-argument getter reads.
type ContractRequest struct {
	Contract *types.Address
}

func NewContractRequest(contract *types.Address) *ContractRequest {
	return &ContractRequest{
		Contract: contract,
	}
}

func (r *ContractRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NameRequest is findResolver(name) and requireResolver(name)'s input, where Name is DNS-encoded (see EncodeName).
type NameRequest struct {
	Contract *types.Address
	Name     []byte
}

func NewNameRequest(contract *types.Address, name []byte) *NameRequest {
	return &NameRequest{
		Contract: contract,
		Name:     name,
	}
}

func (r *NameRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ResolveRequest is resolve(name, data)'s input, where Data is resolver calldata or multicall(bytes[]).
type ResolveRequest struct {
	Contract *types.Address
	Name     []byte
	Data     []byte
}

func NewResolveRequest(contract *types.Address, name, data []byte) *ResolveRequest {
	return &ResolveRequest{
		Contract: contract,
		Name:     name,
		Data:     data,
	}
}

func (r *ResolveRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if len(r.Data) == 0 {
		return fmt.Errorf("%w: data is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ResolveWithGatewaysRequest is resolveWithGateways(name, data, gateways)'s input, where Gateways replace the batch gateway provider's list.
type ResolveWithGatewaysRequest struct {
	Contract *types.Address
	Name     []byte
	Data     []byte
	Gateways []string
}

func NewResolveWithGatewaysRequest(contract *types.Address, name, data []byte, gateways []string) *ResolveWithGatewaysRequest {
	return &ResolveWithGatewaysRequest{
		Contract: contract,
		Name:     name,
		Data:     data,
		Gateways: gateways,
	}
}

func (r *ResolveWithGatewaysRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if len(r.Data) == 0 {
		return fmt.Errorf("%w: data is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ResolveWithResolverRequest is resolveWithResolver(resolver, name, data, gateways)'s input, which skips the registry lookup.
type ResolveWithResolverRequest struct {
	Contract *types.Address
	Resolver *types.Address
	Name     []byte
	Data     []byte
	Gateways []string
}

func NewResolveWithResolverRequest(contract, resolver *types.Address, name, data []byte, gateways []string) *ResolveWithResolverRequest {
	return &ResolveWithResolverRequest{
		Contract: contract,
		Resolver: resolver,
		Name:     name,
		Data:     data,
		Gateways: gateways,
	}
}

func (r *ResolveWithResolverRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Resolver == nil {
		return fmt.Errorf("%w: resolver is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if len(r.Data) == 0 {
		return fmt.Errorf("%w: data is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// ResolveWithNormalizationRequest is resolveWithNormalization(name, data, ensip15)'s input, where the node in Data is rewritten to the normalized name's.
type ResolveWithNormalizationRequest struct {
	Contract *types.Address
	Name     []byte
	Data     []byte
	ENSIP15  *types.Address
}

func NewResolveWithNormalizationRequest(contract *types.Address, name, data []byte, ensip15 *types.Address) *ResolveWithNormalizationRequest {
	return &ResolveWithNormalizationRequest{
		Contract: contract,
		Name:     name,
		Data:     data,
		ENSIP15:  ensip15,
	}
}

func (r *ResolveWithNormalizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if len(r.Data) == 0 {
		return fmt.Errorf("%w: data is empty", bind.ErrInvalidRequest)
	}

	if r.ENSIP15 == nil {
		return fmt.Errorf("%w: ensip15 is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ResolveWithGatewaysAndNormalizationRequest is resolveWithGatewaysAndNormalization(name, data, gateways, ensip15)'s input.
type ResolveWithGatewaysAndNormalizationRequest struct {
	Contract *types.Address
	Name     []byte
	Data     []byte
	Gateways []string
	ENSIP15  *types.Address
}

func NewResolveWithGatewaysAndNormalizationRequest(contract *types.Address, name, data []byte, gateways []string, ensip15 *types.Address) *ResolveWithGatewaysAndNormalizationRequest {
	return &ResolveWithGatewaysAndNormalizationRequest{
		Contract: contract,
		Name:     name,
		Data:     data,
		Gateways: gateways,
		ENSIP15:  ensip15,
	}
}

func (r *ResolveWithGatewaysAndNormalizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if len(r.Data) == 0 {
		return fmt.Errorf("%w: data is empty", bind.ErrInvalidRequest)
	}

	if r.ENSIP15 == nil {
		return fmt.Errorf("%w: ensip15 is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReverseRequest is reverse(lookupAddress, coinType)'s input, where LookupAddress is the raw address bytes of CoinType's chain.
type ReverseRequest struct {
	Contract      *types.Address
	LookupAddress []byte
	CoinType      *big.Int
}

func NewReverseRequest(contract *types.Address, lookupAddress []byte, coinType *big.Int) *ReverseRequest {
	return &ReverseRequest{
		Contract:      contract,
		LookupAddress: lookupAddress,
		CoinType:      coinType,
	}
}

func (r *ReverseRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.LookupAddress) == 0 {
		return fmt.Errorf("%w: lookupAddress is empty", bind.ErrInvalidRequest)
	}

	if r.CoinType == nil {
		return fmt.Errorf("%w: coinType is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.CoinType, 256) {
		return fmt.Errorf("%w: coinType is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ReverseWithGatewaysRequest is reverseWithGateways(lookupAddress, coinType, gateways)'s input.
type ReverseWithGatewaysRequest struct {
	Contract      *types.Address
	LookupAddress []byte
	CoinType      *big.Int
	Gateways      []string
}

func NewReverseWithGatewaysRequest(contract *types.Address, lookupAddress []byte, coinType *big.Int, gateways []string) *ReverseWithGatewaysRequest {
	return &ReverseWithGatewaysRequest{
		Contract:      contract,
		LookupAddress: lookupAddress,
		CoinType:      coinType,
		Gateways:      gateways,
	}
}

func (r *ReverseWithGatewaysRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.LookupAddress) == 0 {
		return fmt.Errorf("%w: lookupAddress is empty", bind.ErrInvalidRequest)
	}

	if r.CoinType == nil {
		return fmt.Errorf("%w: coinType is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.CoinType, 256) {
		return fmt.Errorf("%w: coinType is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// ReverseWithNormalizationRequest is reverseWithNormalization(lookupAddress, coinType, ensip15)'s input.
type ReverseWithNormalizationRequest struct {
	Contract      *types.Address
	LookupAddress []byte
	CoinType      *big.Int
	ENSIP15       *types.Address
}

func NewReverseWithNormalizationRequest(contract *types.Address, lookupAddress []byte, coinType *big.Int, ensip15 *types.Address) *ReverseWithNormalizationRequest {
	return &ReverseWithNormalizationRequest{
		Contract:      contract,
		LookupAddress: lookupAddress,
		CoinType:      coinType,
		ENSIP15:       ensip15,
	}
}

func (r *ReverseWithNormalizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.LookupAddress) == 0 {
		return fmt.Errorf("%w: lookupAddress is empty", bind.ErrInvalidRequest)
	}

	if r.CoinType == nil {
		return fmt.Errorf("%w: coinType is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.CoinType, 256) {
		return fmt.Errorf("%w: coinType is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.ENSIP15 == nil {
		return fmt.Errorf("%w: ensip15 is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ReverseWithGatewaysAndNormalizationRequest is reverseWithGatewaysAndNormalization(lookupAddress, coinType, gateways, ensip15)'s input.
type ReverseWithGatewaysAndNormalizationRequest struct {
	Contract      *types.Address
	LookupAddress []byte
	CoinType      *big.Int
	Gateways      []string
	ENSIP15       *types.Address
}

func NewReverseWithGatewaysAndNormalizationRequest(contract *types.Address, lookupAddress []byte, coinType *big.Int, gateways []string, ensip15 *types.Address) *ReverseWithGatewaysAndNormalizationRequest {
	return &ReverseWithGatewaysAndNormalizationRequest{
		Contract:      contract,
		LookupAddress: lookupAddress,
		CoinType:      coinType,
		Gateways:      gateways,
		ENSIP15:       ensip15,
	}
}

func (r *ReverseWithGatewaysAndNormalizationRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.LookupAddress) == 0 {
		return fmt.Errorf("%w: lookupAddress is empty", bind.ErrInvalidRequest)
	}

	if r.CoinType == nil {
		return fmt.Errorf("%w: coinType is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.CoinType, 256) {
		return fmt.Errorf("%w: coinType is out of uint256 range", bind.ErrInvalidRequest)
	}

	if r.ENSIP15 == nil {
		return fmt.Errorf("%w: ensip15 is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// NormalizeRequest is normalize(name, ensip15)'s input.
type NormalizeRequest struct {
	Contract *types.Address
	Name     []byte
	ENSIP15  *types.Address
}

func NewNormalizeRequest(contract *types.Address, name []byte, ensip15 *types.Address) *NormalizeRequest {
	return &NormalizeRequest{
		Contract: contract,
		Name:     name,
		ENSIP15:  ensip15,
	}
}

func (r *NormalizeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if r.ENSIP15 == nil {
		return fmt.Errorf("%w: ensip15 is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// IsContractNamerRequest is isContractNamer(namer)'s input.
type IsContractNamerRequest struct {
	Contract *types.Address
	Namer    *types.Address
}

func NewIsContractNamerRequest(contract, namer *types.Address) *IsContractNamerRequest {
	return &IsContractNamerRequest{
		Contract: contract,
		Namer:    namer,
	}
}

func (r *IsContractNamerRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Namer == nil {
		return fmt.Errorf("%w: namer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// FindResolverResult is findResolver's answer: the first resolver up the name, the name's node, and the offset of the label it was set on.
type FindResolverResult struct {
	Resolver       *types.Address
	Node           *types.Hash
	ResolverOffset *big.Int
}

func NewFindResolverResult(resolver *types.Address, node *types.Hash, resolverOffset *big.Int) *FindResolverResult {
	return &FindResolverResult{
		Resolver:       resolver,
		Node:           node,
		ResolverOffset: resolverOffset,
	}
}

// ResolverInfo is requireResolver's validated resolver, where Extended marks an ENSIP-10 resolve(bytes,bytes) resolver.
type ResolverInfo struct {
	Name     []byte
	Offset   *big.Int
	Node     *types.Hash
	Resolver *types.Address
	Extended bool
}

func NewResolverInfo(name []byte, offset *big.Int, node *types.Hash, resolver *types.Address, extended bool) *ResolverInfo {
	return &ResolverInfo{
		Name:     name,
		Offset:   offset,
		Node:     node,
		Resolver: resolver,
		Extended: extended,
	}
}

// ResolveResult is a resolve answer: the ABI-encoded profile result, the resolver used, and the CCIP Read lookups taken.
type ResolveResult struct {
	Result   []byte
	Resolver *types.Address
	Lookups  int
}

func NewResolveResult(result []byte, resolver *types.Address, lookups int) *ResolveResult {
	return &ResolveResult{
		Result:   result,
		Resolver: resolver,
		Lookups:  lookups,
	}
}

// ReverseResult is a verified primary name ("" if unset), its forward resolver, the reverse resolver, and the lookups taken.
type ReverseResult struct {
	Primary         string
	Resolver        *types.Address
	ReverseResolver *types.Address
	Lookups         int
}

func NewReverseResult(primary string, resolver, reverseResolver *types.Address, lookups int) *ReverseResult {
	return &ReverseResult{
		Primary:         primary,
		Resolver:        resolver,
		ReverseResolver: reverseResolver,
		Lookups:         lookups,
	}
}

// NormalizeResult is normalize's answer: whether the name was already normalized, and the normalized DNS-encoded name.
type NormalizeResult struct {
	WasNormalized  bool
	NormalizedName []byte
}

func NewNormalizeResult(wasNormalized bool, normalizedName []byte) *NormalizeResult {
	return &NormalizeResult{
		WasNormalized:  wasNormalized,
		NormalizedName: normalizedName,
	}
}

// UnsupportedResolverProfileError is UnsupportedResolverProfile(selector): the resolver does not answer that profile.
type UnsupportedResolverProfileError struct {
	Selector [4]byte
}

func NewUnsupportedResolverProfileError(selector [4]byte) *UnsupportedResolverProfileError {
	return &UnsupportedResolverProfileError{
		Selector: selector,
	}
}

// Error formats the revert with its decoded arguments.
func (e *UnsupportedResolverProfileError) Error() string {
	return fmt.Sprintf("%s: 0x%x", ErrUnsupportedResolverProfile, e.Selector)
}

// Unwrap returns ErrUnsupportedResolverProfile, so errors.Is matches it.
func (e *UnsupportedResolverProfileError) Unwrap() error {
	return ErrUnsupportedResolverProfile
}

// ResolverRevertError is ResolverError(errorData): the resolver itself reverted with ErrorData.
type ResolverRevertError struct {
	ErrorData []byte
}

func NewResolverRevertError(errorData []byte) *ResolverRevertError {
	return &ResolverRevertError{
		ErrorData: errorData,
	}
}

// Error formats the revert with its decoded arguments.
func (e *ResolverRevertError) Error() string {
	return fmt.Sprintf("%s: 0x%x", ErrResolverError, e.ErrorData)
}

// Unwrap returns ErrResolverError, so errors.Is matches it.
func (e *ResolverRevertError) Unwrap() error {
	return ErrResolverError
}

// ResolutionError is ResolutionError(registry, errorData): Registry reverted with ErrorData while the name was walked.
type ResolutionError struct {
	Registry  *types.Address
	ErrorData []byte
}

func NewResolutionError(registry *types.Address, errorData []byte) *ResolutionError {
	return &ResolutionError{
		Registry:  registry,
		ErrorData: errorData,
	}
}

// Error formats the revert with its decoded arguments.
func (e *ResolutionError) Error() string {
	return fmt.Sprintf("%s: %s: 0x%x", ErrResolutionError, e.Registry, e.ErrorData)
}

// Unwrap returns ErrResolutionError, so errors.Is matches it.
func (e *ResolutionError) Unwrap() error {
	return ErrResolutionError
}

// ReverseAddressMismatchError is ReverseAddressMismatch(primary, primaryAddress): the claimed primary name resolves elsewhere.
type ReverseAddressMismatchError struct {
	Primary        string
	PrimaryAddress []byte
}

func NewReverseAddressMismatchError(primary string, primaryAddress []byte) *ReverseAddressMismatchError {
	return &ReverseAddressMismatchError{
		Primary:        primary,
		PrimaryAddress: primaryAddress,
	}
}

// Error formats the revert with its decoded arguments.
func (e *ReverseAddressMismatchError) Error() string {
	return fmt.Sprintf("%s: %q resolves to 0x%x", ErrReverseAddressMismatch, e.Primary, e.PrimaryAddress)
}

// Unwrap returns ErrReverseAddressMismatch, so errors.Is matches it.
func (e *ReverseAddressMismatchError) Unwrap() error {
	return ErrReverseAddressMismatch
}

// HTTPError is HttpError(status, message): a gateway behind the batch gateway answered with an HTTP error.
type HTTPError struct {
	Status  uint16
	Message string
}

func NewHTTPError(status uint16, message string) *HTTPError {
	return &HTTPError{
		Status:  status,
		Message: message,
	}
}

// Error formats the revert with its decoded arguments.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s: %d %s", ErrHTTPError, e.Status, e.Message)
}

// Unwrap returns ErrHTTPError, so errors.Is matches it.
func (e *HTTPError) Unwrap() error {
	return ErrHTTPError
}

// NormalizationChangedNameError is NormalizationChangedName: the input was not normalized, but Result already answers NormalizedName.
type NormalizationChangedNameError struct {
	NormalizedName []byte
	Result         []byte
	Resolver       *types.Address
}

func NewNormalizationChangedNameError(normalizedName, result []byte, resolver *types.Address) *NormalizationChangedNameError {
	return &NormalizationChangedNameError{
		NormalizedName: normalizedName,
		Result:         result,
		Resolver:       resolver,
	}
}

// Error formats the revert with its decoded arguments.
func (e *NormalizationChangedNameError) Error() string {
	return fmt.Sprintf("%s: resolved 0x%x via %s", ErrNormalizationChangedName, e.NormalizedName, e.Resolver)
}

// Unwrap returns ErrNormalizationChangedName, so errors.Is matches it.
func (e *NormalizationChangedNameError) Unwrap() error {
	return ErrNormalizationChangedName
}
