package core

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core/rlp"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

// TransactionInfo is a transaction as a node reports it: its fields, its block once mined, and the signed Tx when core can rebuild it.
type TransactionInfo struct {
	Type                 uint8
	Hash                 *types.Hash    // nil when the node omits it
	From                 *types.Address // nil when the node omits it
	To                   *types.Address // nil for a contract creation
	Nonce                uint64
	Gas                  uint64
	Value                *big.Int
	Input                []byte
	ChainID              *big.Int // nil when the node omits it
	GasPrice             *big.Int // the legacy price, or the effective price once a fee-market tx is mined; nil when omitted
	MaxFeePerGas         *big.Int // nil unless a fee-market tx
	MaxPriorityFeePerGas *big.Int // nil unless a fee-market tx
	MaxFeePerBlobGas     *big.Int // nil unless a blob tx
	BlobVersionedHashes  []types.Hash
	AccessList           AccessList
	AuthorizationList    AuthorizationList
	BlockHash            *types.Hash // nil while pending
	BlockNumber          uint64
	TransactionIndex     uint64

	// Tx is the signed legacy, type-2 or type-4 transaction, sharing no memory with the fields above; nil for any other type (2930, blob, OP deposit, ...).
	Tx Transaction

	// Raw is the transaction object as received.
	Raw jsontext.Value
}

// Found reports whether t holds a transaction, false for the zero TransactionInfo an unknown hash's null result leaves.
func (t *TransactionInfo) Found() bool {
	return t != nil && t.Raw != nil
}

// Mined reports whether t is included in a block.
func (t *TransactionInfo) Mined() bool {
	return t.Found() && t.BlockHash != nil
}

