package merkl

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/ninja-protocol-labs/go-evmkit/bind"
	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/internal/testenv"
	"github.com/ninja-protocol-labs/go-evmkit/rpc"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	"github.com/ninja-protocol-labs/go-lib-cryptography/encoding"
)

type DistributorSuite struct {
	suite.Suite

	RPCURL              string
	Write               bool
	PrivateKeyHex       string
	DistributorHex      string
	ClaimerHex          string
	TokenHex            string
	OutsiderHex         string
	ClaimTxHex          string
	ClaimRootHex        string
	ProofHex            []string
	CumulativeAmount    string
	ClaimedBefore       string
	ClaimBlock          uint64
	ChainID             int
	Timeout             time.Duration
	ReceiptPollInterval time.Duration
	ReceiptTimeout      time.Duration
	LimitBuffer         uint64
	HelperLabel         string

	ctx    context.Context
	cancel context.CancelFunc

	client      rpc.Client
	d           *Distributor
	key         *types.PrivateKey
	actor       *types.Address
	helper      *types.Address
	distributor *types.Address
	claimer     *types.Address
	token       *types.Address
	outsider    *types.Address
	root        *types.Hash
	leaf        *ClaimLeaf
	cumulative  *big.Int
	before      *big.Int
	pinned      string
	after       string
	head        string
	headTime    uint64
}

func TestDistributorSuite(t *testing.T) {
	c := testenv.MustLoad(t, testenv.Mainnet, testenv.UnknownNetwork)
	m := c.Addresses.Protocol.Merkl
	if m.Distributor == "" {
		t.Skip("testenv: no Merkl Distributor configured for this network")
	}
	if c.Constant.ChainID != 8453 {
		t.Skip("testenv: the pinned Merkl claim is on Base")
	}

	suite.Run(t, &DistributorSuite{
		RPCURL:         c.RPCURL,
		Write:          c.ActorPrivateKeyHex != "",
		PrivateKeyHex:  c.ActorPrivateKeyHex,
		DistributorHex: m.Distributor,
		ClaimerHex:     "0x804528Cbf2D6d27f3B0b35BDDd7CBaFBE06e83BA",
		TokenHex:       "0x2c71f70e2Ec720AE061Ae7E0316fC9654d94f417",
		OutsiderHex:    "0x000000000000000000000000000000000000dEaD",
		ClaimTxHex:     "0x9f1221b5986b885b2f6c1147bee8e2793ffc2799e7c2f0a585a9f71cb36c248f",
		ClaimRootHex:   "0x4b71180d2c197c764795db3810e7f7a326774be7bec575197f883e34a19cb917",
		ProofHex: []string{
			"0x17bed8ed070f1361cfdb01481c8da6280e81816c128ebfed062f68d66e55e07a",
			"0x9500ea6dae0b59d39b0697301cc4c629650900e0238415e9feebeb43de3a7773",
			"0x6e71158c830bd6ecc405d24e78b043fc0c77da68627473779c1226b6647fc773",
			"0xac0e6681c89fcf098486558bb9877e0644960879590e33f25d590675c0381c29",
			"0xf1aadbde94c6a5c6b74d67d606aae93747331a81b3adae53000517ea9a160c98",
			"0x2d084c9d6a863bdbc7fa9d16f48b8a92d31c7f060bfd803e7a9e89ac3fd09309",
			"0x82688266a5ca3b2a02c349c558f960f1ae203cd70b2ceaa899e45f37faa28503",
			"0xec05dbbc94254336b2e01dfb49c2528c0f5f8623790472fea465966f9a339e6c",
			"0x808b178d11ad3948d10f31202a66eb4eafb36bfd63dfb939e66426505b034a77",
			"0x1b96026b5dcaab9151a46cf06201e881aa5e112088586a6ef4bb0eeaf0e0e4f2",
			"0x2c60f2d30a982afc0fbf0836c2528a9e0f5e2aea521b9a43001590d7c2c068b5",
			"0x72c172351ea87cf6201c46baef852aecd5d965b7995568a95d46505ebcd8039f",
			"0x22bc2e5950aabc8c916ae051847e8bc80e03c7001923212b95b5a37bb3618fd2",
			"0xa82babe78d4bdad52f6b6a840eb62f2b01aa12a0abca22e1be9363d13093e696",
			"0xc55fb166e4d895030875965b707870bf9a9c0cbfd6bcf3a27987972a7a6dd2ce",
			"0x211918eeb09b85663d758ff1ee831ba341749b8a2f4091ba8565e0ce8ed94682",
			"0x6881c465479a2c8dd9285fba1e51d72aba3de3d146bf2410893cf1fa49823836",
			"0xd6659e09815349a363dba1c4e712dc01277ca347935e6939cf275a62e6ca6c3b",
			"0x58e74c9bbca6557e50135dbfb7bedc11841aac4879df2b3567146c74ba6d7a8d",
			"0x71da09d86f8f2c97045f05cf6346b5f99cf3ed4fc8aa1b99f485fd15c65c1f60",
		},
		CumulativeAmount:    "8890748423144751199811",
		ClaimedBefore:       "8839770207370139577727",
		ClaimBlock:          76_814_798,
		ChainID:             c.Constant.ChainID,
		Timeout:             10 * time.Minute,
		ReceiptPollInterval: c.Constant.ReceiptPollInterval,
		ReceiptTimeout:      max(c.Constant.ReceiptTimeout, 3*time.Minute),
		LimitBuffer:         200,
		HelperLabel:         "merkl distributor operator helper",
	})
}

