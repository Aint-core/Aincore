package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"aincore/x/oracle/types"
)

func (k msgServer) UpdatePrice(goCtx context.Context, msg *types.MsgUpdatePrice) (*types.MsgUpdatePriceResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	k.SetGoldPrice(ctx, msg.Price)

	return &types.MsgUpdatePriceResponse{}, nil
}
