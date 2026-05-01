package keeper

import (
	"context"
	"errors"

	"mytokenchain/x/tokenfactory/types"

	"cosmossdk.io/collections"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListDenomMetadata(ctx context.Context, req *types.QueryAllDenomMetadataRequest) (*types.QueryAllDenomMetadataResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	denomMetadatas, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.DenomMetadata,
		req.Pagination,
		func(_ string, value types.DenomMetadata) (types.DenomMetadata, error) {
			return value, nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllDenomMetadataResponse{DenomMetadata: denomMetadatas, Pagination: pageRes}, nil
}

func (q queryServer) GetDenomMetadata(ctx context.Context, req *types.QueryGetDenomMetadataRequest) (*types.QueryGetDenomMetadataResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, err := q.k.DenomMetadata.Get(ctx, req.Denom)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetDenomMetadataResponse{DenomMetadata: val}, nil
}
