package permissionedresolver

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/standards/erc165"
)

// ContractRequest targets a view without arguments on Contract.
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

// NameRequest is the input of the addr, name and contenthash profiles of DNS-encoded Name on Contract.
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

// CoinRequest is the input of the addr(coinType) and hasAddr profiles of DNS-encoded Name on Contract.
type CoinRequest struct {
	Contract *types.Address
	Name     []byte
	CoinType uint64
}

func NewCoinRequest(contract *types.Address, name []byte, coinType uint64) *CoinRequest {
	return &CoinRequest{
		Contract: contract,
		Name:     name,
		CoinType: coinType,
	}
}

func (r *CoinRequest) Validate() error {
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

// KeyRequest is the input of the text and data profiles of DNS-encoded Name on Contract.
type KeyRequest struct {
	Contract *types.Address
	Name     []byte
	Key      string
}

func NewKeyRequest(contract *types.Address, name []byte, key string) *KeyRequest {
	return &KeyRequest{
		Contract: contract,
		Name:     name,
		Key:      key,
	}
}

func (r *KeyRequest) Validate() error {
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

// ContentTypesRequest is the input of the ABI profile of DNS-encoded Name on Contract, where ContentTypes is a bitmask.
type ContentTypesRequest struct {
	Contract     *types.Address
	Name         []byte
	ContentTypes uint64
}

func NewContentTypesRequest(contract *types.Address, name []byte, contentTypes uint64) *ContentTypesRequest {
	return &ContentTypesRequest{
		Contract:     contract,
		Name:         name,
		ContentTypes: contentTypes,
	}
}

func (r *ContentTypesRequest) Validate() error {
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

// InterfaceRequest is the input of the interfaceImplementer profile of DNS-encoded Name on Contract.
type InterfaceRequest struct {
	Contract    *types.Address
	Name        []byte
	InterfaceID erc165.InterfaceID
}

func NewInterfaceRequest(contract *types.Address, name []byte, interfaceID erc165.InterfaceID) *InterfaceRequest {
	return &InterfaceRequest{
		Contract:    contract,
		Name:        name,
		InterfaceID: interfaceID,
	}
}

func (r *InterfaceRequest) Validate() error {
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

// ResolveRequest is the input of resolve(Name, Data) on Contract: Data is a profile call such as addr(node).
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

// ResolveMulticallRequest is the input of resolve(Name, multicall(Calls)) on Contract.
type ResolveMulticallRequest struct {
	Contract *types.Address
	Name     []byte
	Calls    [][]byte
}

func NewResolveMulticallRequest(contract *types.Address, name []byte, calls [][]byte) *ResolveMulticallRequest {
	return &ResolveMulticallRequest{
		Contract: contract,
		Name:     name,
		Calls:    calls,
	}
}

func (r *ResolveMulticallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if len(r.Calls) == 0 {
		return fmt.Errorf("%w: calls is empty", bind.ErrInvalidRequest)
	}
	for i, call := range r.Calls {
		if len(call) == 0 {
			return fmt.Errorf("%w: calls[%d] is empty", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// NodeRequest is the input of getRecordId on Contract.
type NodeRequest struct {
	Contract *types.Address
	Node     *types.Hash
}

func NewNodeRequest(contract *types.Address, node *types.Hash) *NodeRequest {
	return &NodeRequest{
		Contract: contract,
		Node:     node,
	}
}

func (r *NodeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetterRequest is the input of decodeSetter on Contract.
type SetterRequest struct {
	Contract *types.Address
	Setter   []byte
}

func NewSetterRequest(contract *types.Address, setter []byte) *SetterRequest {
	return &SetterRequest{
		Contract: contract,
		Setter:   setter,
	}
}

func (r *SetterRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Setter) == 0 {
		return fmt.Errorf("%w: setter is empty", bind.ErrInvalidRequest)
	}

	return nil
}

// NamerRequest is the input of isContractNamer on Contract.
type NamerRequest struct {
	Contract *types.Address
	Namer    *types.Address
}

func NewNamerRequest(contract, namer *types.Address) *NamerRequest {
	return &NamerRequest{
		Contract: contract,
		Namer:    namer,
	}
}

func (r *NamerRequest) Validate() error {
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

// FeatureRequest is the input of supportsFeature on Contract.
type FeatureRequest struct {
	Contract *types.Address
	Feature  [4]byte
}

func NewFeatureRequest(contract *types.Address, feature [4]byte) *FeatureRequest {
	return &FeatureRequest{
		Contract: contract,
		Feature:  feature,
	}
}

func (r *FeatureRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// UpgradeFromRequest is the input of canUpgradeFrom on Contract.
type UpgradeFromRequest struct {
	Contract *types.Address
	Previous *types.Address
}

func NewUpgradeFromRequest(contract, previous *types.Address) *UpgradeFromRequest {
	return &UpgradeFromRequest{
		Contract: contract,
		Previous: previous,
	}
}

func (r *UpgradeFromRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Previous == nil {
		return fmt.Errorf("%w: previous is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetABIRequest is the input of setABI on Contract, where ContentType must be a single bit.
type SetABIRequest struct {
	Contract    *types.Address
	Name        []byte
	ContentType uint64
	Data        []byte
}

func NewSetABIRequest(contract *types.Address, name []byte, contentType uint64, data []byte) *SetABIRequest {
	return &SetABIRequest{
		Contract:    contract,
		Name:        name,
		ContentType: contentType,
		Data:        data,
	}
}

func (r *SetABIRequest) Validate() error {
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

// SetAddressRequest is the input of setAddress on Contract, where EVM coin types take 20 bytes or none.
type SetAddressRequest struct {
	Contract *types.Address
	Name     []byte
	CoinType uint64
	Address  []byte
}

func NewSetAddressRequest(contract *types.Address, name []byte, coinType uint64, address []byte) *SetAddressRequest {
	return &SetAddressRequest{
		Contract: contract,
		Name:     name,
		CoinType: coinType,
		Address:  address,
	}
}

func (r *SetAddressRequest) Validate() error {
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

// SetContenthashRequest is the input of setContenthash on Contract.
type SetContenthashRequest struct {
	Contract *types.Address
	Name     []byte
	Hash     []byte
}

func NewSetContenthashRequest(contract *types.Address, name, hash []byte) *SetContenthashRequest {
	return &SetContenthashRequest{
		Contract: contract,
		Name:     name,
		Hash:     hash,
	}
}

func (r *SetContenthashRequest) Validate() error {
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

// SetDataRequest is the input of setData on Contract.
type SetDataRequest struct {
	Contract *types.Address
	Name     []byte
	Key      string
	Value    []byte
}

func NewSetDataRequest(contract *types.Address, name []byte, key string, value []byte) *SetDataRequest {
	return &SetDataRequest{
		Contract: contract,
		Name:     name,
		Key:      key,
		Value:    value,
	}
}

func (r *SetDataRequest) Validate() error {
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

// SetInterfaceRequest is the input of setInterface on Contract.
type SetInterfaceRequest struct {
	Contract    *types.Address
	Name        []byte
	InterfaceID erc165.InterfaceID
	Implementer *types.Address
}

func NewSetInterfaceRequest(contract *types.Address, name []byte, interfaceID erc165.InterfaceID, implementer *types.Address) *SetInterfaceRequest {
	return &SetInterfaceRequest{
		Contract:    contract,
		Name:        name,
		InterfaceID: interfaceID,
		Implementer: implementer,
	}
}

func (r *SetInterfaceRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if r.Implementer == nil {
		return fmt.Errorf("%w: implementer is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// SetNameRequest is the input of setName on Contract: PrimaryName is the reverse record.
type SetNameRequest struct {
	Contract    *types.Address
	Name        []byte
	PrimaryName string
}

func NewSetNameRequest(contract *types.Address, name []byte, primaryName string) *SetNameRequest {
	return &SetNameRequest{
		Contract:    contract,
		Name:        name,
		PrimaryName: primaryName,
	}
}

func (r *SetNameRequest) Validate() error {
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

// SetTextRequest is the input of setText on Contract.
type SetTextRequest struct {
	Contract *types.Address
	Name     []byte
	Key      string
	Value    string
}

func NewSetTextRequest(contract *types.Address, name []byte, key, value string) *SetTextRequest {
	return &SetTextRequest{
		Contract: contract,
		Name:     name,
		Key:      key,
		Value:    value,
	}
}

func (r *SetTextRequest) Validate() error {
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

// LinkToNodeRequest is the input of linkToNode on Contract: Name takes over Node's record.
type LinkToNodeRequest struct {
	Contract *types.Address
	Name     []byte
	Node     *types.Hash
}

func NewLinkToNodeRequest(contract *types.Address, name []byte, node *types.Hash) *LinkToNodeRequest {
	return &LinkToNodeRequest{
		Contract: contract,
		Name:     name,
		Node:     node,
	}
}

func (r *LinkToNodeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// LinkToRecordRequest is the input of linkToRecord on Contract, where RecordID 0 unlinks Name.
type LinkToRecordRequest struct {
	Contract *types.Address
	Name     []byte
	RecordID *big.Int
}

func NewLinkToRecordRequest(contract *types.Address, name []byte, recordID *big.Int) *LinkToRecordRequest {
	return &LinkToRecordRequest{
		Contract: contract,
		Name:     name,
		RecordID: recordID,
	}
}

func (r *LinkToRecordRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Name) == 0 {
		return fmt.Errorf("%w: name is empty", bind.ErrInvalidRequest)
	}

	if r.RecordID == nil {
		return fmt.Errorf("%w: record id is nil", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(r.RecordID, 256) {
		return fmt.Errorf("%w: record id is out of uint256 range", bind.ErrInvalidRequest)
	}

	return nil
}

// GrantSetterRolesRequest is the input of grantSetterRoles on Contract: Setter is setter calldata whose argument scopes the role.
type GrantSetterRolesRequest struct {
	Contract *types.Address
	Setter   []byte
	Account  *types.Address
}

func NewGrantSetterRolesRequest(contract *types.Address, setter []byte, account *types.Address) *GrantSetterRolesRequest {
	return &GrantSetterRolesRequest{
		Contract: contract,
		Setter:   setter,
		Account:  account,
	}
}

func (r *GrantSetterRolesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Setter) == 0 {
		return fmt.Errorf("%w: setter is empty", bind.ErrInvalidRequest)
	}

	if r.Account == nil {
		return fmt.Errorf("%w: account is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MulticallRequest is the input of multicall on Contract.
type MulticallRequest struct {
	Contract *types.Address
	Calls    [][]byte
}

func NewMulticallRequest(contract *types.Address, calls [][]byte) *MulticallRequest {
	return &MulticallRequest{
		Contract: contract,
		Calls:    calls,
	}
}

func (r *MulticallRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if len(r.Calls) == 0 {
		return fmt.Errorf("%w: calls is empty", bind.ErrInvalidRequest)
	}
	for i, call := range r.Calls {
		if len(call) == 0 {
			return fmt.Errorf("%w: calls[%d] is empty", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// MulticallWithNodeCheckRequest is the input of multicallWithNodeCheck on Contract, whose Node the resolver ignores.
type MulticallWithNodeCheckRequest struct {
	Contract *types.Address
	Node     *types.Hash
	Calls    [][]byte
}

func NewMulticallWithNodeCheckRequest(contract *types.Address, node *types.Hash, calls [][]byte) *MulticallWithNodeCheckRequest {
	return &MulticallWithNodeCheckRequest{
		Contract: contract,
		Node:     node,
		Calls:    calls,
	}
}

func (r *MulticallWithNodeCheckRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	if r.Node == nil {
		return fmt.Errorf("%w: node is nil", bind.ErrInvalidRequest)
	}

	if len(r.Calls) == 0 {
		return fmt.Errorf("%w: calls is empty", bind.ErrInvalidRequest)
	}
	for i, call := range r.Calls {
		if len(call) == 0 {
			return fmt.Errorf("%w: calls[%d] is empty", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// InitializeRequest is the input of initialize on Contract: root Grants, then Calls run without role checks.
type InitializeRequest struct {
	Contract *types.Address
	Grants   []Grant
	Calls    [][]byte
}

func NewInitializeRequest(contract *types.Address, grants []Grant, calls [][]byte) *InitializeRequest {
	return &InitializeRequest{
		Contract: contract,
		Grants:   grants,
		Calls:    calls,
	}
}

func (r *InitializeRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}
	for i, grant := range r.Grants {
		if grant.Account == nil {
			return fmt.Errorf("%w: grants[%d] account is nil", bind.ErrInvalidRequest, i)
		}
		if grant.RoleBitmap == nil {
			return fmt.Errorf("%w: grants[%d] role bitmap is nil", bind.ErrInvalidRequest, i)
		}
	}
	for i, call := range r.Calls {
		if len(call) == 0 {
			return fmt.Errorf("%w: calls[%d] is empty", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// Grant is an initialize grant: RoleBitmap on the root resource for Account.
type Grant struct {
	Account    *types.Address
	RoleBitmap *big.Int
}

func NewGrant(account *types.Address, roleBitmap *big.Int) *Grant {
	return &Grant{
		Account:    account,
		RoleBitmap: roleBitmap,
	}
}

// SetterRoles is decodeSetter's (arg, resource, roleBitmap): the argument, its EAC resource and the setter's role.
type SetterRoles struct {
	Arg        []byte
	Resource   *big.Int
	RoleBitmap *big.Int
}

func NewSetterRoles(arg []byte, resource, roleBitmap *big.Int) *SetterRoles {
	return &SetterRoles{
		Arg:        arg,
		Resource:   resource,
		RoleBitmap: roleBitmap,
	}
}

// ABIRecord is the ABI profile's (contentType, data), where ContentType is 0 when no requested type is set.
type ABIRecord struct {
	ContentType *big.Int
	Data        []byte
}

func NewABIRecord(contentType *big.Int, data []byte) *ABIRecord {
	return &ABIRecord{
		ContentType: contentType,
		Data:        data,
	}
}

// ResolverCreatedEvent is ResolverCreated(), emitted by the implementation constructor and by initialize.
type ResolverCreatedEvent struct {
	Contract *types.Address
}

func NewResolverCreatedEvent(contract *types.Address) *ResolverCreatedEvent {
	return &ResolverCreatedEvent{
		Contract: contract,
	}
}

// LinkedEvent is Linked(recordId indexed, node indexed, name): Node now reads RecordID.
type LinkedEvent struct {
	Contract *types.Address
	RecordID *big.Int
	Node     *types.Hash
	Name     []byte
}

func NewLinkedEvent(contract *types.Address, recordID *big.Int, node *types.Hash, name []byte) *LinkedEvent {
	return &LinkedEvent{
		Contract: contract,
		RecordID: recordID,
		Node:     node,
		Name:     name,
	}
}

// ClearedEvent is Cleared(recordId indexed).
type ClearedEvent struct {
	Contract *types.Address
	RecordID *big.Int
}

func NewClearedEvent(contract *types.Address, recordID *big.Int) *ClearedEvent {
	return &ClearedEvent{
		Contract: contract,
		RecordID: recordID,
	}
}

// ResourceArgumentEvent is ResourceArgument(resource indexed, arg): the setter argument behind an EAC resource, emitted on its first grant.
type ResourceArgumentEvent struct {
	Contract *types.Address
	Resource *big.Int
	Arg      []byte
}

func NewResourceArgumentEvent(contract *types.Address, resource *big.Int, arg []byte) *ResourceArgumentEvent {
	return &ResourceArgumentEvent{
		Contract: contract,
		Resource: resource,
		Arg:      arg,
	}
}

// ABIUpdatedEvent is ABIUpdated(recordId indexed, contentType indexed).
type ABIUpdatedEvent struct {
	Contract    *types.Address
	RecordID    *big.Int
	ContentType *big.Int
}

func NewABIUpdatedEvent(contract *types.Address, recordID, contentType *big.Int) *ABIUpdatedEvent {
	return &ABIUpdatedEvent{
		Contract:    contract,
		RecordID:    recordID,
		ContentType: contentType,
	}
}

// AddressUpdatedEvent is AddressUpdated(recordId indexed, coinType, addressBytes).
type AddressUpdatedEvent struct {
	Contract *types.Address
	RecordID *big.Int
	CoinType *big.Int
	Address  []byte
}

func NewAddressUpdatedEvent(contract *types.Address, recordID, coinType *big.Int, address []byte) *AddressUpdatedEvent {
	return &AddressUpdatedEvent{
		Contract: contract,
		RecordID: recordID,
		CoinType: coinType,
		Address:  address,
	}
}

// ContenthashUpdatedEvent is ContenthashUpdated(recordId indexed, hash).
type ContenthashUpdatedEvent struct {
	Contract *types.Address
	RecordID *big.Int
	Hash     []byte
}

func NewContenthashUpdatedEvent(contract *types.Address, recordID *big.Int, hash []byte) *ContenthashUpdatedEvent {
	return &ContenthashUpdatedEvent{
		Contract: contract,
		RecordID: recordID,
		Hash:     hash,
	}
}

// DataUpdatedEvent is DataUpdated(recordId indexed, keyHash indexed, key, value).
type DataUpdatedEvent struct {
	Contract *types.Address
	RecordID *big.Int
	KeyHash  *types.Hash
	Key      string
	Value    []byte
}

func NewDataUpdatedEvent(contract *types.Address, recordID *big.Int, keyHash *types.Hash, key string, value []byte) *DataUpdatedEvent {
	return &DataUpdatedEvent{
		Contract: contract,
		RecordID: recordID,
		KeyHash:  keyHash,
		Key:      key,
		Value:    value,
	}
}

// InterfaceUpdatedEvent is InterfaceUpdated(recordId indexed, interfaceId indexed, implementer).
type InterfaceUpdatedEvent struct {
	Contract    *types.Address
	RecordID    *big.Int
	InterfaceID erc165.InterfaceID
	Implementer *types.Address
}

func NewInterfaceUpdatedEvent(contract *types.Address, recordID *big.Int, interfaceID erc165.InterfaceID, implementer *types.Address) *InterfaceUpdatedEvent {
	return &InterfaceUpdatedEvent{
		Contract:    contract,
		RecordID:    recordID,
		InterfaceID: interfaceID,
		Implementer: implementer,
	}
}

// NameUpdatedEvent is NameUpdated(recordId indexed, primaryName).
type NameUpdatedEvent struct {
	Contract    *types.Address
	RecordID    *big.Int
	PrimaryName string
}

func NewNameUpdatedEvent(contract *types.Address, recordID *big.Int, primaryName string) *NameUpdatedEvent {
	return &NameUpdatedEvent{
		Contract:    contract,
		RecordID:    recordID,
		PrimaryName: primaryName,
	}
}

// TextUpdatedEvent is TextUpdated(recordId indexed, keyHash indexed, key, value).
type TextUpdatedEvent struct {
	Contract *types.Address
	RecordID *big.Int
	KeyHash  *types.Hash
	Key      string
	Value    string
}

func NewTextUpdatedEvent(contract *types.Address, recordID *big.Int, keyHash *types.Hash, key, value string) *TextUpdatedEvent {
	return &TextUpdatedEvent{
		Contract: contract,
		RecordID: recordID,
		KeyHash:  keyHash,
		Key:      key,
		Value:    value,
	}
}

// UnsupportedProfileError is UnsupportedResolverProfile(selector): resolve or decodeSetter got a call it does not serve.
type UnsupportedProfileError struct {
	Selector [4]byte
}

func NewUnsupportedProfileError(selector [4]byte) *UnsupportedProfileError {
	return &UnsupportedProfileError{
		Selector: selector,
	}
}

// Error formats the revert with its decoded arguments.
func (e *UnsupportedProfileError) Error() string {
	return fmt.Sprintf("%s: 0x%x", ErrUnsupportedResolverProfile, e.Selector)
}

// Unwrap returns ErrUnsupportedResolverProfile, so errors.Is matches it.
func (e *UnsupportedProfileError) Unwrap() error {
	return ErrUnsupportedResolverProfile
}

// InvalidContentTypeError is InvalidContentType(contentType): setABI needs exactly one bit set.
type InvalidContentTypeError struct {
	ContentType *big.Int
}

func NewInvalidContentTypeError(contentType *big.Int) *InvalidContentTypeError {
	return &InvalidContentTypeError{
		ContentType: contentType,
	}
}

// Error formats the revert with its decoded arguments.
func (e *InvalidContentTypeError) Error() string {
	return fmt.Sprintf("%s: %s", ErrInvalidContentType, e.ContentType)
}

// Unwrap returns ErrInvalidContentType, so errors.Is matches it.
func (e *InvalidContentTypeError) Unwrap() error {
	return ErrInvalidContentType
}

// BytesError is InvalidEVMAddress(addressBytes) or DNSDecodingFailed(dns) and unwraps to the matching sentinel.
type BytesError struct {
	Err   error
	Value []byte
}

func NewBytesError(err error, value []byte) *BytesError {
	return &BytesError{
		Err:   err,
		Value: value,
	}
}

// Error formats the revert with its decoded arguments.
func (e *BytesError) Error() string {
	return fmt.Sprintf("%s: 0x%x", e.Err, e.Value)
}

// Unwrap returns Err, the sentinel for this revert, so errors.Is matches it.
func (e *BytesError) Unwrap() error {
	return e.Err
}
