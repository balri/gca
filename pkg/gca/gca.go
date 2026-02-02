package gca

import (
	"encoding/xml"
	"errors"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
)

type GeocachingAPI struct {
	apiURL    string
	client    *http.Client
	cookieJar *cookiejar.Jar
}

func NewGeocachingAPI(apiURL string) (*GeocachingAPI, error) {
	cookieJar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}

	g := &GeocachingAPI{
		apiURL: apiURL,
		client: &http.Client{
			Jar: cookieJar,
		},
		cookieJar: cookieJar,
	}

	return g, nil
}

func (g *GeocachingAPI) Login(username, password string) error {
	params := url.Values{}
	params.Add("username", username)
	params.Add("password", password)
	params.Add("remember", "0")
	params.Add("login", "Login")

	body := strings.NewReader(params.Encode())
	req, err := http.NewRequest("POST", g.apiURL+"/login/", body)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:147.0) Gecko/20100101 Firefox/147.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", g.apiURL)
	req.Header.Set("DNT", "1")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Referer", g.apiURL+"/login/")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Sec-Fetch-User", "?1")

	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Accept 200 or 302 as successful login
	if resp != nil && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusFound {
		return errors.New("on login received response code " + resp.Status)
	}

	// Check if login was successful by inspecting the final URL
	if resp != nil && resp.Request != nil && strings.HasSuffix(resp.Request.URL.Path, "/login/") {
		return errors.New("login failed: still on /login page after POST")
	}

	log.Println("Authenticated to ", g.apiURL)
	return nil
}

type Unloved struct {
	XMLName   xml.Name   `xml:"statistics"`
	Geocaches []Geocache `xml:"unloved>cache"`
}

type Geocache struct {
	Code          string `xml:"waypoint"`
	Name          string `xml:"name"`
	Type          string `xml:"type"`
	Recommended   int    `xml:"recommended"`
	HidersChoice  int    `xml:"hiderschoice"`
	Available     string `xml:"available"`
	Archived      string `xml:"archived"`
	ListingSite   string `xml:"listingsite"`
	PriorFindDate string `xml:"priorfinddate"`
	FindDate      string `xml:"finddate"`
	PriorCacher   string `xml:"priorcacher"`
	Days          int    `xml:"days"`
	UnlovedType   string `xml:"unlovedtype"`
}

func (g *GeocachingAPI) GetUnloved(username string) ([]Geocache, error) {
	req, err := http.NewRequest("GET", g.apiURL+"/cacher/statistics/"+username+"/unloved.xml", nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:147.0) Gecko/20100101 Firefox/147.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Referer", g.apiURL+"/cacher/statistics/"+username+"/unloved/")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("on get unloved received response code " + resp.Status)
	}

	var unloved Unloved
	err = xml.NewDecoder(resp.Body).Decode(&unloved)
	if err != nil {
		return nil, err
	}

	return unloved.Geocaches, nil
}
