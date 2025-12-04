package main

import (
	"log"
	"mjolnir-backend/caching"
	"mjolnir-backend/preprocess"
	"mjolnir-backend/train"
)

func main() {
	pathData := "data"
	cacheLocation := pathData+"/"+"cache"

	mapper, _ := preprocess.LoadMapper(pathData+"/"+"mapper.json")
	result, _ := train.Build(mapper, train.Options{
		LocationData: pathData,
		PCAComponents: 50,
		LSAComponents: 50,
	})

	if err := caching.Save(cacheLocation, result.PCA, result.LSA); err != nil {
		log.Fatalf("Error: %v", err)
	}

	log.Printf("1. PCA duration: %v\n2. LSA duration: %v\n3. Total: %v\n", result.PCADuration, result.LSADuration,result.PCADuration+result.LSADuration)
}
