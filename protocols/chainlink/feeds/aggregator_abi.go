package feeds

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/abi"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/standards/multicall3"
)

// Function signatures from AggregatorV3Interface.
var (
	decimalsFn        = abi.NewFunction("decimals", nil, abi.NewTypes(abi.Uint8))
	descriptionFn     = abi.NewFunction("description", nil, abi.NewTypes(abi.String))
	versionFn         = abi.NewFunction("version", nil, abi.NewTypes(abi.Uint256))
	getRoundDataFn    = abi.NewFunction("getRoundData", abi.NewTypes(abi.Uint80), abi.NewTypes(abi.Uint80, abi.Int256, abi.Uint256, abi.Uint256, abi.Uint80))
	latestRoundDataFn = abi.NewFunction("latestRoundData", nil, abi.NewTypes(abi.Uint80, abi.Int256, abi.Uint256, abi.Uint256, abi.Uint80))
)

// Function signatures from AggregatorProxy.
var (
	aggregatorFn         = abi.NewFunction("aggregator", nil, abi.NewTypes(abi.Address))
	phaseIDFn            = abi.NewFunction("phaseId", nil, abi.NewTypes(abi.Uint16))
	phaseAggregatorsFn   = abi.NewFunction("phaseAggregators", abi.NewTypes(abi.Uint16), abi.NewTypes(abi.Address))
	proposedAggregatorFn = abi.NewFunction("proposedAggregator", nil, abi.NewTypes(abi.Address))
)

const (
	// roundDataSize is the exact ABI size of latestRoundData's five static returns.
	roundDataSize = 5 * 32
	// decimalsSize is the exact ABI size of decimals' single uint8 return.
	decimalsSize = 32
	// versionSize is the exact ABI size of version's single uint256 return.
	versionSize = 32
	// phaseOffset is the bit position of the phase in a proxy roundId, AggregatorProxy's PHASE_OFFSET.
	phaseOffset = 64
)

// reasonNoDataPresent is the revert reason OCR1 aggregators give for a round they never stored.
const reasonNoDataPresent = "No data present"

var (
	// ErrNoDataPresent marks a round with no data: OCR1 aggregators revert with "No data present", OCR2 aggregators return a zero updatedAt.
	ErrNoDataPresent = errors.New("no data present")

	// ErrReverted catches every other aggregator or proxy revert, including the empty revert a proxy gives for an unknown phase.
	ErrReverted = errors.New("reverted")

	// ErrRoundMismatch marks a getRoundData reply whose roundId is not the round asked for.
	ErrRoundMismatch = errors.New("round mismatch")

	// ErrSequencerNotInitialized marks a sequencer uptime feed whose startedAt is zero, which Chainlink documents for Arbitrum before initialization.
	ErrSequencerNotInitialized = errors.New("sequencer uptime feed not initialized")

	// ErrUnknownSequencerStatus marks a sequencer uptime answer other than 0 (up) or 1 (down).
	ErrUnknownSequencerStatus = errors.New("unknown sequencer status")
)

// EncodeDecimals returns the calldata for decimals().
func EncodeDecimals() []byte {
	return decimalsFn.SelectorBytes()
}

// DecodeDecimals decodes the return data of decimals.
func DecodeDecimals(data []byte) (uint8, error) {
	n, err := decimalsFn.DecodeSingleReturn[uint8](data)
	if err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: decodeDecimals: %w", err)
	}
	return n, nil
}

// EncodeDescription returns the calldata for description().
func EncodeDescription() []byte {
	return descriptionFn.SelectorBytes()
}

// DecodeDescription decodes the return data of description.
func DecodeDescription(data []byte) (string, error) {
	s, err := descriptionFn.DecodeSingleReturn[string](data)
	if err != nil {
		return "", fmt.Errorf("chainlinkfeeds: decodeDescription: %w", err)
	}
	return s, nil
}

// EncodeVersion returns the calldata for version().
func EncodeVersion() []byte {
	return versionFn.SelectorBytes()
}

