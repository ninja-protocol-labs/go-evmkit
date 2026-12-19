package erc3448

import (
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// GetMetaProxyRequest reads Contract's code to see whether it is a MetaProxy.
type GetMetaProxyRequest struct {
	Contract *types.Address
}

func NewGetMetaProxyRequest(contract *types.Address) *GetMetaProxyRequest {
	return &GetMetaProxyRequest{
		Contract: contract,
	}
}

func (r *GetMetaProxyRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// MetaProxy is a MetaProxy's target and the metadata appended to its code, where a nil Target means the code is not a MetaProxy.
type MetaProxy struct {
	Target   *types.Address
	Metadata []byte
}

func NewMetaProxy(target *types.Address, metadata []byte) *MetaProxy {
	return &MetaProxy{
		Target:   target,
		Metadata: metadata,
	}
}

// UnmarshalJSON parses an eth_getCode hex result, leaving a zero MetaProxy for non-MetaProxy code and rejecting null or "" rather than reading them as empty code.
func (m *MetaProxy) UnmarshalJSON(data []byte) error {
	var raw *string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("erc3448: metaproxy code: %w", err)
	}
	if raw == nil || *raw == "" {
		return errors.New("erc3448: metaproxy code: empty eth_getCode result")
	}

	code, err := encoding.Hex.Decode(*raw)
	if err != nil {
		return fmt.Errorf("erc3448: metaproxy code: %w", err)
	}

	*m = MetaProxy{}
	if target, metadata, ok := ParseMetaProxy(code); ok {
		*m = MetaProxy{Target: target, Metadata: metadata}
	}
	return nil
}
