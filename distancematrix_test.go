// Copyright 2015 Google Inc. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package maps

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestDistanceMatrixWithCoordinatesAndTraffic(t *testing.T) {
	// Distance Matrix response from 1.315125,103.76471334 to 1.280776, 103.8487 with most steps elided.
	response := `{
  "destination_addresses": ["3150 Commonwealth Ave W, Singapore 129580"],
  "origin_addresses": ["105 Cecil St, Singapore 069534"],
  "rows": [
    {
      "elements": [
        {
          "distance": {
            "text": "12.5 km",
            "value": 12535
          },
          "duration": {
            "text": "18 mins",
            "value": 1083
          },
          "duration_in_traffic": {
            "text": "19 mins",
            "value": 1134
          },
          "status": "OK"
        }
      ]
    }
  ],
  "status": "OK"
}`
	server := mockServer(200, response)
	defer server.Close()
	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.URL))
	r := &DistanceMatrixRequest{
		Origins:       []string{"1.315125,103.76471334"},
		Destinations:  []string{"1.280776,103.8487"},
		DepartureTime: `now`,
		Units:         `UnitsMetric`,
		Mode:          TravelModeDriving,
	}
	resp, err := c.DistanceMatrix(context.Background(), r)
	if err != nil {
		t.Errorf("r.Get returned non nil error, was %+v", err)
	}
	correctResponse := &DistanceMatrixResponse{
		OriginAddresses:      []string{"105 Cecil St, Singapore 069534"},
		DestinationAddresses: []string{"3150 Commonwealth Ave W, Singapore 129580"},
		Rows: []DistanceMatrixElementsRow{
			{
				Elements: []*DistanceMatrixElement{
					{
						Status:            "OK",
						Duration:          1083000000000,
						DurationInTraffic: 1134000000000,
						Distance:          Distance{HumanReadable: "12.5 km", Meters: 12535},
					},
				},
			},
		},
	}
	if !reflect.DeepEqual(resp, correctResponse) {
		t.Errorf("expected %+v, was %+v", correctResponse, resp)
	}
}

func TestDistanceMatrixWithMexicanOriginAndDestination(t *testing.T) {
	// view-source:https://maps.googleapis.com/maps/api/distancematrix/json?origins=19.3021022,-99.2298197&destinations=19.51018,-99.12585&mode=driving&units=metric&departure_time=now&traffic_model=best_guess
	response := `{
		"destination_addresses" : [
			 "Av Instituto Politécnico Nacional 3600, San Pedro Zacatenco, 07360 Ciudad de México, CDMX, Mexico"
		],
		"origin_addresses" : [
			 "Cto. Fuentes del Pedregal 555, Los Framboyanes, 14150 Ciudad de México, CDMX, Mexico"
		],
		"rows" : [
			 {
					"elements" : [
						 {
								"distance" : {
									 "text" : "30.5 km",
									 "value" : 30539
								},
								"duration" : {
									 "text" : "50 mins",
									 "value" : 3001
								},
								"duration_in_traffic" : {
									 "text" : "51 mins",
									 "value" : 3040
								},
								"status" : "OK"
						 }
					]
			 }
		],
		"status" : "OK"
 }`
	server := mockServer(200, response)
	defer server.Close()
	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.URL))
	r := &DistanceMatrixRequest{
		Origins:       []string{"19.3021022,-99.2298197"},
		Destinations:  []string{"19.51018,-99.12585"},
		DepartureTime: `now`,
		Units:         `UnitsMetric`,
		Mode:          TravelModeDriving,
		TrafficModel:  TrafficModelBestGuess,
	}
	resp, err := c.DistanceMatrix(context.Background(), r)
	if err != nil {
		t.Errorf("r.Get returned non nil error, was %+v", err)
	}
	if resp.OriginAddresses[0] != "Cto. Fuentes del Pedregal 555, Los Framboyanes, 14150 Ciudad de México, CDMX, Mexico" {
		t.Error("Incorrect origin address")
	}
	if resp.DestinationAddresses[0] != "Av Instituto Politécnico Nacional 3600, San Pedro Zacatenco, 07360 Ciudad de México, CDMX, Mexico" {
		t.Error("Incorrect destination address")
	}
	if resp.Rows[0].Elements[0].Distance.HumanReadable != "30.5 km" {
		t.Error("Incorrect human readable distance")
	}
	if resp.Rows[0].Elements[0].Distance.Meters != 30539 {
		t.Error("Incorrect distance value")
	}
	if resp.Rows[0].Elements[0].Duration != time.Second*3001 {
		t.Errorf("Incorrect Duration: %v", resp.Rows[0].Elements[0].Duration)
	}
	if resp.Rows[0].Elements[0].DurationInTraffic != time.Second*3040 {
		t.Errorf("Incorrect DurationInTraffic: %v", resp.Rows[0].Elements[0].DurationInTraffic)
	}
	if resp.Rows[0].Elements[0].Status != "OK" {
		t.Error("Incorrect element status")
	}
}

