package keeper

import (
	"context"

	"mytokenchain/x/tokenfactory/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) Burn(ctx context.Context, msg *types.MsgBurn) (*types.MsgBurnResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Burner); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message

	return &types.MsgBurnResponse{}, nil
}