func (s *DistributorSuite) SetupSuite() {
	s.ctx, s.cancel = context.WithTimeout(s.T().Context(), s.Timeout)

	s.client = rpc.NewClient(s.RPCURL, rpc.WithRetry(5, rpc.ExponentialBackoff(500*time.Millisecond, 10*time.Second)))
	s.Require().NoError(bind.CheckChainID(s.ctx, s.client, uint64(s.ChainID)))
	s.d = NewDistributor(s.client)

	var err error
	s.distributor, err = types.NewAddressFromHex(s.DistributorHex)
	s.Require().NoError(err)
	s.claimer, err = types.NewAddressFromHex(s.ClaimerHex)
	s.Require().NoError(err)
	s.token, err = types.NewAddressFromHex(s.TokenHex)
	s.Require().NoError(err)
	s.outsider, err = types.NewAddressFromHex(s.OutsiderHex)
	s.Require().NoError(err)
	s.root, err = types.NewHashFromHex(s.ClaimRootHex)
	s.Require().NoError(err)
	proof := make([]types.Hash, len(s.ProofHex))
	for i := range s.ProofHex {
		h, err := types.NewHashFromHex(s.ProofHex[i])
		s.Require().NoError(err)
		proof[i] = *h
	}
	var ok bool
	s.cumulative, ok = new(big.Int).SetString(s.CumulativeAmount, 10)
	s.Require().True(ok)
	s.before, ok = new(big.Int).SetString(s.ClaimedBefore, 10)
	s.Require().True(ok)
	s.leaf = NewClaimLeaf(s.claimer, s.token, s.cumulative, proof)
	s.pinned = encoding.Hex.EncodeUint64(s.ClaimBlock - 1)
	s.after = encoding.Hex.EncodeUint64(s.ClaimBlock)

	var block core.Block
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetBlockByNumber("head", rpc.BlockTagLatest, false, &block)))
	s.head = encoding.Hex.EncodeUint64(block.Number)
	s.headTime = block.Timestamp
	if s.Write {
		s.key, err = types.NewPrivateKeyFromHex(s.PrivateKeyHex)
		s.Require().NoError(err)
		s.actor = core.PubkeyToAddress(s.key.PublicKey())
		helperKey, err := types.NewPrivateKeyFromBytes(core.Keccak256(append(s.key.Bytes(), []byte(s.HelperLabel)...)).Bytes())
		s.Require().NoError(err)
		s.helper = core.PubkeyToAddress(helperKey.PublicKey())
		return
	}
	s.helper = s.outsider
}

