package vrf

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
)

var _ ICoordinatorReader = (*CoordinatorReader)(nil)

// ICoordinatorReader is the read surface of ICoordinator plus eth_call simulations of createSubscription and requestRandomWords.
type ICoordinatorReader interface {
	GetSubscription(ctx context.Context, opts *bind.CallOptions, req *SubscriptionRequest) (*Subscription, error)
	PendingRequestExists(ctx context.Context, opts *bind.CallOptions, req *SubscriptionRequest) (bool, error)
	GetActiveSubscriptionIDs(ctx context.Context, opts *bind.CallOptions, req *ActiveSubscriptionIDsRequest) ([]*big.Int, error)
	GetConfig(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*CoordinatorConfig, error)
	GetProvingKey(ctx context.Context, opts *bind.CallOptions, req *ProvingKeyRequest) (*ProvingKey, error)
	GetProvingKeyHash(ctx context.Context, opts *bind.CallOptions, req *ProvingKeyHashRequest) (*types.Hash, error)
	GetRequestCommitment(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*types.Hash, error)
	GetLink(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error)
	GetLinkNativeFeed(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error)
	GetBlockhashStore(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error)
	GetOwner(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error)
	GetFallbackWeiPerUnitLink(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error)
	GetCurrentSubNonce(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (uint64, error)
	GetTotalBalance(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error)
	GetTotalNativeBalance(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error)
	CallCreateSubscription(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error)
	CallRequestRandomWords(ctx context.Context, opts *bind.CallOptions, req *RandomWordsRequest) (*big.Int, error)
}

// CoordinatorReader reads a VRF v2.5 coordinator over a Client.
type CoordinatorReader struct {
	c rpc.Client
}

func NewCoordinatorReader(c rpc.Client) *CoordinatorReader {
	return &CoordinatorReader{
		c: c,
	}
}

// GetSubscription returns subscription req.SubID's LINK and native balances, request count, owner and consumers.
func (r *CoordinatorReader) GetSubscription(ctx context.Context, opts *bind.CallOptions, req *SubscriptionRequest) (*Subscription, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: getSubscription: %w", err)
	}

	calldata, err := EncodeGetSubscription(req.SubID)
	if err != nil {
		return nil, fmt.Errorf("vrf: getSubscription: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: getSubscription: %w", MapRevertError(err))
	}

	out, err := DecodeGetSubscription(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: getSubscription: %w", err)
	}

	return out, nil
}

// PendingRequestExists reports whether a consumer of req.SubID has an unfulfilled request, which blocks removeConsumer, cancelSubscription and migrate.
func (r *CoordinatorReader) PendingRequestExists(ctx context.Context, opts *bind.CallOptions, req *SubscriptionRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, fmt.Errorf("vrf: pendingRequestExists: %w", err)
	}

	calldata, err := EncodePendingRequestExists(req.SubID)
	if err != nil {
		return false, fmt.Errorf("vrf: pendingRequestExists: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return false, fmt.Errorf("vrf: pendingRequestExists: %w", MapRevertError(err))
	}

	out, err := DecodePendingRequestExists(data)
	if err != nil {
		return false, fmt.Errorf("vrf: pendingRequestExists: %w", err)
	}

	return out, nil
}

// GetActiveSubscriptionIDs pages through the active subscription ids in no fixed order, so pin opts to one block across pages.
func (r *CoordinatorReader) GetActiveSubscriptionIDs(ctx context.Context, opts *bind.CallOptions, req *ActiveSubscriptionIDsRequest) ([]*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: getActiveSubscriptionIds: %w", err)
	}

	calldata, err := EncodeGetActiveSubscriptionIDs(req.StartIndex, req.MaxCount)
	if err != nil {
		return nil, fmt.Errorf("vrf: getActiveSubscriptionIds: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: getActiveSubscriptionIds: %w", MapRevertError(err))
	}

	out, err := DecodeGetActiveSubscriptionIDs(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: getActiveSubscriptionIds: %w", err)
	}

	return out, nil
}

// GetConfig returns the coordinator config with the confirmation floor, callback gas cap and fee parameters.
func (r *CoordinatorReader) GetConfig(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*CoordinatorConfig, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_config: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetConfig())
	if err != nil {
		return nil, fmt.Errorf("vrf: s_config: %w", MapRevertError(err))
	}

	out, err := DecodeGetConfig(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_config: %w", err)
	}

	return out, nil
}

// GetProvingKey returns whether gas lane req.KeyHash is registered and its max fulfillment gas price.
func (r *CoordinatorReader) GetProvingKey(ctx context.Context, opts *bind.CallOptions, req *ProvingKeyRequest) (*ProvingKey, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeys: %w", err)
	}

	calldata, err := EncodeGetProvingKey(req.KeyHash)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeys: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeys: %w", MapRevertError(err))
	}

	out, err := DecodeGetProvingKey(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeys: %w", err)
	}

	return out, nil
}

// GetProvingKeyHash returns registered key hash req.Index, reverting past the last one.
func (r *CoordinatorReader) GetProvingKeyHash(ctx context.Context, opts *bind.CallOptions, req *ProvingKeyHashRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeyHashes: %w", err)
	}

	calldata, err := EncodeGetProvingKeyHash(req.Index)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeyHashes: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeyHashes: %w", MapRevertError(err))
	}

	out, err := DecodeGetProvingKeyHash(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_provingKeyHashes: %w", err)
	}

	return out, nil
}

