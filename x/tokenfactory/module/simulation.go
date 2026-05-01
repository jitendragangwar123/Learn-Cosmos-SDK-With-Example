package tokenfactory

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"mytokenchain/testutil/sample"
	tokenfactorysimulation "mytokenchain/x/tokenfactory/simulation"
	"mytokenchain/x/tokenfactory/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	tokenfactoryGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		DenomMetadataMap: []types.DenomMetadata{{Creator: sample.AccAddress(),
			Denom: "0",
		}, {Creator: sample.AccAddress(),
			Denom: "1",
		}}}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&tokenfactoryGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCreateDenomMetadata          = "op_weight_msg_tokenfactory"
		defaultWeightMsgCreateDenomMetadata int = 100
	)

	var weightMsgCreateDenomMetadata int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateDenomMetadata, &weightMsgCreateDenomMetadata, nil,
		func(_ *rand.Rand) {
			weightMsgCreateDenomMetadata = defaultWeightMsgCreateDenomMetadata
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateDenomMetadata,
		tokenfactorysimulation.SimulateMsgCreateDenomMetadata(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUpdateDenomMetadata          = "op_weight_msg_tokenfactory"
		defaultWeightMsgUpdateDenomMetadata int = 100
	)

	var weightMsgUpdateDenomMetadata int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateDenomMetadata, &weightMsgUpdateDenomMetadata, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateDenomMetadata = defaultWeightMsgUpdateDenomMetadata
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateDenomMetadata,
		tokenfactorysimulation.SimulateMsgUpdateDenomMetadata(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgDeleteDenomMetadata          = "op_weight_msg_tokenfactory"
		defaultWeightMsgDeleteDenomMetadata int = 100
	)

	var weightMsgDeleteDenomMetadata int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteDenomMetadata, &weightMsgDeleteDenomMetadata, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteDenomMetadata = defaultWeightMsgDeleteDenomMetadata
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteDenomMetadata,
		tokenfactorysimulation.SimulateMsgDeleteDenomMetadata(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgCreateDenom          = "op_weight_msg_tokenfactory"
		defaultWeightMsgCreateDenom int = 100
	)

	var weightMsgCreateDenom int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateDenom, &weightMsgCreateDenom, nil,
		func(_ *rand.Rand) {
			weightMsgCreateDenom = defaultWeightMsgCreateDenom
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateDenom,
		tokenfactorysimulation.SimulateMsgCreateDenom(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgMint          = "op_weight_msg_tokenfactory"
		defaultWeightMsgMint int = 100
	)

	var weightMsgMint int
	simState.AppParams.GetOrGenerate(opWeightMsgMint, &weightMsgMint, nil,
		func(_ *rand.Rand) {
			weightMsgMint = defaultWeightMsgMint
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgMint,
		tokenfactorysimulation.SimulateMsgMint(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgBurn          = "op_weight_msg_tokenfactory"
		defaultWeightMsgBurn int = 100
	)

	var weightMsgBurn int
	simState.AppParams.GetOrGenerate(opWeightMsgBurn, &weightMsgBurn, nil,
		func(_ *rand.Rand) {
			weightMsgBurn = defaultWeightMsgBurn
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgBurn,
		tokenfactorysimulation.SimulateMsgBurn(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgSetMinter          = "op_weight_msg_tokenfactory"
		defaultWeightMsgSetMinter int = 100
	)

	var weightMsgSetMinter int
	simState.AppParams.GetOrGenerate(opWeightMsgSetMinter, &weightMsgSetMinter, nil,
		func(_ *rand.Rand) {
			weightMsgSetMinter = defaultWeightMsgSetMinter
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgSetMinter,
		tokenfactorysimulation.SimulateMsgSetMinter(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