// DecodeVersion decodes the return data of version.
func DecodeVersion(data []byte) (*big.Int, error) {
	n, err := versionFn.DecodeSingleReturn[*big.Int](data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeVersion: %w", err)
	}
	return n, nil
}

// EncodeGetRoundData returns the calldata for getRoundData(roundId).
func EncodeGetRoundData(roundID *big.Int) ([]byte, error) {
	data, err := getRoundDataFn.EncodeCall(roundID)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: encodeGetRoundData: %w", err)
	}
	return data, nil
}

// DecodeGetRoundData decodes the return data of getRoundData.
func DecodeGetRoundData(data []byte) (*RoundData, error) {
	vals, err := getRoundDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: %w", err)
	}
	if len(vals) != 5 {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: expected 5 return values, got %d", len(vals))
	}
	roundID, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: unexpected decoded type for roundId: %T", vals[0])
	}
	answer, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: unexpected decoded type for answer: %T", vals[1])
	}
	startedAt, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: unexpected decoded type for startedAt: %T", vals[2])
	}
	updatedAt, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: unexpected decoded type for updatedAt: %T", vals[3])
	}
	answeredInRound, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundData: unexpected decoded type for answeredInRound: %T", vals[4])
	}
	return NewRoundData(roundID, answer, startedAt, updatedAt, answeredInRound), nil
}

// EncodeLatestRoundData returns the calldata for latestRoundData().
func EncodeLatestRoundData() []byte {
	return latestRoundDataFn.SelectorBytes()
}

// DecodeLatestRoundData decodes the return data of latestRoundData.
func DecodeLatestRoundData(data []byte) (*RoundData, error) {
	vals, err := latestRoundDataFn.DecodeReturn(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: %w", err)
	}
	if len(vals) != 5 {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: expected 5 return values, got %d", len(vals))
	}
	roundID, ok := vals[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: unexpected decoded type for roundId: %T", vals[0])
	}
	answer, ok := vals[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: unexpected decoded type for answer: %T", vals[1])
	}
	startedAt, ok := vals[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: unexpected decoded type for startedAt: %T", vals[2])
	}
	updatedAt, ok := vals[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: unexpected decoded type for updatedAt: %T", vals[3])
	}
	answeredInRound, ok := vals[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundData: unexpected decoded type for answeredInRound: %T", vals[4])
	}
	return NewRoundData(roundID, answer, startedAt, updatedAt, answeredInRound), nil
}

// DecodeSequencerStatus decodes a sequencer uptime feed's latestRoundData return of exactly 160 bytes and interprets it with NewSequencerStatus.
func DecodeSequencerStatus(data []byte) (*SequencerStatus, error) {
	if len(data) != roundDataSize {
		return nil, fmt.Errorf("chainlinkfeeds: decodeSequencerStatus: %w: latestRoundData returned %d bytes, want %d", rpc.ErrInvalidResponse, len(data), roundDataSize)
	}
	round, err := DecodeLatestRoundData(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeSequencerStatus: %w: %w", rpc.ErrInvalidResponse, err)
	}
	status, err := NewSequencerStatus(round)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeSequencerStatus: %w", err)
	}
	return status, nil
}

// EncodeAggregator returns the calldata for aggregator().
func EncodeAggregator() []byte {
	return aggregatorFn.SelectorBytes()
}

// DecodeAggregator decodes the return data of aggregator.
func DecodeAggregator(data []byte) (*types.Address, error) {
	addr, err := aggregatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeAggregator: %w", err)
	}
	return addr, nil
}

// EncodePhaseID returns the calldata for phaseId().
func EncodePhaseID() []byte {
	return phaseIDFn.SelectorBytes()
}

// DecodePhaseID decodes the return data of phaseId.
func DecodePhaseID(data []byte) (uint16, error) {
	n, err := phaseIDFn.DecodeSingleReturn[uint16](data)
	if err != nil {
		return 0, fmt.Errorf("chainlinkfeeds: decodePhaseId: %w", err)
	}
	return n, nil
}

