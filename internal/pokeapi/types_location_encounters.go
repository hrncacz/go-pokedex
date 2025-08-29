package pokeapi

type LocationEncounters struct {
	ID                   int64                 `json:"id"`
	Name                 string                `json:"name"`
	GameIndex            int64                 `json:"game_index"`
	EncounterMethodRates []EncounterMethodRate `json:"encounter_method_rates"`
	Location             Location              `json:"location"`
	Names                []Name                `json:"names"`
	PokemonEncounters    []PokemonEncounter    `json:"pokemon_encounters"`
}

type EncounterMethodRate struct {
	EncounterMethod Location                           `json:"encounter_method"`
	VersionDetails  []EncounterMethodRateVersionDetail `json:"version_details"`
}

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type EncounterMethodRateVersionDetail struct {
	Rate    int64    `json:"rate"`
	Version Location `json:"version"`
}

type Name struct {
	Name     string   `json:"name"`
	Language Location `json:"language"`
}

type PokemonEncounter struct {
	Pokemon        Location                        `json:"pokemon"`
	VersionDetails []PokemonEncounterVersionDetail `json:"version_details"`
}

type PokemonEncounterVersionDetail struct {
	Version          Location          `json:"version"`
	MaxChance        int64             `json:"max_chance"`
	EncounterDetails []EncounterDetail `json:"encounter_details"`
}

type EncounterDetail struct {
	MinLevel        int64         `json:"min_level"`
	MaxLevel        int64         `json:"max_level"`
	ConditionValues []interface{} `json:"condition_values"`
	Chance          int64         `json:"chance"`
	Method          Location      `json:"method"`
}