func TestDistanceMatrixSydPyrToPar(t *testing.T) {

	// Distance Matrix from Sydney And Pyrmont to Parramatta with most steps elided.
	response := `{
   "destination_addresses" : [ "Parramatta NSW, Australia" ],
   "origin_addresses" : [ "Sydney NSW, Australia", "Pyrmont NSW, Australia" ],
   "rows" : [
      {
         "elements" : [
            {
               "distance" : {
                  "text" : "23.8 km",
                  "value" : 23846
               },
               "duration" : {
                  "text" : "37 mins",
                  "value" : 2215
               },
               "status" : "OK"
            }
         ]
      },
      {
         "elements" : [
            {
               "distance" : {
                  "text" : "22.2 km",
                  "value" : 22242
               },
               "duration" : {
                  "text" : "34 mins",
                  "value" : 2058
               },
               "status" : "OK"
            }
         ]
      }
   ],
   "status" : "OK"
}`

	server := mockServer(200, response)
	defer server.Close()
	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.URL))
	r := &DistanceMatrixRequest{
		Origins:      []string{"Sydney", "Pyrmont"},
		Destinations: []string{"Parramatta"},
	}

	resp, err := c.DistanceMatrix(context.Background(), r)

	if err != nil {
		t.Errorf("r.Get returned non nil error, was %+v", err)
	}

	correctResponse := &DistanceMatrixResponse{
		OriginAddresses:      []string{"Sydney NSW, Australia", "Pyrmont NSW, Australia"},
		DestinationAddresses: []string{"Parramatta NSW, Australia"},
		Rows: []DistanceMatrixElementsRow{
			{
				Elements: []*DistanceMatrixElement{
					{
						Status:   "OK",
						Duration: 2215000000000,
						Distance: Distance{HumanReadable: "23.8 km", Meters: 23846},
					},
				},
			},
			{
				Elements: []*DistanceMatrixElement{
					{
						Status:   "OK",
						Duration: 2058000000000,
						Distance: Distance{HumanReadable: "22.2 km", Meters: 22242},
					},
				},
			},
		},
	}

	if !reflect.DeepEqual(resp, correctResponse) {
		t.Errorf("expected %+v, was %+v", correctResponse, resp)
	}
}

func TestDistanceMatrixWithFare(t *testing.T) {
	// Distance Matrix transit response from Sydney to Parramatta and Perth, with
	// fare information available for only one of the elements.
	response := `{
   "destination_addresses" : [ "Parramatta NSW, Australia", "Perth WA, Australia" ],
   "origin_addresses" : [ "Sydney NSW, Australia" ],
   "rows" : [
      {
         "elements" : [
            {
               "distance" : {
                  "text" : "23.8 km",
                  "value" : 23846
               },
               "duration" : {
                  "text" : "37 mins",
                  "value" : 2215
               },
               "fare" : {
                  "currency" : "AUD",
                  "text" : "$3.50",
                  "value" : 3.5
               },
               "status" : "OK"
            },
            {
               "distance" : {
                  "text" : "3,935 km",
                  "value" : 3935036
               },
               "duration" : {
                  "text" : "1 day 20 hours",
                  "value" : 158420
               },
               "status" : "OK"
            }
         ]
      }
   ],
   "status" : "OK"
}`

	server := mockServer(200, response)
	defer server.Close()
	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.URL))
	r := &DistanceMatrixRequest{
		Origins:      []string{"Sydney"},
		Destinations: []string{"Parramatta", "Perth"},
		Mode:         TravelModeTransit,
	}

	resp, err := c.DistanceMatrix(context.Background(), r)

	if err != nil {
		t.Errorf("r.Get returned non nil error, was %+v", err)
	}

	correctResponse := &DistanceMatrixResponse{
		OriginAddresses:      []string{"Sydney NSW, Australia"},
		DestinationAddresses: []string{"Parramatta NSW, Australia", "Perth WA, Australia"},
		Rows: []DistanceMatrixElementsRow{
			{
				Elements: []*DistanceMatrixElement{
					{
						Status:   "OK",
						Duration: 2215000000000,
						Distance: Distance{HumanReadable: "23.8 km", Meters: 23846},
						Fare: &Fare{
							Currency: "AUD",
							Text:     "$3.50",
							Value:    3.5,
						},
					},
					{
						Status:   "OK",
						Duration: 158420000000000,
						Distance: Distance{HumanReadable: "3,935 km", Meters: 3935036},
					},
				},
			},
		},
	}

	if !reflect.DeepEqual(resp, correctResponse) {
		t.Errorf("expected %+v, was %+v", correctResponse, resp)
	}
}

func TestDistanceMatrixMissingOrigins(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	r := &DistanceMatrixRequest{
		Origins:      []string{},
		Destinations: []string{"Parramatta"},
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Missing Origins should return error")
	}
}

func TestDistanceMatrixMissingDestinations(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	r := &DistanceMatrixRequest{
		Origins:      []string{"Sydney", "Pyrmont"},
		Destinations: []string{},
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Missing Destinations should return error")
	}
}