// EncodePhaseAggregators returns the calldata for phaseAggregators(phaseId).
func EncodePhaseAggregators(phaseID uint16) ([]byte, error) {
	data, err := phaseAggregatorsFn.EncodeCall(phaseID)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: encodePhaseAggregators: %w", err)
	}
	return data, nil
}

// DecodePhaseAggregators decodes the return data of phaseAggregators.
func DecodePhaseAggregators(data []byte) (*types.Address, error) {
	addr, err := phaseAggregatorsFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodePhaseAggregators: %w", err)
	}
	return addr, nil
}

// EncodeProposedAggregator returns the calldata for proposedAggregator().
func EncodeProposedAggregator() []byte {
	return proposedAggregatorFn.SelectorBytes()
}

// DecodeProposedAggregator decodes the return data of proposedAggregator.
func DecodeProposedAggregator(data []byte) (*types.Address, error) {
	addr, err := proposedAggregatorFn.DecodeSingleReturn[*types.Address](data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeProposedAggregator: %w", err)
	}
	return addr, nil
}

// EncodePrices batches latestRoundData and decimals for each proxy into one aggregate3 call, ordered round(0), decimals(0), round(1), decimals(1), ...
func EncodePrices(proxies []types.Address, allowFailure bool) ([]byte, error) {
	if len(proxies) == 0 {
		return nil, fmt.Errorf("chainlinkfeeds: encodePrices: %w: proxies is empty", bind.ErrInvalidRequest)
	}
	for i := range proxies {
		if proxies[i].IsZero() {
			return nil, fmt.Errorf("chainlinkfeeds: encodePrices: %w: proxies[%d] is the zero address", bind.ErrInvalidRequest, i)
		}
	}

	round := EncodeLatestRoundData()
	decimals := EncodeDecimals()
	calls := make([]multicall3.Call3, 2*len(proxies))
	for i := range proxies {
		calls[2*i] = multicall3.NewCall3(&proxies[i], allowFailure, round)
		calls[2*i+1] = multicall3.NewCall3(&proxies[i], allowFailure, decimals)
	}

	data, err := multicall3.EncodeAggregate3(calls)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: encodePrices: %w", err)
	}
	return data, nil
}

// DecodePrices decodes the return data of EncodePrices into one row per proxy in the same order; pass the proxies that were encoded.
func DecodePrices(proxies []types.Address, data []byte) ([]PriceResult, error) {
	results, err := multicall3.DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodePrices: %w: %w", rpc.ErrInvalidResponse, err)
	}
	if len(results) != 2*len(proxies) {
		return nil, fmt.Errorf("chainlinkfeeds: decodePrices: %w: expected %d results, got %d", rpc.ErrInvalidResponse, 2*len(proxies), len(results))
	}

	out := make([]PriceResult, len(proxies))
	for i := range proxies {
		out[i].Proxy = proxies[i].Copy()
		round, err := decodeRoundResult(results[2*i].Success, results[2*i].ReturnData)
		if err != nil {
			out[i].Err = fmt.Errorf("chainlinkfeeds: decodePrices: proxies[%d] (%s) latestRoundData: %w", i, &proxies[i], err)
			continue
		}
		decimals, err := decodeDecimalsResult(results[2*i+1].Success, results[2*i+1].ReturnData)
		if err != nil {
			out[i].Err = fmt.Errorf("chainlinkfeeds: decodePrices: proxies[%d] (%s) decimals: %w", i, &proxies[i], err)
			continue
		}
		out[i].Price = &Price{Round: round, Decimals: decimals}
	}
	return out, nil
}

