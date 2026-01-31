package main

import (
	"os"

	"github.com/balri/gca/pkg/gca"
)

func main() {
	client, err := gca.NewGeocachingAPI("https://geocaching.com.au")
	if err != nil {
		panic(err)
	}

	err = client.Login(
		os.Getenv("GEOCACHING_CLIENT_ID"),
		os.Getenv("GEOCACHING_CLIENT_SECRET"),
	)
	if err != nil {
		panic(err)
	}

	// unloved, err := client.GetUnloved("Beardman75")
	// if err != nil {
	// 	panic(err)
	// }

	// for _, code := range unloved {
	// 	println(code)
	// }
}
