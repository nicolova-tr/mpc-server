package main

import (
	"fmt"
	"log"
	"time"

	"github.com/bnb-chain/tss-lib/v2/ecdsa/keygen"
)

func main() {
	preParams, _ := keygen.GeneratePreParams(5 * time.Millisecond)
	if preParams == nil {
		log.Fatalf("Pre params is null")
	}
	fmt.Printf("pre params -- P=%s Q=%s\n", preParams.P, preParams.Q)
}