// UnmarshalJSON decodes a transaction object; a missing type is legacy when gasPrice is set without maxFeePerGas, and v stands in for a missing yParity or must equal it. Null resets t.
func (t *TransactionInfo) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*t = TransactionInfo{}
		return nil
	}

	type authJSON struct {
		ChainID *string `json:"chainId"`
		Address *string `json:"address"`
		Nonce   *string `json:"nonce"`
		YParity *string `json:"yParity"`
		V       *string `json:"v"`
		R       *string `json:"r"`
		S       *string `json:"s"`
	}
	var j struct {
		Type                 *string         `json:"type"`
		Hash                 *string         `json:"hash"`
		From                 *string         `json:"from"`
		To                   *string         `json:"to"`
		Nonce                *string         `json:"nonce"`
		Gas                  *string         `json:"gas"`
		Value                *string         `json:"value"`
		Input                *string         `json:"input"`
		ChainID              *string         `json:"chainId"`
		GasPrice             *string         `json:"gasPrice"`
		MaxFeePerGas         *string         `json:"maxFeePerGas"`
		MaxPriorityFeePerGas *string         `json:"maxPriorityFeePerGas"`
		MaxFeePerBlobGas     *string         `json:"maxFeePerBlobGas"`
		BlobVersionedHashes  []string        `json:"blobVersionedHashes"`
		AccessList           *jsontext.Value `json:"accessList"`
		AuthorizationList    *[]authJSON     `json:"authorizationList"`
		BlockHash            *string         `json:"blockHash"`
		BlockNumber          *string         `json:"blockNumber"`
		TransactionIndex     *string         `json:"transactionIndex"`
		YParity              *string         `json:"yParity"`
		V                    *string         `json:"v"`
		R                    *string         `json:"r"`
		S                    *string         `json:"s"`
	}
	if err := json.Unmarshal(data, &j); err != nil {
		return fmt.Errorf("core: transaction: %w", err)
	}

	var (
		out TransactionInfo
		err error
	)

	typeHex := j.Type
	if typeHex == nil && j.GasPrice != nil && j.MaxFeePerGas == nil {
		legacy := "0x0"
		typeHex = &legacy
	}
	if typeHex == nil {
		return fmt.Errorf("core: transaction: missing type")
	}
	typ, err := encoding.Hex.DecodeUint64(*typeHex)
	if err != nil {
		return fmt.Errorf("core: transaction: type: %w", err)
	}
	if typ > 0xff {
		return fmt.Errorf("core: transaction: type %s exceeds 0xff", *typeHex)
	}
	out.Type = uint8(typ)

	if j.Nonce == nil {
		return fmt.Errorf("core: transaction: missing nonce")
	}
	if out.Nonce, err = encoding.Hex.DecodeUint64(*j.Nonce); err != nil {
		return fmt.Errorf("core: transaction: nonce: %w", err)
	}
	if j.Gas == nil {
		return fmt.Errorf("core: transaction: missing gas")
	}
	if out.Gas, err = encoding.Hex.DecodeUint64(*j.Gas); err != nil {
		return fmt.Errorf("core: transaction: gas: %w", err)
	}
	if j.Value == nil {
		return fmt.Errorf("core: transaction: missing value")
	}
	if out.Value, err = encoding.Hex.DecodeBig(*j.Value); err != nil {
		return fmt.Errorf("core: transaction: value: %w", err)
	}
	if j.Input == nil {
		return fmt.Errorf("core: transaction: missing input")
	}
	if out.Input, err = encoding.Hex.Decode(*j.Input); err != nil {
		return fmt.Errorf("core: transaction: input: %w", err)
	}

	if j.Hash != nil {
		if out.Hash, err = types.NewHashFromHex(*j.Hash); err != nil {
			return fmt.Errorf("core: transaction: hash: %w", err)
		}
	}
	if j.From != nil {
		if out.From, err = types.NewAddressFromHex(*j.From); err != nil {
			return fmt.Errorf("core: transaction: from: %w", err)
		}
	}
	if j.To != nil {
		if out.To, err = types.NewAddressFromHex(*j.To); err != nil {
			return fmt.Errorf("core: transaction: to: %w", err)
		}
	}
	if j.ChainID != nil {
		if out.ChainID, err = encoding.Hex.DecodeBig(*j.ChainID); err != nil {
			return fmt.Errorf("core: transaction: chainId: %w", err)
		}
	}
	if j.GasPrice != nil {
		if out.GasPrice, err = encoding.Hex.DecodeBig(*j.GasPrice); err != nil {
			return fmt.Errorf("core: transaction: gasPrice: %w", err)
		}
	}
	if j.MaxFeePerGas != nil {
		if out.MaxFeePerGas, err = encoding.Hex.DecodeBig(*j.MaxFeePerGas); err != nil {
			return fmt.Errorf("core: transaction: maxFeePerGas: %w", err)
		}
	}
	if j.MaxPriorityFeePerGas != nil {
		if out.MaxPriorityFeePerGas, err = encoding.Hex.DecodeBig(*j.MaxPriorityFeePerGas); err != nil {
			return fmt.Errorf("core: transaction: maxPriorityFeePerGas: %w", err)
		}
	}
	if j.MaxFeePerBlobGas != nil {
		if out.MaxFeePerBlobGas, err = encoding.Hex.DecodeBig(*j.MaxFeePerBlobGas); err != nil {
			return fmt.Errorf("core: transaction: maxFeePerBlobGas: %w", err)
		}
	}
	for i, h := range j.BlobVersionedHashes {
		hash, err := types.NewHashFromHex(h)
		if err != nil {
			return fmt.Errorf("core: transaction: blobVersionedHashes[%d]: %w", i, err)
		}
		out.BlobVersionedHashes = append(out.BlobVersionedHashes, *hash)
	}
	if j.AccessList != nil {
		if out.AccessList, err = DecodeAccessList(*j.AccessList); err != nil {
			return fmt.Errorf("core: transaction: %w", err)
		}
	}
	if j.AuthorizationList != nil {
		out.AuthorizationList = make(AuthorizationList, len(*j.AuthorizationList))
		for i, a := range *j.AuthorizationList {
			if a.ChainID == nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: missing chainId", i)
			}
			if out.AuthorizationList[i].ChainID, err = encoding.Hex.DecodeBig(*a.ChainID); err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: chainId: %w", i, err)
			}
			if a.Address == nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: missing address", i)
			}
			if out.AuthorizationList[i].Address, err = types.NewAddressFromHex(*a.Address); err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: address: %w", i, err)
			}
			if a.Nonce == nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: missing nonce", i)
			}
			if out.AuthorizationList[i].Nonce, err = encoding.Hex.DecodeUint64(*a.Nonce); err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: nonce: %w", i, err)
			}
			parityHex := a.YParity
			if parityHex == nil {
				parityHex = a.V
			}
			if parityHex == nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: missing yParity", i)
			}
			parity, err := encoding.Hex.DecodeUint64(*parityHex)
			if err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: yParity: %w", i, err)
			}
			if parity > 1 {
				return fmt.Errorf("core: transaction: authorizationList[%d]: yParity %d is neither 0 nor 1", i, parity)
			}
			if a.YParity != nil && a.V != nil {
				v, err := encoding.Hex.DecodeBig(*a.V)
				if err != nil {
					return fmt.Errorf("core: transaction: authorizationList[%d]: v: %w", i, err)
				}
				if v.Cmp(new(big.Int).SetUint64(parity)) != 0 {
					return fmt.Errorf("core: transaction: authorizationList[%d]: v %s does not match yParity %d", i, v, parity)
				}
			}
			if a.R == nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: missing r", i)
			}
			r, err := encoding.Hex.DecodeBig(*a.R)
			if err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: r: %w", i, err)
			}
			if a.S == nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: missing s", i)
			}
			s, err := encoding.Hex.DecodeBig(*a.S)
			if err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: s: %w", i, err)
			}
			if out.AuthorizationList[i].Signature, err = rlp.SignatureFromRS(r, s, byte(parity)); err != nil {
				return fmt.Errorf("core: transaction: authorizationList[%d]: %w", i, err)
			}
		}
	}
	if j.BlockHash != nil {
		if out.BlockHash, err = types.NewHashFromHex(*j.BlockHash); err != nil {
			return fmt.Errorf("core: transaction: blockHash: %w", err)
		}
	}
	if j.BlockNumber != nil {
		if out.BlockNumber, err = encoding.Hex.DecodeUint64(*j.BlockNumber); err != nil {
			return fmt.Errorf("core: transaction: blockNumber: %w", err)
		}
	}
	if j.TransactionIndex != nil {
		if out.TransactionIndex, err = encoding.Hex.DecodeUint64(*j.TransactionIndex); err != nil {
			return fmt.Errorf("core: transaction: transactionIndex: %w", err)
		}
	}

	if TxType(out.Type) == LegacyTxType || TxType(out.Type) == DynamicFeeTxType || TxType(out.Type) == SetCodeTxType {
		if j.R == nil {
			return fmt.Errorf("core: transaction: missing r")
		}
		r, err := encoding.Hex.DecodeBig(*j.R)
		if err != nil {
			return fmt.Errorf("core: transaction: r: %w", err)
		}
		if j.S == nil {
			return fmt.Errorf("core: transaction: missing s")
		}
		s, err := encoding.Hex.DecodeBig(*j.S)
		if err != nil {
			return fmt.Errorf("core: transaction: s: %w", err)
		}

		switch TxType(out.Type) {
		case LegacyTxType:
			if out.GasPrice == nil {
				return fmt.Errorf("core: transaction: missing gasPrice")
			}
			if j.V == nil {
				return fmt.Errorf("core: transaction: missing v")
			}
			v, err := encoding.Hex.DecodeBig(*j.V)
			if err != nil {
				return fmt.Errorf("core: transaction: v: %w", err)
			}
			chainID := new(big.Int)
			var recID byte
			switch {
			case v.IsUint64() && (v.Uint64() == 27 || v.Uint64() == 28):
				recID = byte(v.Uint64() - 27)
			case v.Cmp(big.NewInt(35)) >= 0:
				var odd *big.Int
				chainID, odd = new(big.Int).DivMod(new(big.Int).Sub(v, big.NewInt(35)), big.NewInt(2), new(big.Int))
				recID = byte(odd.Uint64())
			default:
				return fmt.Errorf("core: transaction: invalid v %s", v)
			}
			sig, err := rlp.SignatureFromRS(r, s, recID)
			if err != nil {
				return fmt.Errorf("core: transaction: %w", err)
			}

			out.Tx = &LegacyTx{
				ChainID:   chainID,
				Nonce:     out.Nonce,
				GasPrice:  new(big.Int).Set(out.GasPrice),
				GasLimit:  out.Gas,
				To:        out.To,
				Value:     new(big.Int).Set(out.Value),
				Data:      bytes.Clone(out.Input),
				Signature: sig,
			}

		default:
			if out.ChainID == nil {
				return fmt.Errorf("core: transaction: missing chainId")
			}
			if out.MaxFeePerGas == nil {
				return fmt.Errorf("core: transaction: missing maxFeePerGas")
			}
			if out.MaxPriorityFeePerGas == nil {
				return fmt.Errorf("core: transaction: missing maxPriorityFeePerGas")
			}
			parityName, parityHex := "yParity", j.YParity
			if parityHex == nil {
				parityName, parityHex = "v", j.V
			}
			if parityHex == nil {
				return fmt.Errorf("core: transaction: missing yParity")
			}
			parity, err := encoding.Hex.DecodeUint64(*parityHex)
			if err != nil {
				return fmt.Errorf("core: transaction: %s: %w", parityName, err)
			}
			if parity > 1 {
				return fmt.Errorf("core: transaction: %s %d is neither 0 nor 1", parityName, parity)
			}
			if j.YParity != nil && j.V != nil {
				v, err := encoding.Hex.DecodeBig(*j.V)
				if err != nil {
					return fmt.Errorf("core: transaction: v: %w", err)
				}
				if v.Cmp(new(big.Int).SetUint64(parity)) != 0 {
					return fmt.Errorf("core: transaction: v %s does not match yParity %d", v, parity)
				}
			}
			sig, err := rlp.SignatureFromRS(r, s, byte(parity))
			if err != nil {
				return fmt.Errorf("core: transaction: %w", err)
			}

			if TxType(out.Type) == DynamicFeeTxType {
				out.Tx = &DynamicFeeTx{
					ChainID:    new(big.Int).Set(out.ChainID),
					Nonce:      out.Nonce,
					GasTipCap:  new(big.Int).Set(out.MaxPriorityFeePerGas),
					GasFeeCap:  new(big.Int).Set(out.MaxFeePerGas),
					GasLimit:   out.Gas,
					To:         out.To,
					Value:      new(big.Int).Set(out.Value),
					Data:       bytes.Clone(out.Input),
					AccessList: out.AccessList.Copy(),
					Signature:  sig,
				}
				break
			}
			if j.AuthorizationList == nil {
				return fmt.Errorf("core: transaction: missing authorizationList")
			}
			out.Tx = &SetCodeTx{
				ChainID:    new(big.Int).Set(out.ChainID),
				Nonce:      out.Nonce,
				GasTipCap:  new(big.Int).Set(out.MaxPriorityFeePerGas),
				GasFeeCap:  new(big.Int).Set(out.MaxFeePerGas),
				GasLimit:   out.Gas,
				To:         out.To,
				Value:      new(big.Int).Set(out.Value),
				Data:       bytes.Clone(out.Input),
				AccessList: out.AccessList.Copy(),
				AuthList:   out.AuthorizationList.Copy(),
				Signature:  sig,
			}
		}
	}

	if out.Tx != nil && out.To != nil {
		out.To = out.To.Copy()
	}
	out.Raw = bytes.Clone(data)
	*t = out
	return nil
}
