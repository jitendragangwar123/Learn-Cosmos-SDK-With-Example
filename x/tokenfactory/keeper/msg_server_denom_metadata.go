package keeper

import (
	"context"
	"errors"
	"fmt"

	"mytokenchain/x/tokenfactory/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreateDenomMetadata(ctx context.Context, msg *types.MsgCreateDenomMetadata) (*types.MsgCreateDenomMetadataResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Check if the value already exists
	ok, err := k.DenomMetadata.Has(ctx, msg.Denom)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	} else if ok {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "index already set")
	}

	var denomMetadata = types.DenomMetadata{
		Creator:       msg.Creator,
		Denom:         msg.Denom,
		Description:   msg.Description,
		Ticker:        msg.Ticker,
		Precision:     msg.Precision,
		MaxSupply:     msg.MaxSupply,
		CurrentSupply: msg.CurrentSupply,
		Admin:         msg.Admin,
		Minters:       msg.Minters,
		Burners:       msg.Burners,
	}

	if err := k.DenomMetadata.Set(ctx, denomMetadata.Denom, denomMetadata); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	return &types.MsgCreateDenomMetadataResponse{}, nil
}

func (k msgServer) UpdateDenomMetadata(ctx context.Context, msg *types.MsgUpdateDenomMetadata) (*types.MsgUpdateDenomMetadataResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.DenomMetadata.Get(ctx, msg.Denom)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	var denomMetadata = types.DenomMetadata{
		Creator:       msg.Creator,
		Denom:         msg.Denom,
		Description:   msg.Description,
		Ticker:        msg.Ticker,
		Precision:     msg.Precision,
		MaxSupply:     msg.MaxSupply,
		CurrentSupply: msg.CurrentSupply,
		Admin:         msg.Admin,
		Minters:       msg.Minters,
		Burners:       msg.Burners,
	}

	if err := k.DenomMetadata.Set(ctx, denomMetadata.Denom, denomMetadata); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to update denomMetadata")
	}

	return &types.MsgUpdateDenomMetadataResponse{}, nil
}

func (k msgServer) DeleteDenomMetadata(ctx context.Context, msg *types.MsgDeleteDenomMetadata) (*types.MsgDeleteDenomMetadataResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid signer address: %s", err))
	}

	// Check if the value exists
	val, err := k.DenomMetadata.Get(ctx, msg.Denom)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, err.Error())
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.DenomMetadata.Remove(ctx, msg.Denom); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to remove denomMetadata")
	}

	return &types.MsgDeleteDenomMetadataResponse{}, nil
}
