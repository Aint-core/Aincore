package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"aincore/x/oracle/types"
)

func (k Keeper) GoldPrice(goCtx context.Context, req *types.QueryGoldPriceRequest) (*types.QueryGoldPriceResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	price, err := k.GetGoldPrice(ctx)
	if err != nil {
		return nil, err
	}

	return &types.QueryGoldPriceResponse{Price: price}, nil
}
