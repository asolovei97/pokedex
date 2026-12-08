package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) Explore(name string) (RespDetailedLocation, error) {
	url := baseURL + "/location-area/" + name

	val, ok := c.cache.Get(url)

	if ok {
		locationDetailsResp := RespDetailedLocation{}
		err := json.Unmarshal(val, &locationDetailsResp)
		if err != nil {
			// silent error, so we can fetch the data after cache error
		} else {
			return locationDetailsResp, nil
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespDetailedLocation{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespDetailedLocation{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return RespDetailedLocation{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespDetailedLocation{}, err
	}

	c.cache.Add(url, dat)

	locationsResp := RespDetailedLocation{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespDetailedLocation{}, err
	}

	return locationsResp, nil
}