// GetRequestCommitment returns request req.RequestID's commitment, zero once fulfilled or never made.
func (r *CoordinatorReader) GetRequestCommitment(ctx context.Context, opts *bind.CallOptions, req *RequestIDRequest) (*types.Hash, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_requestCommitments: %w", err)
	}

	calldata, err := EncodeGetRequestCommitment(req.RequestID)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_requestCommitments: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_requestCommitments: %w", MapRevertError(err))
	}

	out, err := DecodeGetRequestCommitment(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_requestCommitments: %w", err)
	}

	return out, nil
}

// GetLink returns the LINK token the coordinator bills in, zero where only native is accepted.
func (r *CoordinatorReader) GetLink(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: LINK: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLink())
	if err != nil {
		return nil, fmt.Errorf("vrf: LINK: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: LINK: %w", err)
	}

	return out, nil
}

// GetLinkNativeFeed returns the LINK/native price feed the coordinator converts gas costs with.
func (r *CoordinatorReader) GetLinkNativeFeed(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: LINK_NATIVE_FEED: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetLinkNativeFeed())
	if err != nil {
		return nil, fmt.Errorf("vrf: LINK_NATIVE_FEED: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: LINK_NATIVE_FEED: %w", err)
	}

	return out, nil
}

// GetBlockhashStore returns the blockhash store that serves fulfillments older than 256 blocks.
func (r *CoordinatorReader) GetBlockhashStore(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: BLOCKHASH_STORE: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetBlockhashStore())
	if err != nil {
		return nil, fmt.Errorf("vrf: BLOCKHASH_STORE: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: BLOCKHASH_STORE: %w", err)
	}

	return out, nil
}

// GetOwner returns the coordinator owner, who sets the config and gas lanes.
func (r *CoordinatorReader) GetOwner(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*types.Address, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: owner: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetOwner())
	if err != nil {
		return nil, fmt.Errorf("vrf: owner: %w", MapRevertError(err))
	}

	out, err := DecodeAddress(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: owner: %w", err)
	}

	return out, nil
}

// GetFallbackWeiPerUnitLink returns the LINK price in wei used while the feed is stale.
func (r *CoordinatorReader) GetFallbackWeiPerUnitLink(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_fallbackWeiPerUnitLink: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetFallbackWeiPerUnitLink())
	if err != nil {
		return nil, fmt.Errorf("vrf: s_fallbackWeiPerUnitLink: %w", MapRevertError(err))
	}

	out, err := DecodeGetFallbackWeiPerUnitLink(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_fallbackWeiPerUnitLink: %w", err)
	}

	return out, nil
}

// GetCurrentSubNonce returns the nonce mixed into the next subscription id.
func (r *CoordinatorReader) GetCurrentSubNonce(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (uint64, error) {
	if err := req.Validate(); err != nil {
		return 0, fmt.Errorf("vrf: s_currentSubNonce: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetCurrentSubNonce())
	if err != nil {
		return 0, fmt.Errorf("vrf: s_currentSubNonce: %w", MapRevertError(err))
	}

	out, err := DecodeGetCurrentSubNonce(data)
	if err != nil {
		return 0, fmt.Errorf("vrf: s_currentSubNonce: %w", err)
	}

	return out, nil
}

// GetTotalBalance returns the LINK held for all subscriptions, in juels.
func (r *CoordinatorReader) GetTotalBalance(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_totalBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTotalBalance())
	if err != nil {
		return nil, fmt.Errorf("vrf: s_totalBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalBalance(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_totalBalance: %w", err)
	}

	return out, nil
}

// GetTotalNativeBalance returns the native held for all subscriptions, in wei.
func (r *CoordinatorReader) GetTotalNativeBalance(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: s_totalNativeBalance: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeGetTotalNativeBalance())
	if err != nil {
		return nil, fmt.Errorf("vrf: s_totalNativeBalance: %w", MapRevertError(err))
	}

	out, err := DecodeGetTotalBalance(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: s_totalNativeBalance: %w", err)
	}

	return out, nil
}

// CallCreateSubscription simulates createSubscription from opts.From, which is required, returning the id a transaction in the same block would get.
func (r *CoordinatorReader) CallCreateSubscription(ctx context.Context, opts *bind.CallOptions, req *CoordinatorRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: callCreateSubscription: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("vrf: callCreateSubscription: %w: opts.From is unset, and the subscription id depends on the sender", bind.ErrInvalidRequest)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, EncodeCreateSubscription())
	if err != nil {
		return nil, fmt.Errorf("vrf: callCreateSubscription: %w", MapRevertError(err))
	}

	out, err := DecodeCreateSubscription(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: callCreateSubscription: %w", err)
	}

	return out, nil
}

// CallRequestRandomWords simulates requestRandomWords from opts.From, which is required and must be a consumer of req.SubID, returning the request id.
func (r *CoordinatorReader) CallRequestRandomWords(ctx context.Context, opts *bind.CallOptions, req *RandomWordsRequest) (*big.Int, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWords: %w", err)
	}

	if opts == nil || opts.From == nil || opts.From.IsZero() {
		return nil, fmt.Errorf("vrf: callRequestRandomWords: %w: opts.From is unset, and the coordinator checks the sender is a consumer", bind.ErrInvalidRequest)
	}

	calldata, err := EncodeRequestRandomWords(req.KeyHash, req.SubID, req.RequestConfirmations, req.CallbackGasLimit, req.NumWords, EncodeExtraArgsV1(req.NativePayment))
	if err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWords: %w", err)
	}

	data, err := bind.Call(ctx, r.c, opts, req.Contract, calldata)
	if err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWords: %w", MapRevertError(err))
	}

	out, err := DecodeRequestRandomWords(data)
	if err != nil {
		return nil, fmt.Errorf("vrf: callRequestRandomWords: %w", err)
	}

	return out, nil
}
