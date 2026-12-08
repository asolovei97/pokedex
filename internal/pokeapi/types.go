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

type pokemon_ability struct {
	Is_Hidden bool     `json:"is_hidden"`
	Slot      int      `json:"slot"`
	Ability   name_url `json:"ability"`
}

type past_ability_slot struct {
	Is_Hidden bool      `json:"is_hidden"`
	Slot      int       `json:"slot"`
	Ability   *name_url `json:"ability"`
}

type pokemon_past_ability struct {
	Abilities  []past_ability_slot `json:"abilities"`
	Generation name_url            `json:"generation"`
}

type version_game_index struct {
	Game_Index int      `json:"game_index"`
	Version    name_url `json:"version"`
}

type held_item_version_detail struct {
	Rarity  int      `json:"rarity"`
	Version name_url `json:"version"`
}

type pokemon_held_item struct {
	Item            name_url                   `json:"item"`
	Version_Details []held_item_version_detail `json:"version_details"`
}

type move_version_group_detail struct {
	Level_Learned_At  int      `json:"level_learned_at"`
	Move_Learn_Method name_url `json:"move_learn_method"`
	Version_Group     name_url `json:"version_group"`
	Order             *int     `json:"order"`
}

type pokemon_move struct {
	Move                  name_url                    `json:"move"`
	Version_Group_Details []move_version_group_detail `json:"version_group_details"`
}

type sprite_set struct {
	Front_Default      *string `json:"front_default"`
	Front_Shiny        *string `json:"front_shiny"`
	Front_Female       *string `json:"front_female"`
	Front_Shiny_Female *string `json:"front_shiny_female"`
	Back_Default       *string `json:"back_default"`
	Back_Shiny         *string `json:"back_shiny"`
	Back_Female        *string `json:"back_female"`
	Back_Shiny_Female  *string `json:"back_shiny_female"`
}

type dream_world_sprites struct {
	Front_Default *string `json:"front_default"`
	Front_Female  *string `json:"front_female"`
}

type home_sprites struct {
	Front_Default      *string `json:"front_default"`
	Front_Female       *string `json:"front_female"`
	Front_Shiny        *string `json:"front_shiny"`
	Front_Shiny_Female *string `json:"front_shiny_female"`
}

type official_artwork_sprites struct {
	Front_Default *string `json:"front_default"`
	Front_Shiny   *string `json:"front_shiny"`
}

type other_sprites struct {
	Dream_World      *dream_world_sprites      `json:"dream_world"`
	Home             *home_sprites             `json:"home"`
	Showdown         *sprite_set               `json:"showdown"`
	Official_Artwork *official_artwork_sprites `json:"official-artwork"`
}

type pokemon_sprites struct {
	Front_Default      *string                   `json:"front_default"`
	Front_Shiny        *string                   `json:"front_shiny"`
	Front_Female       *string                   `json:"front_female"`
	Front_Shiny_Female *string                   `json:"front_shiny_female"`
	Back_Default       *string                   `json:"back_default"`
	Back_Shiny         *string                   `json:"back_shiny"`
	Back_Female        *string                   `json:"back_female"`
	Back_Shiny_Female  *string                   `json:"back_shiny_female"`
	Other              *other_sprites            `json:"other"`
	Versions           map[string]map[string]any `json:"versions"`
}

type pokemon_cries struct {
	Latest *string `json:"latest"`
	Legacy *string `json:"legacy"`
}

type pokemon_stat struct {
	Base_Stat int      `json:"base_stat"`
	Effort    int      `json:"effort"`
	Stat      name_url `json:"stat"`
}

type pokemon_past_stat struct {
	Generation name_url       `json:"generation"`
	Stats      []pokemon_stat `json:"stats"`
}

type pokemon_type struct {
	Slot int      `json:"slot"`
	Type name_url `json:"type"`
}

type pokemon_past_type struct {
	Generation name_url       `json:"generation"`
	Types      []pokemon_type `json:"types"`
}

type RespPokemon struct {
	Id                       int                    `json:"id"`
	Name                     string                 `json:"name"`
	Base_Experience          *int                   `json:"base_experience"`
	Height                   *int                   `json:"height"`
	Is_Default               bool                   `json:"is_default"`
	Order                    *int                   `json:"order"`
	Weight                   *int                   `json:"weight"`
	Location_Area_Encounters string                 `json:"location_area_encounters"`
	Abilities                []pokemon_ability      `json:"abilities"`
	Past_Abilities           []pokemon_past_ability `json:"past_abilities"`
	Forms                    []name_url             `json:"forms"`
	Game_Indices             []version_game_index   `json:"game_indices"`
	Held_Items               []pokemon_held_item    `json:"held_items"`
	Moves                    []pokemon_move         `json:"moves"`
	Species                  name_url               `json:"species"`
	Sprites                  pokemon_sprites        `json:"sprites"`
	Cries                    pokemon_cries          `json:"cries"`
	Stats                    []pokemon_stat         `json:"stats"`
	Past_Stats               []pokemon_past_stat    `json:"past_stats"`
	Types                    []pokemon_type         `json:"types"`
	Past_Types               []pokemon_past_type    `json:"past_types"`
}
