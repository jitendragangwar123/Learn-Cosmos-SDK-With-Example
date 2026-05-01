package keeper

import (
	"context"

	"mytokenchain/x/tokenfactory/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) CreateDenom(ctx context.Context, msg *types.MsgCreateDenom) (*types.MsgCreateDenomResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Owner); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message

	return &types.MsgCreateDenomResponse{}, nil
}