// EncodeLatestRoundDataBatch batches latestRoundData for each proxy into one aggregate3 call, for callers that already hold each proxy's decimals.
func EncodeLatestRoundDataBatch(proxies []types.Address, allowFailure bool) ([]byte, error) {
	if len(proxies) == 0 {
		return nil, fmt.Errorf("chainlinkfeeds: encodeLatestRoundDataBatch: %w: proxies is empty", bind.ErrInvalidRequest)
	}
	for i := range proxies {
		if proxies[i].IsZero() {
			return nil, fmt.Errorf("chainlinkfeeds: encodeLatestRoundDataBatch: %w: proxies[%d] is the zero address", bind.ErrInvalidRequest, i)
		}
	}

	round := EncodeLatestRoundData()
	calls := make([]multicall3.Call3, len(proxies))
	for i := range proxies {
		calls[i] = multicall3.NewCall3(&proxies[i], allowFailure, round)
	}

	data, err := multicall3.EncodeAggregate3(calls)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: encodeLatestRoundDataBatch: %w", err)
	}
	return data, nil
}

// DecodeLatestRoundDataBatch decodes the return data of EncodeLatestRoundDataBatch into one row per proxy in the same order; pass the proxies that were encoded.
func DecodeLatestRoundDataBatch(proxies []types.Address, data []byte) ([]RoundResult, error) {
	results, err := multicall3.DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundDataBatch: %w: %w", rpc.ErrInvalidResponse, err)
	}
	if len(results) != len(proxies) {
		return nil, fmt.Errorf("chainlinkfeeds: decodeLatestRoundDataBatch: %w: expected %d results, got %d", rpc.ErrInvalidResponse, len(proxies), len(results))
	}

	out := make([]RoundResult, len(proxies))
	for i := range proxies {
		out[i].Proxy = proxies[i].Copy()
		round, err := decodeRoundResult(results[i].Success, results[i].ReturnData)
		if err != nil {
			out[i].Err = fmt.Errorf("chainlinkfeeds: decodeLatestRoundDataBatch: proxies[%d] (%s): %w", i, &proxies[i], err)
			continue
		}
		out[i].Round = round
	}
	return out, nil
}

// EncodeGetRoundDataBatch batches getRoundData(RoundID) on each query's Proxy into one aggregate3 call, in query order.
func EncodeGetRoundDataBatch(queries []RoundQuery, allowFailure bool) ([]byte, error) {
	if len(queries) == 0 {
		return nil, fmt.Errorf("chainlinkfeeds: encodeGetRoundDataBatch: %w: queries is empty", bind.ErrInvalidRequest)
	}

	calls := make([]multicall3.Call3, len(queries))
	for i := range queries {
		if err := queries[i].Validate(); err != nil {
			return nil, fmt.Errorf("chainlinkfeeds: encodeGetRoundDataBatch: queries[%d]: %w", i, err)
		}
		calldata, err := EncodeGetRoundData(queries[i].RoundID)
		if err != nil {
			return nil, fmt.Errorf("chainlinkfeeds: encodeGetRoundDataBatch: queries[%d]: %w", i, err)
		}
		calls[i] = multicall3.NewCall3(&queries[i].Proxy, allowFailure, calldata)
	}

	data, err := multicall3.EncodeAggregate3(calls)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: encodeGetRoundDataBatch: %w", err)
	}
	return data, nil
}

// DecodeGetRoundDataBatch decodes the return data of EncodeGetRoundDataBatch into one row per query in the same order, failing a row with ErrRoundMismatch when its roundId is not the one asked for; pass the queries that were encoded.
func DecodeGetRoundDataBatch(queries []RoundQuery, data []byte) ([]RoundResult, error) {
	results, err := multicall3.DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundDataBatch: %w: %w", rpc.ErrInvalidResponse, err)
	}
	if len(results) != len(queries) {
		return nil, fmt.Errorf("chainlinkfeeds: decodeGetRoundDataBatch: %w: expected %d results, got %d", rpc.ErrInvalidResponse, len(queries), len(results))
	}

	out := make([]RoundResult, len(queries))
	for i := range queries {
		out[i].Proxy = queries[i].Proxy.Copy()
		round, err := decodeGetRoundDataResult(results[i].Success, results[i].ReturnData, queries[i].RoundID)
		if err != nil {
			out[i].Err = fmt.Errorf("chainlinkfeeds: decodeGetRoundDataBatch: queries[%d] (%s round %s): %w", i, &queries[i].Proxy, queries[i].RoundID, err)
			continue
		}
		out[i].Round = round
	}
	return out, nil
}

