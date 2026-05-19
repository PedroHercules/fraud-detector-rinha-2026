package main

import (
	"flag"
	"log"
	"time"

	"rinha-backend-2026/internal/fraud"
)

func main() {
	inputPath := flag.String("input", "resources/references.json.gz", "gzipped JSON dataset path")
	vectorsPath := flag.String("vectors", "resources/vectors.u16", "output quantized vectors path")
	labelsPath := flag.String("labels", "resources/labels.bin", "output labels path")
	flag.Parse()

	start := time.Now()

	total, err := fraud.WriteDatasetBinaryFromGzip(*inputPath, *vectorsPath, *labelsPath)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("converted %d references in %s", total, time.Since(start))
}
