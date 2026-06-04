package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func GetWeatherByCoords(key string, latitude, longitude float64) (Response, error) {
	req := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&appid=%s&units=metric&lang=ru",
		latitude,
		longitude,
		key,
	)

	resp, err := http.Get(req)
	if err != nil {
		return Response{}, err
	}

	if resp.StatusCode != http.StatusOK {
		return Response{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("body response can't be closed: %s", err.Error())
		}
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}

	var weatherResp Response

	if err := json.Unmarshal(body, &weatherResp); err != nil {
		return Response{}, err
	}

	return weatherResp, nil
}
