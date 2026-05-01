package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:           DefaultParams(),
		DenomMetadataMap: []DenomMetadata{}}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	denomMetadataIndexMap := make(map[string]struct{})

	for _, elem := range gs.DenomMetadataMap {
		index := fmt.Sprint(elem.Denom)
		if _, ok := denomMetadataIndexMap[index]; ok {
			return fmt.Errorf("duplicated index for denomMetadata")
		}
		denomMetadataIndexMap[index] = struct{}{}
	}

	return gs.Params.Validate()
}
