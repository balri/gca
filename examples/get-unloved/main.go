package main

import (
	"fmt"
	"log"
	"os"

	"github.com/balri/gca/pkg/gca"
)

func main() {
	client, err := gca.NewGeocachingAPI("https://geocaching.com.au")
	if err != nil {
		log.Fatal(err)
	}

	err = client.Login(
		os.Getenv("GEOCACHING_CLIENT_ID"),
		os.Getenv("GEOCACHING_CLIENT_SECRET"),
	)
	if err != nil {
		log.Fatal(err)
	}

	caches, err := client.GetUnloved(os.Getenv("GEOCACHING_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}

	for _, cache := range caches {
		fmt.Printf("%s - %s\n", cache.Code, cache.Name)
	}
}
