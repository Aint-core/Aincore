package keeper

import (
	"fmt"
	"encoding/json"
	"io/ioutil"
	"net/http"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "cosmossdk.io/store/types"

	"aincore/x/oracle/types"
)


type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema collections.Schema
	Params collections.Item[types.Params]

	storeKey storetypes.StoreKey
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,

) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,

		Params: collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}


// Simpan harga emas
func (k Keeper) SetGoldPrice(ctx sdk.Context, price string) {
	store := ctx.KVStore(k.storeKey)
	store.Set(types.KeyGoldPrice, []byte(price))
}

// Ambil harga emas dari state
func (k Keeper) GetGoldPrice(ctx sdk.Context) (string, error) {
	store := ctx.KVStore(k.storeKey)
	bz := store.Get(types.KeyGoldPrice)
	if bz == nil {
		return "", fmt.Errorf("gold price not found")
	}
	return string(bz), nil
}

// Ambil harga dari Metal API
func (k Keeper) FetchGoldPriceFromMetalAPI(apiKey string) (string, error) {
	url := "https://api.metalpriceapi.com/v1/latest?base=XAU&currencies=USD"
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("apikey", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", err
	}

	price := data["rates"].(map[string]interface{})["USD"]
	return fmt.Sprintf("%v", price), nil
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
