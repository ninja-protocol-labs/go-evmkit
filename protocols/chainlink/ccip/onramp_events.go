package ccip

import (
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// ExtractCCIPMessagesSent decodes every OnRamp CCIPMessageSent log in logs, skipping other events.
func ExtractCCIPMessagesSent(logs []core.Log) ([]CCIPMessageSentEvent, error) {
	var events []CCIPMessageSentEvent
	for i, log := range logs {
		if len(log.Topics) == 0 {
			continue
		}
		if !ccipMessageSentEvent.Matches(log.Topics[0].Array()) || len(log.Topics) != ccipMessageSentEvent.TopicCount() {
			continue
		}

		vals, err := ccipMessageSentEvent.Decode(abi.TopicsFromHashes(log.Topics), log.Data)
		if err != nil {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: %w", i, err)
		}
		destChainSelector, ok := vals[0].(uint64)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for destChainSelector: %T", i, vals[0])
		}
		sender, ok := vals[1].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for sender: %T", i, vals[1])
		}
		messageID, ok := vals[2].([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for messageId: %T", i, vals[2])
		}
		feeToken, ok := vals[3].(*types.Address)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for feeToken: %T", i, vals[3])
		}
		tokenAmount, ok := vals[4].(*big.Int)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for tokenAmountBeforeTokenPoolFees: %T", i, vals[4])
		}
		encodedMessage, ok := vals[5].([]byte)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for encodedMessage: %T", i, vals[5])
		}
		receiptsRaw, ok := vals[6].([]any)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for receipts: %T", i, vals[6])
		}
		receipts := make([]Receipt, len(receiptsRaw))
		for j, raw := range receiptsRaw {
			fields, ok := raw.([]any)
			if !ok || len(fields) != 5 {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: receipts[%d]: unexpected decoded type: %T", i, j, raw)
			}
			issuer, ok := fields[0].(*types.Address)
			if !ok {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: receipts[%d]: unexpected decoded type for issuer: %T", i, j, fields[0])
			}
			destGasLimit, ok := fields[1].(uint32)
			if !ok {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: receipts[%d]: unexpected decoded type for destGasLimit: %T", i, j, fields[1])
			}
			destBytesOverhead, ok := fields[2].(uint32)
			if !ok {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: receipts[%d]: unexpected decoded type for destBytesOverhead: %T", i, j, fields[2])
			}
			feeTokenAmount, ok := fields[3].(*big.Int)
			if !ok {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: receipts[%d]: unexpected decoded type for feeTokenAmount: %T", i, j, fields[3])
			}
			extraArgs, ok := fields[4].([]byte)
			if !ok {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: receipts[%d]: unexpected decoded type for extraArgs: %T", i, j, fields[4])
			}
			receipts[j] = Receipt{Issuer: *issuer, DestGasLimit: destGasLimit, DestBytesOverhead: destBytesOverhead, FeeTokenAmount: feeTokenAmount, ExtraArgs: extraArgs}
		}
		blobsRaw, ok := vals[7].([]any)
		if !ok {
			return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: unexpected decoded type for verifierBlobs: %T", i, vals[7])
		}
		blobs := make([][]byte, len(blobsRaw))
		for j, raw := range blobsRaw {
			blob, ok := raw.([]byte)
			if !ok {
				return nil, fmt.Errorf("ccip: extractCCIPMessagesSent: logs[%d]: verifierBlobs[%d]: unexpected decoded type: %T", i, j, raw)
			}
			blobs[j] = blob
		}
		events = append(events, CCIPMessageSentEvent{
			Contract:                       log.Address,
			DestChainSelector:              destChainSelector,
			Sender:                         *sender,
			MessageID:                      *types.NewHashFromBytes(messageID),
			FeeToken:                       *feeToken,
			TokenAmountBeforeTokenPoolFees: tokenAmount,
			EncodedMessage:                 encodedMessage,
			Receipts:                       receipts,
			VerifierBlobs:                  blobs,
		})
	}
	return events, nil
}
