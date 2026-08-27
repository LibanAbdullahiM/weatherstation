package main

type WeatherStation struct {
	ID int
	Key string
	Value *float32
}

func weatherStation() []WeatherStation {

	return []WeatherStation{
		WeatherStation{1, "airTemp", nil},
		WeatherStation{2, "airPressure", nil},
		WeatherStation{7, "precipitation", nil},
		WeatherStation{11, "windSpeed", nil},
		WeatherStation{12, "windDirection", nil},
		WeatherStation{13, "humidity", nil},
		WeatherStation{14, "dewPoint", nil},
		WeatherStation{15, "soilMoisture", nil},
		WeatherStation{22, "cloudCover", nil},
	}
}

func chnageValueOfKeyById(weather_station_id int, value *float32, weather_stattions []WeatherStation) []WeatherStation {

	for i, weather := range weather_stattions {
		if weather.ID == weather_station_id {
			weather_stattions[i].Value = value
		}
	}

	return weather_stattions
}