// EncodeFeedMetadata batches decimals, description and version for each proxy into one aggregate3 call, ordered decimals(0), description(0), version(0), decimals(1), ...
func EncodeFeedMetadata(proxies []types.Address, allowFailure bool) ([]byte, error) {
	if len(proxies) == 0 {
		return nil, fmt.Errorf("chainlinkfeeds: encodeFeedMetadata: %w: proxies is empty", bind.ErrInvalidRequest)
	}
	for i := range proxies {
		if proxies[i].IsZero() {
			return nil, fmt.Errorf("chainlinkfeeds: encodeFeedMetadata: %w: proxies[%d] is the zero address", bind.ErrInvalidRequest, i)
		}
	}

	decimals := EncodeDecimals()
	description := EncodeDescription()
	version := EncodeVersion()
	calls := make([]multicall3.Call3, 3*len(proxies))
	for i := range proxies {
		calls[3*i] = multicall3.NewCall3(&proxies[i], allowFailure, decimals)
		calls[3*i+1] = multicall3.NewCall3(&proxies[i], allowFailure, description)
		calls[3*i+2] = multicall3.NewCall3(&proxies[i], allowFailure, version)
	}

	data, err := multicall3.EncodeAggregate3(calls)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: encodeFeedMetadata: %w", err)
	}
	return data, nil
}

// DecodeFeedMetadata decodes the return data of EncodeFeedMetadata into one row per proxy in the same order, keeping each field's failure apart; pass the proxies that were encoded.
func DecodeFeedMetadata(proxies []types.Address, data []byte) ([]FeedMetadata, error) {
	results, err := multicall3.DecodeResults(data)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: decodeFeedMetadata: %w: %w", rpc.ErrInvalidResponse, err)
	}
	if len(results) != 3*len(proxies) {
		return nil, fmt.Errorf("chainlinkfeeds: decodeFeedMetadata: %w: expected %d results, got %d", rpc.ErrInvalidResponse, 3*len(proxies), len(results))
	}

	out := make([]FeedMetadata, len(proxies))
	for i := range proxies {
		out[i].Proxy = proxies[i].Copy()
		if d, err := decodeDecimalsResult(results[3*i].Success, results[3*i].ReturnData); err != nil {
			out[i].DecimalsErr = fmt.Errorf("chainlinkfeeds: decodeFeedMetadata: proxies[%d] (%s) decimals: %w", i, &proxies[i], err)
		} else {
			out[i].Decimals = d
		}
		if desc, err := decodeDescriptionResult(results[3*i+1].Success, results[3*i+1].ReturnData); err != nil {
			out[i].DescriptionErr = fmt.Errorf("chainlinkfeeds: decodeFeedMetadata: proxies[%d] (%s) description: %w", i, &proxies[i], err)
		} else {
			out[i].Description = desc
		}
		if v, err := decodeVersionResult(results[3*i+2].Success, results[3*i+2].ReturnData); err != nil {
			out[i].VersionErr = fmt.Errorf("chainlinkfeeds: decodeFeedMetadata: proxies[%d] (%s) version: %w", i, &proxies[i], err)
		} else {
			out[i].Version = v
		}
	}
	return out, nil
}

// decodeRoundResult decodes one latestRoundData result, mapping reverts like MapRevertError and a zero updatedAt to ErrNoDataPresent.
func decodeRoundResult(success bool, data []byte) (*RoundData, error) {
	if !success {
		return nil, revertError(data)
	}
	if len(data) != roundDataSize {
		return nil, fmt.Errorf("%w: latestRoundData returned %d bytes, want %d", rpc.ErrInvalidResponse, len(data), roundDataSize)
	}
	round, err := DecodeLatestRoundData(data)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", rpc.ErrInvalidResponse, err)
	}
	if ops.BigIsZero(round.UpdatedAt) {
		return nil, fmt.Errorf("%w: latest round has zero updatedAt", ErrNoDataPresent)
	}
	return round, nil
}

