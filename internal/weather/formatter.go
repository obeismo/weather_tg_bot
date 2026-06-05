package weather

import (
	"fmt"
	"unicode"
)

func FormatWeather(resp *Response) string {
	desc := "Неизвестно"

	if len(resp.Weather) > 0 {
		desc = resp.Weather[0].Description

		r := []rune(desc)
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
			desc = string(r)
		}
	}

	direction := windDirection(resp.Wind.Deg)

	weatherMsg := fmt.Sprintf(
		"%s\n%s\nТемпература %d°C (по ощущению %d°C)\nСкорость ветра %.1f м/с (%s)",
		resp.Name,
		desc,
		int(resp.Main.Temp),
		int(resp.Main.FeelsLike),
		resp.Wind.Speed,
		direction,
	)

	return weatherMsg
}

func windDirection(deg int) string {
	dirs := []string{"С", "СВ", "В", "ЮВ", "Ю", "ЮЗ", "З", "СЗ"}

	idx := ((deg + 22) / 45.0) % 8

	return dirs[idx]
}
