package keeper

import (
	"context"

	"mytokenchain/x/tokenfactory/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) SetMinter(ctx context.Context, msg *types.MsgSetMinter) (*types.MsgSetMinterResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Admin); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message

	return &types.MsgSetMinterResponse{}, nil
}
