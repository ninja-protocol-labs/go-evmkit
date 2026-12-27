package feeds

import (
	"fmt"
	"math/big"
	"slices"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core/ops"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
)

// DecimalsRequest is decimals()'s input on Contract.
type DecimalsRequest struct {
	Contract *types.Address
}

func NewDecimalsRequest(contract *types.Address) *DecimalsRequest {
	return &DecimalsRequest{
		Contract: contract,
	}
}

func (r *DecimalsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// DescriptionRequest is description()'s input on Contract.
type DescriptionRequest struct {
	Contract *types.Address
}

func NewDescriptionRequest(contract *types.Address) *DescriptionRequest {
	return &DescriptionRequest{
		Contract: contract,
	}
}

func (r *DescriptionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// VersionRequest is version()'s input on Contract.
type VersionRequest struct {
	Contract *types.Address
}

func NewVersionRequest(contract *types.Address) *VersionRequest {
	return &VersionRequest{
		Contract: contract,
	}
}

func (r *VersionRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// GetRoundDataRequest is getRoundData(roundId)'s input on Contract, where on a proxy RoundID is phaseId<<64 | aggregatorRoundId.
type GetRoundDataRequest struct {
	Contract *types.Address
	RoundID  *big.Int
}

func NewGetRoundDataRequest(contract *types.Address, roundID *big.Int) *GetRoundDataRequest {
	return &GetRoundDataRequest{
		Contract: contract,
		RoundID:  roundID,
	}
}

func (r *GetRoundDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return validateRoundID(r.RoundID)
}

// validateRoundID rejects a roundId that is nil, negative or wider than uint80.
func validateRoundID(roundID *big.Int) error {
	if roundID == nil {
		return fmt.Errorf("%w: roundId is nil", bind.ErrInvalidRequest)
	}

	if ops.BigIsNegative(roundID) {
		return fmt.Errorf("%w: roundId is negative", bind.ErrInvalidRequest)
	}

	if !ops.IsUint(roundID, 80) {
		return fmt.Errorf("%w: roundId exceeds uint80", bind.ErrInvalidRequest)
	}

	return nil
}

// LatestRoundDataRequest is latestRoundData()'s input on Contract.
type LatestRoundDataRequest struct {
	Contract *types.Address
}

func NewLatestRoundDataRequest(contract *types.Address) *LatestRoundDataRequest {
	return &LatestRoundDataRequest{
		Contract: contract,
	}
}

func (r *LatestRoundDataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// RoundData mirrors getRoundData/latestRoundData's returns, with Answer scaled by decimals() and AnsweredInRound deprecated upstream.
type RoundData struct {
	RoundID         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}

func NewRoundData(roundID, answer, startedAt, updatedAt, answeredInRound *big.Int) *RoundData {
	return &RoundData{
		RoundID:         roundID,
		Answer:          answer,
		StartedAt:       startedAt,
		UpdatedAt:       updatedAt,
		AnsweredInRound: answeredInRound,
	}
}

// Copy returns a RoundData whose numbers share no memory with r, or nil for a nil r.
func (r *RoundData) Copy() *RoundData {
	if r == nil {
		return nil
	}
	return NewRoundData(ops.BigCopy(r.RoundID), ops.BigCopy(r.Answer), ops.BigCopy(r.StartedAt), ops.BigCopy(r.UpdatedAt), ops.BigCopy(r.AnsweredInRound))
}

// Price pairs a feed's raw round with the decimals its Answer is scaled by; it reports what the feed said, not whether it is fresh or positive.
// Round is shared with the decoded result, so Copy it before keeping or editing it.
type Price struct {
	Round    *RoundData
	Decimals uint8
}

// NewPrice checks round and returns a Price that borrows it, with ErrNoDataPresent for a zero UpdatedAt; round and decimals must come from the same proxy.
func NewPrice(round *RoundData, decimals uint8) (*Price, error) {
	if round == nil {
		return nil, fmt.Errorf("chainlinkfeeds: newPrice: %w: round is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsInt(round.Answer, 256) {
		return nil, fmt.Errorf("chainlinkfeeds: newPrice: %w: answer is nil or not an int256", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(round.UpdatedAt, 256) {
		return nil, fmt.Errorf("chainlinkfeeds: newPrice: %w: updatedAt is nil or not a uint256", bind.ErrInvalidRequest)
	}
	if ops.BigIsZero(round.UpdatedAt) {
		return nil, fmt.Errorf("chainlinkfeeds: newPrice: %w: round has zero updatedAt", ErrNoDataPresent)
	}
	return &Price{
		Round:    round,
		Decimals: decimals,
	}, nil
}

// Copy returns a Price with its own copy of the round, for caches that must not follow later edits to the round it borrowed, or nil for a nil p.
func (p *Price) Copy() *Price {
	if p == nil {
		return nil
	}
	return &Price{
		Round:    p.Round.Copy(),
		Decimals: p.Decimals,
	}
}

// Rat returns a new Answer / 10^Decimals, keeping the sign, from the round as it is now without rechecking UpdatedAt, freshness or sign.
func (p *Price) Rat() (*big.Rat, error) {
	if p == nil || p.Round == nil {
		return nil, fmt.Errorf("chainlinkfeeds: price: %w: price or round is nil", bind.ErrInvalidRequest)
	}
	r, err := ops.ToRat(p.Round.Answer, p.Decimals)
	if err != nil {
		return nil, fmt.Errorf("chainlinkfeeds: price: %w", err)
	}
	return r, nil
}

// DecimalString returns Answer / 10^Decimals as an exact decimal string with trailing fraction zeros removed and no unit, from the round as it is now without rechecking UpdatedAt, freshness or sign.
func (p *Price) DecimalString() (string, error) {
	if p == nil || p.Round == nil {
		return "", fmt.Errorf("chainlinkfeeds: price: %w: price or round is nil", bind.ErrInvalidRequest)
	}
	s, err := ops.FormatUnits(p.Round.Answer, p.Decimals)
	if err != nil {
		return "", fmt.Errorf("chainlinkfeeds: price: %w", err)
	}
	return s, nil
}

// SequencerStatus interprets an L2 Sequencer Uptime Feed round: Answer 0 is up, 1 is down, and StartedAt is when that status began; grace policy stays with the caller.
// Round is shared with the decoded result, so Copy it before keeping or editing it.
type SequencerStatus struct {
	Round *RoundData
}

// NewSequencerStatus checks round and returns a SequencerStatus that borrows it, with ErrUnknownSequencerStatus for an answer other than 0 or 1 and ErrSequencerNotInitialized for a zero StartedAt.
func NewSequencerStatus(round *RoundData) (*SequencerStatus, error) {
	if round == nil {
		return nil, fmt.Errorf("chainlinkfeeds: newSequencerStatus: %w: round is nil", bind.ErrInvalidRequest)
	}
	if round.Answer == nil {
		return nil, fmt.Errorf("chainlinkfeeds: newSequencerStatus: %w: answer is nil", bind.ErrInvalidRequest)
	}
	if !ops.IsUint(round.StartedAt, 256) {
		return nil, fmt.Errorf("chainlinkfeeds: newSequencerStatus: %w: startedAt is nil or not a uint256", bind.ErrInvalidRequest)
	}
	if !ops.BigIsZero(round.Answer) && !ops.BigEq(round.Answer, big.NewInt(1)) {
		return nil, fmt.Errorf("chainlinkfeeds: newSequencerStatus: %w: answer %s", ErrUnknownSequencerStatus, round.Answer)
	}
	if ops.BigIsZero(round.StartedAt) {
		return nil, fmt.Errorf("chainlinkfeeds: newSequencerStatus: %w: startedAt is zero", ErrSequencerNotInitialized)
	}
	return &SequencerStatus{
		Round: round,
	}, nil
}

// Up reports whether the sequencer is up, that is Answer is 0.
func (s *SequencerStatus) Up() bool {
	return s != nil && s.Round != nil && s.Round.Answer != nil && ops.BigIsZero(s.Round.Answer)
}

// Ready reports whether the sequencer is up, StartedAt is set, and now is more than grace seconds past StartedAt, matching Chainlink's reference check; use the block timestamp for now.
func (s *SequencerStatus) Ready(now, grace uint64) bool {
	if !s.Up() || !ops.BigIsPositive(s.Round.StartedAt) {
		return false
	}
	return ops.BigGt(ops.BigFromUint(now), ops.BigAdd(s.Round.StartedAt, ops.BigFromUint(grace)))
}

// SequencerStatusRequest is SequencerStatus's input: the sequencer uptime feed proxy at Contract.
type SequencerStatusRequest struct {
	Contract *types.Address
}

func NewSequencerStatusRequest(contract *types.Address) *SequencerStatusRequest {
	return &SequencerStatusRequest{
		Contract: contract,
	}
}

func (r *SequencerStatusRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PriceResult is one proxy's row in DecodePrices: exactly one of Price and Err is set.
type PriceResult struct {
	Proxy *types.Address
	Price *Price
	Err   error
}

// RoundResult is one proxy's row in DecodeLatestRoundDataBatch or DecodeGetRoundDataBatch: exactly one of Round and Err is set.
type RoundResult struct {
	Proxy *types.Address
	Round *RoundData
	Err   error
}

// FeedMetadata is one proxy's row in DecodeFeedMetadata; each field is valid only when its Err is nil, so a missing description never hides the decimals.
type FeedMetadata struct {
	Proxy          *types.Address
	Decimals       uint8
	DecimalsErr    error
	Description    string
	DescriptionErr error
	Version        *big.Int
	VersionErr     error
}

// FeedMetadataRequest is FeedMetadata's input: Proxies read through Multicall3 at Multicall.
type FeedMetadataRequest struct {
	Multicall    *types.Address
	Proxies      []types.Address
	AllowFailure bool
}

// NewFeedMetadataRequest returns a FeedMetadataRequest holding its own copy of proxies but sharing multicall; do not edit it while a call uses it.
func NewFeedMetadataRequest(multicall *types.Address, proxies []types.Address, allowFailure bool) *FeedMetadataRequest {
	return &FeedMetadataRequest{
		Multicall:    multicall,
		Proxies:      slices.Clone(proxies),
		AllowFailure: allowFailure,
	}
}

func (r *FeedMetadataRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Multicall == nil {
		return fmt.Errorf("%w: multicall is nil", bind.ErrInvalidRequest)
	}
	if r.Multicall.IsZero() {
		return fmt.Errorf("%w: multicall is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Proxies) == 0 {
		return fmt.Errorf("%w: proxies is empty", bind.ErrInvalidRequest)
	}

	for i := range r.Proxies {
		if r.Proxies[i].IsZero() {
			return fmt.Errorf("%w: proxies[%d] is the zero address", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// PricesRequest is Prices' input: Proxies read through Multicall3 at Multicall.
type PricesRequest struct {
	Multicall    *types.Address
	Proxies      []types.Address
	AllowFailure bool
}

// NewPricesRequest returns a PricesRequest holding its own copy of proxies but sharing multicall, so later edits to the caller's slice do not shift the rows.
func NewPricesRequest(multicall *types.Address, proxies []types.Address, allowFailure bool) *PricesRequest {
	return &PricesRequest{
		Multicall:    multicall,
		Proxies:      slices.Clone(proxies),
		AllowFailure: allowFailure,
	}
}

func (r *PricesRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Multicall == nil {
		return fmt.Errorf("%w: multicall is nil", bind.ErrInvalidRequest)
	}
	if r.Multicall.IsZero() {
		return fmt.Errorf("%w: multicall is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Proxies) == 0 {
		return fmt.Errorf("%w: proxies is empty", bind.ErrInvalidRequest)
	}

	for i := range r.Proxies {
		if r.Proxies[i].IsZero() {
			return fmt.Errorf("%w: proxies[%d] is the zero address", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// LatestRoundDataBatchRequest is LatestRoundDataBatch's input: Proxies read through Multicall3 at Multicall.
type LatestRoundDataBatchRequest struct {
	Multicall    *types.Address
	Proxies      []types.Address
	AllowFailure bool
}

// NewLatestRoundDataBatchRequest returns a LatestRoundDataBatchRequest holding its own copy of proxies but sharing multicall; do not edit it while a call uses it.
func NewLatestRoundDataBatchRequest(multicall *types.Address, proxies []types.Address, allowFailure bool) *LatestRoundDataBatchRequest {
	return &LatestRoundDataBatchRequest{
		Multicall:    multicall,
		Proxies:      slices.Clone(proxies),
		AllowFailure: allowFailure,
	}
}

func (r *LatestRoundDataBatchRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Multicall == nil {
		return fmt.Errorf("%w: multicall is nil", bind.ErrInvalidRequest)
	}
	if r.Multicall.IsZero() {
		return fmt.Errorf("%w: multicall is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Proxies) == 0 {
		return fmt.Errorf("%w: proxies is empty", bind.ErrInvalidRequest)
	}

	for i := range r.Proxies {
		if r.Proxies[i].IsZero() {
			return fmt.Errorf("%w: proxies[%d] is the zero address", bind.ErrInvalidRequest, i)
		}
	}

	return nil
}

// RoundQuery is one getRoundData(RoundID) read on Proxy, where RoundID is phaseId<<64 | aggregatorRoundId.
type RoundQuery struct {
	Proxy   types.Address
	RoundID *big.Int
}

// NewRoundQuery returns a RoundQuery holding its own copies of proxy and roundID.
func NewRoundQuery(proxy *types.Address, roundID *big.Int) RoundQuery {
	q := RoundQuery{RoundID: ops.BigCopy(roundID)}
	if proxy != nil {
		q.Proxy = *proxy
	}
	return q
}

// Copy returns a RoundQuery that shares no memory with q.
func (q RoundQuery) Copy() RoundQuery {
	return RoundQuery{Proxy: q.Proxy, RoundID: ops.BigCopy(q.RoundID)}
}

func (q RoundQuery) Validate() error {
	if q.Proxy.IsZero() {
		return fmt.Errorf("%w: proxy is the zero address", bind.ErrInvalidRequest)
	}

	return validateRoundID(q.RoundID)
}

// GetRoundDataBatchRequest is GetRoundDataBatch's input: Queries read through Multicall3 at Multicall.
type GetRoundDataBatchRequest struct {
	Multicall    *types.Address
	Queries      []RoundQuery
	AllowFailure bool
}

// NewGetRoundDataBatchRequest returns a GetRoundDataBatchRequest holding its own deep copy of queries but sharing multicall; do not edit it while a call uses it.
func NewGetRoundDataBatchRequest(multicall *types.Address, queries []RoundQuery, allowFailure bool) *GetRoundDataBatchRequest {
	var copied []RoundQuery
	if queries != nil {
		copied = make([]RoundQuery, len(queries))
		for i := range queries {
			copied[i] = queries[i].Copy()
		}
	}
	return &GetRoundDataBatchRequest{
		Multicall:    multicall,
		Queries:      copied,
		AllowFailure: allowFailure,
	}
}

func (r *GetRoundDataBatchRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Multicall == nil {
		return fmt.Errorf("%w: multicall is nil", bind.ErrInvalidRequest)
	}
	if r.Multicall.IsZero() {
		return fmt.Errorf("%w: multicall is the zero address", bind.ErrInvalidRequest)
	}

	if len(r.Queries) == 0 {
		return fmt.Errorf("%w: queries is empty", bind.ErrInvalidRequest)
	}

	for i := range r.Queries {
		if err := r.Queries[i].Validate(); err != nil {
			return fmt.Errorf("queries[%d]: %w", i, err)
		}
	}

	return nil
}

// PhaseRoundID returns the proxy roundId phaseID<<64 | aggregatorRoundID that AggregatorProxy hands out.
func PhaseRoundID(phaseID uint16, aggregatorRoundID uint64) *big.Int {
	id := new(big.Int).Lsh(ops.BigFromUint(phaseID), phaseOffset)
	return id.Or(id, ops.BigFromUint(aggregatorRoundID))
}

// SplitRoundID splits a proxy roundId into its phase and the round inside that phase's aggregator.
func SplitRoundID(roundID *big.Int) (uint16, uint64, error) {
	if err := validateRoundID(roundID); err != nil {
		return 0, 0, fmt.Errorf("chainlinkfeeds: splitRoundId: %w", err)
	}

	phase := new(big.Int).Rsh(roundID, phaseOffset)
	round := new(big.Int).And(roundID, ops.MaxUint(phaseOffset))
	return uint16(phase.Uint64()), round.Uint64(), nil
}

// AggregatorRequest is aggregator()'s input on the proxy Contract.
type AggregatorRequest struct {
	Contract *types.Address
}

func NewAggregatorRequest(contract *types.Address) *AggregatorRequest {
	return &AggregatorRequest{
		Contract: contract,
	}
}

func (r *AggregatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PhaseIDRequest is phaseId()'s input on the proxy Contract.
type PhaseIDRequest struct {
	Contract *types.Address
}

func NewPhaseIDRequest(contract *types.Address) *PhaseIDRequest {
	return &PhaseIDRequest{
		Contract: contract,
	}
}

func (r *PhaseIDRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// PhaseAggregatorsRequest is phaseAggregators(phaseId)'s input on the proxy Contract.
type PhaseAggregatorsRequest struct {
	Contract *types.Address
	PhaseID  uint16
}

func NewPhaseAggregatorsRequest(contract *types.Address, phaseID uint16) *PhaseAggregatorsRequest {
	return &PhaseAggregatorsRequest{
		Contract: contract,
		PhaseID:  phaseID,
	}
}

func (r *PhaseAggregatorsRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}

// ProposedAggregatorRequest is proposedAggregator()'s input on the proxy Contract.
type ProposedAggregatorRequest struct {
	Contract *types.Address
}

func NewProposedAggregatorRequest(contract *types.Address) *ProposedAggregatorRequest {
	return &ProposedAggregatorRequest{
		Contract: contract,
	}
}

func (r *ProposedAggregatorRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("%w: request is nil", bind.ErrInvalidRequest)
	}

	if r.Contract == nil {
		return fmt.Errorf("%w: contract is nil", bind.ErrInvalidRequest)
	}

	return nil
}