func (s *DistributorSuite) TearDownSuite() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *DistributorSuite) Test01TreeAndDisputeState() {
	at := bind.NewCallOptions().WithBlock(s.head)
	req := NewDistributorRequest(s.distributor)

	tree, err := s.d.GetTree(s.ctx, at, req)
	s.Require().NoError(err)
	s.Require().False(tree.MerkleRoot.IsZero())
	s.Require().True(tree.IPFSHash.IsZero())
	lastTree, err := s.d.GetLastTree(s.ctx, at, req)
	s.Require().NoError(err)
	root, err := s.d.GetMerkleRoot(s.ctx, at, req)
	s.Require().NoError(err)
	end, err := s.d.GetEndOfDisputePeriod(s.ctx, at, req)
	s.Require().NoError(err)
	disputer, err := s.d.GetDisputer(s.ctx, at, req)
	s.Require().NoError(err)
	if s.headTime >= end && disputer.IsZero() {
		s.Require().True(root.Equal(tree.MerkleRoot))
	} else {
		s.Require().True(root.Equal(lastTree.MerkleRoot))
	}
	epoch, err := s.d.GetEpochDuration(s.ctx, at, req)
	s.Require().NoError(err)
	s.Require().Equal(uint32(3_600), epoch)
	s.Require().Zero(end % uint64(epoch))
	period, err := s.d.GetDisputePeriod(s.ctx, at, req)
	s.Require().NoError(err)
	s.Require().Positive(period)

	s.T().Logf("Distributor %s Test01TreeAndDisputeState Result", s.distributor)
	s.T().Logf("\tRoot %s (tree %s, last %s), dispute ends %d at head time %d, period %d epochs of %ds, disputer %s", root, tree.MerkleRoot, lastTree.MerkleRoot, end, s.headTime, period, epoch, disputer)
}

func (s *DistributorSuite) Test02ProofVerifiesAgainstPinnedRoot() {
	at := bind.NewCallOptions().WithBlock(s.pinned)

	root, err := s.d.GetMerkleRoot(s.ctx, at, NewDistributorRequest(s.distributor))
	s.Require().NoError(err)
	s.Require().True(root.Equal(s.root))
	valid, err := s.leaf.Verify(root)
	s.Require().NoError(err)
	s.Require().True(valid)

	claimed, err := s.d.GetClaimed(s.ctx, at, NewUserTokenRequest(s.distributor, s.claimer, s.token))
	s.Require().NoError(err)
	s.Require().Zero(claimed.Amount.Cmp(s.before))
	s.Require().False(claimed.MerkleRoot.Equal(root))
	claimable, err := Claimable(s.cumulative, claimed.Amount)
	s.Require().NoError(err)
	s.Require().Equal("50978215774611622084", claimable.String())

	stale := NewClaimLeaf(s.claimer, s.token, s.before, s.leaf.Proof)
	valid, err = stale.Verify(root)
	s.Require().NoError(err)
	s.Require().False(valid)

	s.T().Logf("Distributor %s Test02ProofVerifiesAgainstPinnedRoot Result", s.distributor)
	s.T().Logf("\tAt block %s the %d-step proof of %s for %s meets root %s, claimed %s, claimable %s", s.pinned, len(s.leaf.Proof), s.claimer, s.cumulative, root, claimed.Amount, claimable)
}

func (s *DistributorSuite) Test03CallClaimMatchesTheRealClaim() {
	s.Require().NoError(s.d.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.claimer).WithBlock(s.pinned), NewClaimRequest(s.distributor, []ClaimLeaf{*s.leaf})))

	var receipt core.Receipt
	s.Require().NoError(s.client.Call(s.ctx, rpc.ETHGetTransactionReceipt("claim", s.ClaimTxHex, &receipt)))
	s.Require().True(receipt.Status)
	s.Require().Equal(s.ClaimBlock, receipt.BlockNumber)
	claims, err := ExtractClaims(receipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(claims, 1)
	s.Require().True(claims[0].Contract.Equal(s.distributor))
	s.Require().True(claims[0].User.Equal(s.claimer))
	s.Require().True(claims[0].Token.Equal(s.token))
	claimable, err := Claimable(s.cumulative, s.before)
	s.Require().NoError(err)
	s.Require().Zero(claims[0].Amount.Cmp(claimable))

	claimed, err := s.d.GetClaimed(s.ctx, bind.NewCallOptions().WithBlock(s.after), NewUserTokenRequest(s.distributor, s.claimer, s.token))
	s.Require().NoError(err)
	s.Require().Zero(claimed.Amount.Cmp(s.cumulative))
	s.Require().True(claimed.MerkleRoot.Equal(s.root))

	s.T().Logf("Distributor %s Test03CallClaimMatchesTheRealClaim Result", s.distributor)
	s.T().Logf("\tSimulated claim at block %s succeeds, tx %s paid %s and stored %s at %d", s.pinned, s.ClaimTxHex, claims[0].Amount, claimed.Amount, claimed.Timestamp)
}

