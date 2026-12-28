package tx_test

import (
	"math/big"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ninja-protocol-labs/go-evmkit/core"
	"github.com/ninja-protocol-labs/go-evmkit/core/types"
	"github.com/ninja-protocol-labs/go-evmkit/rpc/mocks"
	"github.com/ninja-protocol-labs/go-evmkit/tx"
	txmocks "github.com/ninja-protocol-labs/go-evmkit/tx/mocks"
)

func TestSignRejectsBuilderReturningNoTransaction(t *testing.T) {
	key, err := types.NewPrivateKeyFromBig(big.NewInt(0xa11ce))
	require.NoError(t, err)
	cfg := tx.NewDynamicFeeTxConfigurator(nil, nil, nil, nil)
	var typedNil *core.DynamicFeeTx
	for _, built := range []core.Transaction{nil, typedNil} {
		b := txmocks.NewBuilder(t)
		b.EXPECT().Build(mock.Anything, mock.Anything, mock.Anything).Return(built, nil).Once()
		signed, err := tx.Sign(t.Context(), mocks.NewClient(t), b, cfg, key)
		require.ErrorContains(t, err, "tx: sign: builder *mocks.Builder returned no transaction and no error")
		require.Nil(t, signed)
	}
}
