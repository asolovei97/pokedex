package pokeapi

type name_url struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}
type RespShallowLocations struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []name_url `json:"results"`
}

type encounter_method_rates struct {
	Encounter_method name_url `json:"encounter_method"`
	Version_Details  []struct {
		Rate    int      `json:"rate"`
		Version name_url `json:"version"`
	}
}

type names struct {
	Name     string   `json:"name"`
	Language name_url `json:"language"`
}

type pokemon_details struct {
	Min_Perfect_Ivs int  `json:"min_perfect_ivs"`
	Always_Shiny    bool `json:"always_shiny"`
	Never_Shiny     bool `json:"never_shiny"`
	Is_Alpha        bool `json:"is_alpha"`
}

type encounter_details struct {
	Min_Level        int              `json:"min_level"`
	Max_Level        int              `json:"max_level"`
	Chance           int              `json:"chance"`
	Method           name_url         `json:"method"`
	Condition_Values []name_url       `json:"condition_values"`
	Pokemon_Details  *pokemon_details `json:"pokemon_details"`
}

type pokemon_encounters struct {
	Pokemon         name_url `json:"pokemon"`
	Version_Details []struct {
		Version           name_url            `json:"version"`
		Max_Chance        int                 `json:"max_chance"`
		Encounter_Details []encounter_details `json:"encounter_details"`
	}
}

type RespDetailedLocation struct {
	Id                     int                      `json:"id"`
	Name                   string                   `json:"name"`
	Game_Index             int                      `json:"game_index"`
	Encounter_Method_Rates []encounter_method_rates `json:"encounter_method_rates"`
	Location               name_url                 `json:"location"`
	Names                  []names                  `json:"names"`
	Pokemon_Encounters     []pokemon_encounters     `json:"pokemon_encounters"`
}