func (s *DistributorSuite) Test04ClaimedLeafIsANoOp() {
	at := bind.NewCallOptions().WithFrom(s.claimer).WithBlock(s.after)

	root, err := s.d.GetMerkleRoot(s.ctx, at, NewDistributorRequest(s.distributor))
	s.Require().NoError(err)
	s.Require().True(root.Equal(s.root))
	claimed, err := s.d.GetClaimed(s.ctx, at, NewUserTokenRequest(s.distributor, s.claimer, s.token))
	s.Require().NoError(err)
	claimable, err := Claimable(s.cumulative, claimed.Amount)
	s.Require().NoError(err)
	s.Require().Zero(claimable.Sign())
	s.Require().NoError(s.d.CallClaim(s.ctx, at, NewClaimRequest(s.distributor, []ClaimLeaf{*s.leaf})))

	s.T().Logf("Distributor %s Test04ClaimedLeafIsANoOp Result", s.distributor)
	s.T().Logf("\tAt block %s the same leaf claims %s and the simulation still succeeds without a transfer", s.after, claimable)
}

func (s *DistributorSuite) Test05RevertsMapToSentinels() {
	tampered := NewClaimLeaf(s.claimer, s.token, new(big.Int).Add(s.cumulative, big.NewInt(1)), s.leaf.Proof)
	err := s.d.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.claimer).WithBlock(s.pinned), NewClaimRequest(s.distributor, []ClaimLeaf{*tampered}))
	s.Require().ErrorIs(err, ErrInvalidProof)

	err = s.d.CallClaim(s.ctx, bind.NewCallOptions().WithFrom(s.outsider).WithBlock(s.pinned), NewClaimRequest(s.distributor, []ClaimLeaf{*s.leaf}))
	s.Require().ErrorIs(err, ErrNotWhitelisted)

	err = s.d.CallToggleOperator(s.ctx, bind.NewCallOptions().WithFrom(s.outsider).WithBlock(s.head), NewOperatorRequest(s.distributor, s.claimer, s.outsider))
	s.Require().ErrorIs(err, ErrNotTrusted)

	s.T().Logf("Distributor %s Test05RevertsMapToSentinels Result", s.distributor)
	s.T().Logf("\tA tampered amount, a claim by %s for another user and a foreign toggleOperator map to %v, %v and %v", s.outsider, ErrInvalidProof, ErrNotWhitelisted, ErrNotTrusted)
}