// decodeGetRoundDataResult decodes one getRoundData result like decodeRoundResult, plus ErrRoundMismatch when the roundId differs from roundID.
func decodeGetRoundDataResult(success bool, data []byte, roundID *big.Int) (*RoundData, error) {
	if !success {
		return nil, revertError(data)
	}
	if len(data) != roundDataSize {
		return nil, fmt.Errorf("%w: getRoundData returned %d bytes, want %d", rpc.ErrInvalidResponse, len(data), roundDataSize)
	}
	round, err := DecodeGetRoundData(data)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", rpc.ErrInvalidResponse, err)
	}
	if ops.BigIsZero(round.UpdatedAt) {
		return nil, fmt.Errorf("%w: round has zero updatedAt", ErrNoDataPresent)
	}
	if !ops.BigEq(round.RoundID, roundID) {
		return nil, fmt.Errorf("%w: got round %s", ErrRoundMismatch, round.RoundID)
	}
	return round, nil
}

// decodeDecimalsResult decodes one decimals result, mapping reverts like MapRevertError.
func decodeDecimalsResult(success bool, data []byte) (uint8, error) {
	if !success {
		return 0, revertError(data)
	}
	if len(data) != decimalsSize {
		return 0, fmt.Errorf("%w: decimals returned %d bytes, want %d", rpc.ErrInvalidResponse, len(data), decimalsSize)
	}
	d, err := DecodeDecimals(data)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", rpc.ErrInvalidResponse, err)
	}
	return d, nil
}

// decodeDescriptionResult decodes one description result, mapping reverts like MapRevertError.
func decodeDescriptionResult(success bool, data []byte) (string, error) {
	if !success {
		return "", revertError(data)
	}
	desc, err := DecodeDescription(data)
	if err != nil {
		return "", fmt.Errorf("%w: %w", rpc.ErrInvalidResponse, err)
	}
	return desc, nil
}

// decodeVersionResult decodes one version result, mapping reverts like MapRevertError.
func decodeVersionResult(success bool, data []byte) (*big.Int, error) {
	if !success {
		return nil, revertError(data)
	}
	if len(data) != versionSize {
		return nil, fmt.Errorf("%w: version returned %d bytes, want %d", rpc.ErrInvalidResponse, len(data), versionSize)
	}
	v, err := DecodeVersion(data)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", rpc.ErrInvalidResponse, err)
	}
	return v, nil
}

// revertError maps a failed inner call's revert data to ErrNoDataPresent or ErrReverted.
func revertError(data []byte) error {
	reason, err := abi.DecodeRevert(data)
	if err == nil && reason == reasonNoDataPresent {
		return fmt.Errorf("%w: reverted with %q", ErrNoDataPresent, reason)
	}
	return fmt.Errorf("%w: revert data %s", ErrReverted, abi.TruncateRevertData(data))
}

// MapRevertError maps an aggregator revert in err to ErrNoDataPresent or ErrReverted, passing other errors through unchanged.
func MapRevertError(err error) error {
	rpcErr, ok := errors.AsType[*rpc.ResponseError](err)
	if ok && rpcErr == nil {
		return nil
	}
	if !ok || !rpcErr.Reverted() {
		return err
	}

	data, ok := rpcErr.RevertData()
	if !ok {
		return fmt.Errorf("%w: %w", ErrReverted, err)
	}

	reason, decErr := abi.DecodeRevert(data)
	if decErr != nil {
		return fmt.Errorf("%w: %w", ErrReverted, err)
	}

	switch reason {
	case reasonNoDataPresent:
		return fmt.Errorf("%w: %w", ErrNoDataPresent, err)
	default:
		return fmt.Errorf("%w: %w", ErrReverted, err)
	}
}