func TestDistanceMatrixDepartureAndArrivalTime(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	r := &DistanceMatrixRequest{
		Origins:       []string{"Sydney", "Pyrmont"},
		Destinations:  []string{"Parramatta", "Perth"},
		DepartureTime: "now",
		ArrivalTime:   "4pm",
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Having both Departure time and Arrival time should return error")
	}
}

func TestDistanceMatrixTravelModeTransit(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	var transitModes []TransitMode
	transitModes = append(transitModes, TransitModeBus)
	r := &DistanceMatrixRequest{
		Origins:      []string{"Sydney"},
		Destinations: []string{"Parramatta"},
		TransitMode:  transitModes,
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Declaring TransitMode without Mode=Transit should return error")
	}
}

func TestDistanceMatrixTransitRoutingPreference(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	r := &DistanceMatrixRequest{
		Origins:                  []string{"Sydney"},
		Destinations:             []string{"Parramatta"},
		TransitRoutingPreference: TransitRoutingPreferenceFewerTransfers,
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Declaring TransitRoutingPreference without Mode=TravelModeTransit should return error")
	}
}

func TestDistanceMatrixTrafficTransitPreference(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	r := &DistanceMatrixRequest{
		Origins:                  []string{"Sydney"},
		Destinations:             []string{"Parramatta"},
		TransitRoutingPreference: TransitRoutingPreferenceFewerTransfers,
		TrafficModel:             TrafficModelPessimistic,
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Declaring TransitRoutingPreference without Mode=TravelModeTransit should return error")
	}
}

func TestDistanceMatrixWithCancelledContext(t *testing.T) {
	c, _ := NewClient(WithAPIKey(apiKey))
	r := &DistanceMatrixRequest{
		Origins:      []string{"Sydney", "Pyrmont"},
		Destinations: []string{"Parramatta", "Perth"},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.DistanceMatrix(ctx, r); err == nil {
		t.Errorf("Cancelled context should return non-nil err")
	}
}

func TestDistanceMatrixFailingServer(t *testing.T) {
	server := mockServer(500, `{"status" : "ERROR"}`)
	defer server.Close()
	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.URL))
	r := &DistanceMatrixRequest{
		Origins:      []string{"Sydney", "Pyrmont"},
		Destinations: []string{},
	}

	if _, err := c.DistanceMatrix(context.Background(), r); err == nil {
		t.Errorf("Failing server should return error")
	}
}

func TestDistanceMatrixTransitRequestURL(t *testing.T) {
	expectedQuery := "avoid=tolls&departure_time=now&destinations=Perth%7CParramatta&key=AIzaNotReallyAnAPIKey&language=en&mode=transit&origins=Sydney%7CPyrmont&transit_mode=rail&transit_routing_preference=less_walking&units=imperial"

	server := mockServerForQuery(expectedQuery, 200, `{"status":"OK"}"`)
	defer server.s.Close()

	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.s.URL))

	r := &DistanceMatrixRequest{
		Origins:                  []string{"Sydney", "Pyrmont"},
		Destinations:             []string{"Perth", "Parramatta"},
		Mode:                     TravelModeTransit,
		Language:                 "en",
		Avoid:                    AvoidTolls,
		Units:                    UnitsImperial,
		DepartureTime:            "now",
		TransitMode:              []TransitMode{TransitModeRail},
		TransitRoutingPreference: TransitRoutingPreferenceLessWalking,
	}

	_, err := c.DistanceMatrix(context.Background(), r)
	if err != nil {
		t.Errorf("Unexpected error in constructing request URL: %+v", err)
	}
	if server.successful != 1 {
		t.Errorf("Got URL(s) %v, want %s", server.failed, expectedQuery)
	}
}

func TestDistanceMatrixTrafficRequestURL(t *testing.T) {
	expectedQuery := "avoid=tolls&departure_time=now&destinations=Perth%7CParramatta&key=AIzaNotReallyAnAPIKey&language=en&mode=driving&origins=Sydney%7CPyrmont&traffic_model=pessimistic&units=imperial"

	server := mockServerForQuery(expectedQuery, 200, `{"status":"OK"}"`)
	defer server.s.Close()

	c, _ := NewClient(WithAPIKey(apiKey), WithBaseURL(server.s.URL))

	r := &DistanceMatrixRequest{
		Origins:       []string{"Sydney", "Pyrmont"},
		Destinations:  []string{"Perth", "Parramatta"},
		Avoid:         AvoidTolls,
		Mode:          TravelModeDriving,
		Language:      "en",
		DepartureTime: "now",
		TrafficModel:  TrafficModelPessimistic,
		Units:         UnitsImperial,
	}

	_, err := c.DistanceMatrix(context.Background(), r)
	if err != nil {
		t.Errorf("Unexpected error in constructing request URL: %+v", err)
	}
	if server.successful != 1 {
		t.Errorf("Got URL(s) %v, want %s", server.failed, expectedQuery)
	}
}
