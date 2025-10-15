package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

const TypeMsgUpdatePrice = "update_price"

var _ sdk.Msg = &MsgUpdatePrice{}

type MsgUpdatePrice struct {
	Creator string `json:"creator" yaml:"creator"`
	Price   string `json:"price" yaml:"price"`
}

func NewMsgUpdatePrice(creator string, price string) *MsgUpdatePrice {
	return &MsgUpdatePrice{
		Creator: creator,
		Price:   price,
	}
}

func (msg *MsgUpdatePrice) Route() string { return RouterKey }
func (msg *MsgUpdatePrice) Type() string  { return TypeMsgUpdatePrice }

func (msg *MsgUpdatePrice) GetSigners() []sdk.AccAddress {
	creator, _ := sdk.AccAddressFromBech32(msg.Creator)
	return []sdk.AccAddress{creator}
}

func (msg *MsgUpdatePrice) GetSignBytes() []byte {
	bz := ModuleCdc.MustMarshalJSON(msg)
	return sdk.MustSortJSON(bz)
}

func (msg *MsgUpdatePrice) ValidateBasic() error {
	return nil
}