func (s *DistributorSuite) Test06ToggleOperatorGrantAndRevoke() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}

	req := NewOperatorRequest(s.distributor, s.actor, s.helper)
	s.Require().NoError(s.d.CallToggleOperator(s.ctx, bind.NewCallOptions().WithFrom(s.actor), req))
	isOperator, err := s.d.IsOperator(s.ctx, nil, req)
	s.Require().NoError(err)
	s.Require().False(isOperator)

	grant, err := s.d.ToggleOperator(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	grantHash, err := grant.Hash()
	s.Require().NoError(err)
	grantReceipt, err := tx.WaitForReceipt(s.ctx, s.client, grantHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(grantReceipt.Status, "toggleOperator grant transaction reverted")
	granted, err := ExtractOperatorToggles(grantReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(granted, 1)
	s.Require().True(granted[0].Contract.Equal(s.distributor))
	s.Require().True(granted[0].User.Equal(s.actor))
	s.Require().True(granted[0].Operator.Equal(s.helper))
	s.Require().True(granted[0].IsWhitelisted)
	isOperator, err = s.d.IsOperator(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(grantReceipt.BlockNumber)), req)
	s.Require().NoError(err)
	s.Require().True(isOperator)

	revoke, err := s.d.ToggleOperator(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), req)
	s.Require().NoError(err)
	revokeHash, err := revoke.Hash()
	s.Require().NoError(err)
	revokeReceipt, err := tx.WaitForReceipt(s.ctx, s.client, revokeHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(revokeReceipt.Status, "toggleOperator revoke transaction reverted")
	revoked, err := ExtractOperatorToggles(revokeReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(revoked, 1)
	s.Require().False(revoked[0].IsWhitelisted)
	isOperator, err = s.d.IsOperator(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(revokeReceipt.BlockNumber)), req)
	s.Require().NoError(err)
	s.Require().False(isOperator)

	s.T().Logf("Distributor %s Test06ToggleOperatorGrantAndRevoke Result", s.distributor)
	s.T().Logf("\tGrant tx: %s (block %d), revoke tx: %s (block %d), operator %s", grantHash, grantReceipt.BlockNumber, revokeHash, revokeReceipt.BlockNumber, s.helper)
}

func (s *DistributorSuite) Test07SetClaimRecipientAndClear() {
	if !s.Write {
		s.T().Skip("testenv: no actor key, so the suite does not send transactions")
	}

	read := NewUserTokenRequest(s.distributor, s.actor, s.token)
	recipient, err := s.d.GetClaimRecipient(s.ctx, nil, read)
	s.Require().NoError(err)
	s.Require().True(recipient.IsZero())
	set := NewSetClaimRecipientRequest(s.distributor, s.helper, s.token)
	s.Require().NoError(s.d.CallSetClaimRecipient(s.ctx, bind.NewCallOptions().WithFrom(s.actor), set))

	setTx, err := s.d.SetClaimRecipient(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), set)
	s.Require().NoError(err)
	setHash, err := setTx.Hash()
	s.Require().NoError(err)
	setReceipt, err := tx.WaitForReceipt(s.ctx, s.client, setHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(setReceipt.Status, "setClaimRecipient transaction reverted")
	updates, err := ExtractClaimRecipientUpdates(setReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Contract.Equal(s.distributor))
	s.Require().True(updates[0].User.Equal(s.actor))
	s.Require().True(updates[0].Token.Equal(s.token))
	s.Require().True(updates[0].Recipient.Equal(s.helper))
	recipient, err = s.d.GetClaimRecipient(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(setReceipt.BlockNumber)), read)
	s.Require().NoError(err)
	s.Require().True(recipient.Equal(s.helper))

	clearTx, err := s.d.SetClaimRecipient(s.ctx, bind.NewTransactOptions(s.key, tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil).WithGasLimitBuffer(s.LimitBuffer)), NewSetClaimRecipientRequest(s.distributor, types.ZeroAddress(), s.token))
	s.Require().NoError(err)
	clearHash, err := clearTx.Hash()
	s.Require().NoError(err)
	clearReceipt, err := tx.WaitForReceipt(s.ctx, s.client, clearHash, s.ReceiptPollInterval, s.ReceiptTimeout)
	s.Require().NoError(err)
	s.Require().True(clearReceipt.Status, "setClaimRecipient clear transaction reverted")
	updates, err = ExtractClaimRecipientUpdates(clearReceipt.Logs)
	s.Require().NoError(err)
	s.Require().Len(updates, 1)
	s.Require().True(updates[0].Recipient.IsZero())
	recipient, err = s.d.GetClaimRecipient(s.ctx, bind.NewCallOptions().WithBlock(encoding.Hex.EncodeUint64(clearReceipt.BlockNumber)), read)
	s.Require().NoError(err)
	s.Require().True(recipient.IsZero())

	s.T().Logf("Distributor %s Test07SetClaimRecipientAndClear Result", s.distributor)
	s.T().Logf("\tSet tx: %s (block %d), clear tx: %s (block %d), recipient %s for token %s", setHash, setReceipt.BlockNumber, clearHash, clearReceipt.BlockNumber, s.helper, s.token)
}
