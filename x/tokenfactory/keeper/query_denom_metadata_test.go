package keeper_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mytokenchain/x/tokenfactory/keeper"
	"mytokenchain/x/tokenfactory/types"
)

func createNDenomMetadata(keeper keeper.Keeper, ctx context.Context, n int) []types.DenomMetadata {
	items := make([]types.DenomMetadata, n)
	for i := range items {
		items[i].Denom = strconv.Itoa(i)
		items[i].Description = strconv.Itoa(i)
		items[i].Ticker = strconv.Itoa(i)
		items[i].Precision = uint64(i)
		items[i].MaxSupply = strconv.Itoa(i)
		items[i].CurrentSupply = strconv.Itoa(i)
		items[i].Admin = strconv.Itoa(i)
		items[i].Minters = []string{`abc` + strconv.Itoa(i), `xyz` + strconv.Itoa(i)}
		items[i].Burners = []string{`abc` + strconv.Itoa(i), `xyz` + strconv.Itoa(i)}
		_ = keeper.DenomMetadata.Set(ctx, items[i].Denom, items[i])
	}
	return items
}

func TestDenomMetadataQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNDenomMetadata(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetDenomMetadataRequest
		response *types.QueryGetDenomMetadataResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetDenomMetadataRequest{
				Denom: msgs[0].Denom,
			},
			response: &types.QueryGetDenomMetadataResponse{DenomMetadata: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetDenomMetadataRequest{
				Denom: msgs[1].Denom,
			},
			response: &types.QueryGetDenomMetadataResponse{DenomMetadata: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetDenomMetadataRequest{
				Denom: strconv.Itoa(100000),
			},
			err: status.Error(codes.NotFound, "not found"),
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := qs.GetDenomMetadata(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestDenomMetadataQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNDenomMetadata(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllDenomMetadataRequest {
		return &types.QueryAllDenomMetadataRequest{
			Pagination: &query.PageRequest{
				Key:        next,
				Offset:     offset,
				Limit:      limit,
				CountTotal: total,
			},
		}
	}
	t.Run("ByOffset", func(t *testing.T) {
		step := 2
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListDenomMetadata(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.DenomMetadata), step)
			require.Subset(t, msgs, resp.DenomMetadata)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListDenomMetadata(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.DenomMetadata), step)
			require.Subset(t, msgs, resp.DenomMetadata)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListDenomMetadata(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.DenomMetadata)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListDenomMetadata(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
