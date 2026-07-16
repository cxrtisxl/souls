package tools

import "math/rand/v2"

func GenID() (id string) {
	wl := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-"
	for range 11 {
		j := rand.UintN(64)
		id += wl[j : j+1]
	}
	return id
}
