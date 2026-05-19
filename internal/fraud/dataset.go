package fraud

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
)

const vectorDimensions = 14
const maxQuantizedValue = 65535

func LoadDatasetFromGzip(path string) (Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return Dataset{}, err
	}
	defer file.Close()

	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return Dataset{}, err
	}
	defer gzipReader.Close()

	return LoadDatasetStreaming(gzipReader)
}

func LoadDatasetBinary(vectorsPath, labelsPath string) (Dataset, error) {
	labels, err := os.ReadFile(labelsPath)
	if err != nil {
		return Dataset{}, err
	}

	vectorFile, err := os.Open(vectorsPath)
	if err != nil {
		return Dataset{}, err
	}
	defer vectorFile.Close()

	stat, err := vectorFile.Stat()
	if err != nil {
		return Dataset{}, err
	}

	if stat.Size()%2 != 0 {
		return Dataset{}, fmt.Errorf("invalid vector file size: %d", stat.Size())
	}

	vectorCount := int(stat.Size() / 2)
	if vectorCount != len(labels)*vectorDimensions {
		return Dataset{}, fmt.Errorf("vectors/labels length mismatch: %d vectors for %d labels", vectorCount, len(labels))
	}

	vectors := make([]uint16, vectorCount)
	buffer := make([]byte, 64*1024)
	index := 0

	for {
		n, err := vectorFile.Read(buffer)
		if n > 0 {
			if n%2 != 0 {
				return Dataset{}, fmt.Errorf("unaligned vector read")
			}

			for i := 0; i < n; i += 2 {
				vectors[index] = binary.LittleEndian.Uint16(buffer[i : i+2])
				index++
			}
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			return Dataset{}, err
		}
	}

	return Dataset{
		Vectors: vectors,
		Labels:  labels,
	}, nil
}

func LoadDatasetStreaming(reader io.Reader) (Dataset, error) {
	decoder := json.NewDecoder(reader)

	token, err := decoder.Token()
	if err != nil {
		return Dataset{}, err
	}

	if delimiter, ok := token.(json.Delim); !ok || delimiter != '[' {
		return Dataset{}, fmt.Errorf("expected JSON array")
	}

	dataset := Dataset{
		Vectors: make([]uint16, 0, 3_000_000*vectorDimensions),
		Labels:  make([]byte, 0, 3_000_000),
	}

	for decoder.More() {
		var ref Reference

		if err := decoder.Decode(&ref); err != nil {
			return Dataset{}, err
		}

		if len(ref.Vector) != vectorDimensions {
			return Dataset{}, fmt.Errorf("Expected vector of length %d, got %d", vectorDimensions, len(ref.Vector))
		}

		for _, value := range ref.Vector {
			dataset.Vectors = append(dataset.Vectors, QuantizeValue(value))
		}

		if ref.Label == "Fraud" {
			dataset.Labels = append(dataset.Labels, 1)
		} else {
			dataset.Labels = append(dataset.Labels, 0)
		}
	}

	token, err = decoder.Token()
	if err != nil {
		return Dataset{}, err
	}

	if delimiter, ok := token.(json.Delim); !ok || delimiter != ']' {
		return Dataset{}, fmt.Errorf("expected end of JSON array")
	}

	return dataset, nil
}

func WriteDatasetBinaryFromGzip(inputPath, vectorsPath, labelsPath string) (int, error) {
	input, err := os.Open(inputPath)
	if err != nil {
		return 0, err
	}
	defer input.Close()

	gzipReader, err := gzip.NewReader(input)
	if err != nil {
		return 0, err
	}
	defer gzipReader.Close()

	vectorsFile, err := os.Create(vectorsPath)
	if err != nil {
		return 0, err
	}
	defer vectorsFile.Close()

	labelsFile, err := os.Create(labelsPath)
	if err != nil {
		return 0, err
	}
	defer labelsFile.Close()

	vectorWriter := bufio.NewWriterSize(vectorsFile, 1024*1024)
	labelWriter := bufio.NewWriterSize(labelsFile, 1024*1024)

	total, err := WriteDatasetBinary(gzipReader, vectorWriter, labelWriter)
	if err != nil {
		return total, err
	}

	if err := vectorWriter.Flush(); err != nil {
		return total, err
	}

	if err := labelWriter.Flush(); err != nil {
		return total, err
	}

	return total, nil
}

func WriteDatasetBinary(reader io.Reader, vectorWriter io.Writer, labelWriter io.Writer) (int, error) {
	decoder := json.NewDecoder(reader)

	token, err := decoder.Token()
	if err != nil {
		return 0, err
	}

	if delimiter, ok := token.(json.Delim); !ok || delimiter != '[' {
		return 0, fmt.Errorf("expected JSON array")
	}

	var encoded [2]byte
	total := 0

	for decoder.More() {
		var ref Reference

		if err := decoder.Decode(&ref); err != nil {
			return total, err
		}

		if len(ref.Vector) != vectorDimensions {
			return total, fmt.Errorf("expected vector of length %d, got %d", vectorDimensions, len(ref.Vector))
		}

		for _, value := range ref.Vector {
			binary.LittleEndian.PutUint16(encoded[:], QuantizeValue(value))
			if _, err := vectorWriter.Write(encoded[:]); err != nil {
				return total, err
			}
		}

		label := byte(0)
		if ref.Label == "Fraud" {
			label = 1
		}

		if _, err := labelWriter.Write([]byte{label}); err != nil {
			return total, err
		}

		total++
	}

	token, err = decoder.Token()
	if err != nil {
		return total, err
	}

	if delimiter, ok := token.(json.Delim); !ok || delimiter != ']' {
		return total, fmt.Errorf("expected end of JSON array")
	}

	return total, nil
}

func QuantizeVector(vector [14]float32) [14]uint16 {
	return [14]uint16{
		QuantizeValue(vector[0]),
		QuantizeValue(vector[1]),
		QuantizeValue(vector[2]),
		QuantizeValue(vector[3]),
		QuantizeValue(vector[4]),
		QuantizeValue(vector[5]),
		QuantizeValue(vector[6]),
		QuantizeValue(vector[7]),
		QuantizeValue(vector[8]),
		QuantizeValue(vector[9]),
		QuantizeValue(vector[10]),
		QuantizeValue(vector[11]),
		QuantizeValue(vector[12]),
		QuantizeValue(vector[13]),
	}
}

func QuantizeValue(value float32) uint16 {
	if value < -1 {
		value = -1
	} else if value > 1 {
		value = 1
	}

	return uint16(math.Round(float64((value + 1) * (maxQuantizedValue / 2.0))))
}
