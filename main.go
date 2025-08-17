package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gocolly/colly/v2"
)

// custom type
type Phone struct {
	Title string `csv:"title"`
	Price string `csv:"price"`
	Link  string `csv:"link"`
}

type FlatmatesResponse struct {
	ComponentProps struct {
		Components []map[string]interface{} `json:"components"`
	} `json:"componentProps"`
}

//type FlatmatesResponse struct {
//	ComponentProps struct {
//		Components []struct {
//			Name string `json:"name"`
//			Data struct {
//				Listings []struct {
//					Listing struct {
//						ID              int       `json:"id"`
//						ActivatedAt     time.Time `json:"activated_at"`
//						PlanEndsAt      time.Time `json:"plan_ends_at"`
//						ListingLink     string    `json:"listing_link"`
//						NumberBedrooms  int       `json:"number_bedrooms"`
//						NumberBathrooms int       `json:"number_bathrooms"`
//						NumberOccupants int       `json:"number_occupants"`
//					} `json:"listing"`
//					ListingKind    string `json:"listingKind"`
//					TileKind       string `json:"tileKind"`
//					Link           string `json:"link"`
//					MemberID       any    `json:"memberId"`
//					Owner          bool   `json:"owner"`
//					SessionID      string `json:"sessionId"`
//					Label          string `json:"label"`
//					DisplayRent    string `json:"displayRent"`
//					DisplayBills   string `json:"displayBills"`
//					DateAvailable  string `json:"dateAvailable"`
//					DisplayAddress string `json:"displayAddress"`
//					ListingSummary string `json:"listingSummary"`
//					Photo          string `json:"photo"`
//					AllPhotos      []struct {
//						Mobile  string `json:"mobile"`
//						Desktop string `json:"desktop"`
//					} `json:"allPhotos"`
//					PlaceholderImageURL string `json:"placeholderImageUrl"`
//					Head                string `json:"head"`
//					Subhead             string `json:"subhead"`
//					Description         string `json:"description"`
//					DisasterRelief      any    `json:"disasterRelief"`
//					IsUpgraded          bool   `json:"isUpgraded"`
//				} `json:"listings"`
//				Page              int `json:"page"`
//				PageSize          int `json:"pageSize"`
//				TotalRecordsCount int `json:"totalRecordsCount"`
//			} `json:"props,omitempty"`
//		} `json:"components"`
//	} `json:"componentProps"`
//}

var phones []Phone

func main() {
	appendToFile("./rooms.csv", "Title~Price~Link\n") // adding header row

	c := colly.NewCollector()

	c.OnHTML("div[data-react-class=FlatmatesContextProvider]", ExtractPhoneDetails)

	//pageNumber := 0

	//for pageNumber < 20 {
	//	pageNumber = pageNumber + 1
	url := "https://flatmates.com.au/rooms"

	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:141.0) Gecko/20100101 Firefox/141.0")
		r.Headers.Set("Cookie", "KP_UIDz-ssn=0CeZapPslxVUsxJgnNorvKDGoaROXAPf2sz55Av0VS7QJL3JwMxYaGh3gaRKsPnnkJwoJfuaLHIZNjy4DQJxjTGvzZklZ8O4cefI306783PeH5pvbkOdgP0T9ecfupWV5tlqz7ncylY53Ok7WkxjGMg7lMdVnmoZ4SVF4kPA; KP_UIDz=0CeZapPslxVUsxJgnNorvKDGoaROXAPf2sz55Av0VS7QJL3JwMxYaGh3gaRKsPnnkJwoJfuaLHIZNjy4DQJxjTGvzZklZ8O4cefI306783PeH5pvbkOdgP0T9ecfupWV5tlqz7ncylY53Ok7WkxjGMg7lMdVnmoZ4SVF4kPA; _session=eyJfcmFpbHMiOnsibWVzc2FnZSI6IklqRlNNMmhhZEhkRlZXSkZlRm8wY0VoQ1EzVnVVSEJRY2lJPSIsImV4cCI6IjIwMjUtMTEtMTdUMTg6MTg6MTAuNzY2WiIsInB1ciI6bnVsbH19--4c893e981ae2f2d9cd5fde2f37e5c8fb9af416d6; _flatmates_session=a34ccafb0c884cfbd09ea6f7c13b7ee0c584853e314fbdc09aa90bbdde0f8694aaf9f09375d67d888e9ba5f4f47839737ffef26708b55b7a47ad35fc2d94dfc0; utag_main=v_id:0198b940bb7d00100c54ec25467f05050001900d00bd0$_sn:1$_se:3$_ss:0$_st:1755456491101$ses_id:1755454684031%3Bexp-session$_pn:2%3Bexp-session; tracking_acknowledged=true; VT_LANG=language%3Den-US; mid=3820257532546722500")

		fmt.Printf("Visiting: %s, with headers: %+v", r.URL.String(), r.Headers)
	})

	c.Visit(url)
	//}

	fmt.Printf("\n\nTotal number of products: %d\n\n", len(phones))
}

func ExtractPhoneDetails(h *colly.HTMLElement) {
	jsonString := h.DOM.AttrOr("data-react-props", "")

	//fmt.Printf("\n\n---> My dirty json: %s\n\n", jsonString)

	flatmatesResponse := FlatmatesResponse{}
	err := json.Unmarshal([]byte(jsonString), &flatmatesResponse)
	if err != nil {
		fmt.Println(err.Error())
	}

	fmt.Printf("\n\n---> My listings json: %+v\n\n", flatmatesResponse.ComponentProps.Components)

	for _, props := range flatmatesResponse.ComponentProps.Components {
		if props["name"] == "SearchResultsPage" {
			fmt.Printf("\n\n---> prop name: %+v\n\n", props["name"])

		}
	}

	//fmt.Printf("---> %s~%s~%s\n", phone.Title, phone.Price, phone.Link)

	//csvRow := fmt.Sprintf("%s~%s~%s\n", phone.Title, phone.Price, phone.Link)
	//appendToFile("./iphones.csv", csvRow)
}

// copy this function to every project for appending to files
func appendToFile(filename string, data string) {
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	if _, err = f.WriteString(data); err != nil {
		panic(err)
	}
}
