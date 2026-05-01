package tokenfactory

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"mytokenchain/x/tokenfactory/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod: "ListDenomMetadata",
					Use:       "list-denom-metadata",
					Short:     "List all DenomMetadata",
				},
				{
					RpcMethod:      "GetDenomMetadata",
					Use:            "get-denom-metadata [id]",
					Short:          "Gets a DenomMetadata",
					Alias:          []string{"show-denom-metadata"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}},
				},
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "CreateDenomMetadata",
					Use:            "create-denom-metadata [denom] [description] [ticker] [precision] [max-supply] [current-supply] [admin] [minters] [burners]",
					Short:          "Create a new DenomMetadata",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}, {ProtoField: "description"}, {ProtoField: "ticker"}, {ProtoField: "precision"}, {ProtoField: "max_supply"}, {ProtoField: "current_supply"}, {ProtoField: "admin"}, {ProtoField: "minters"}, {ProtoField: "burners", Varargs: true}},
				},
				{
					RpcMethod:      "UpdateDenomMetadata",
					Use:            "update-denom-metadata [denom] [description] [ticker] [precision] [max-supply] [current-supply] [admin] [minters] [burners]",
					Short:          "Update DenomMetadata",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}, {ProtoField: "description"}, {ProtoField: "ticker"}, {ProtoField: "precision"}, {ProtoField: "max_supply"}, {ProtoField: "current_supply"}, {ProtoField: "admin"}, {ProtoField: "minters"}, {ProtoField: "burners", Varargs: true}},
				},
				{
					RpcMethod:      "DeleteDenomMetadata",
					Use:            "delete-denom-metadata [denom]",
					Short:          "Delete DenomMetadata",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}},
				},
				{
					RpcMethod:      "CreateDenom",
					Use:            "create-denom [description] [ticker] [precision] [max-supply]",
					Short:          "Send a CreateDenom tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "description"}, {ProtoField: "ticker"}, {ProtoField: "precision"}, {ProtoField: "max_supply"}},
				},
				{
					RpcMethod:      "Mint",
					Use:            "mint [denom] [amount]",
					Short:          "Send a Mint tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}, {ProtoField: "amount"}},
				},
				{
					RpcMethod:      "Burn",
					Use:            "burn [denom] [amount]",
					Short:          "Send a Burn tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}, {ProtoField: "amount"}},
				},
				{
					RpcMethod:      "SetMinter",
					Use:            "set-minter [denom] [new-minter]",
					Short:          "Send a SetMinter tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "denom"}, {ProtoField: "new_minter"}},
				},
			},
		},
	}
}
