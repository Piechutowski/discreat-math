package pdffile

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"errors"
	"io"

	"github.com/Piechutowski/discreat-math/solutions/internal/pdfobject"
	"github.com/Piechutowski/volt/assert"
)

const (
	decodedBytesMax = 1 << 28
	filterCountMax  = 8
)

var (
	ErrFilterUnsupported = errors.New("nieobsługiwany filtr strumienia PDF")
	errDecodedTooLarge   = errors.New("rozpakowany strumień PDF jest zbyt duży")
	errPredictor         = errors.New("nieobsługiwany predyktor strumienia PDF")
	errFilterList        = errors.New("lista filtrów strumienia PDF jest nieprawidłowa")
)

func StreamDecode(stream pdfobject.Stream) ([]byte, error) {
	filters, parameters, err := filterList(stream.Dictionary)
	if err != nil {
		return nil, err
	}
	assert.That(len(filters) == len(parameters), "every filter has its parameters")
	data := stream.Data
	for index, filter := range filters {
		switch filter {
		case "FlateDecode", "Fl":
			inflated, err := inflate(data)
			if err != nil {
				return nil, err
			}
			data, err = predictorUndo(inflated, parameters[index])
			if err != nil {
				return nil, err
			}
		default:
			return nil, ErrFilterUnsupported
		}
	}
	return data, nil
}

func FilterNames(dictionary pdfobject.Dictionary) []string {
	filters, _, err := filterList(dictionary)
	if err != nil {
		return nil
	}
	return filters
}

func filterList(dictionary pdfobject.Dictionary) ([]string, []pdfobject.Dictionary, error) {
	value, ok := dictionary.Get("Filter")
	if !ok {
		return nil, nil, nil
	}
	parameterValue, _ := dictionary.Get("DecodeParms")
	if name, ok := value.(pdfobject.Name); ok {
		parameters, _ := parameterValue.(pdfobject.Dictionary)
		return []string{string(name)}, []pdfobject.Dictionary{parameters}, nil
	}
	array, ok := value.(pdfobject.Array)
	if !ok || len(array) > filterCountMax {
		return nil, nil, errFilterList
	}
	parameterArray, _ := parameterValue.(pdfobject.Array)
	filters := make([]string, 0, len(array))
	parameters := make([]pdfobject.Dictionary, 0, len(array))
	for index, item := range array {
		name, ok := item.(pdfobject.Name)
		if !ok {
			return nil, nil, errFilterList
		}
		filters = append(filters, string(name))
		parameter := pdfobject.Dictionary{}
		if index < len(parameterArray) {
			parameter, _ = parameterArray[index].(pdfobject.Dictionary)
		}
		parameters = append(parameters, parameter)
	}
	return filters, parameters, nil
}

func inflate(data []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return inflateRaw(data)
	}

	defer func() { _ = reader.Close() }()

	inflated, err := io.ReadAll(io.LimitReader(reader, decodedBytesMax+1))
	if len(inflated) > decodedBytesMax {
		return nil, errDecodedTooLarge
	}
	if err != nil && len(inflated) == 0 {
		return nil, err
	}
	return inflated, nil
}

func inflateRaw(data []byte) ([]byte, error) {
	reader := flate.NewReader(bytes.NewReader(data))

	defer func() { _ = reader.Close() }()

	inflated, err := io.ReadAll(io.LimitReader(reader, decodedBytesMax+1))
	if len(inflated) > decodedBytesMax {
		return nil, errDecodedTooLarge
	}
	if err != nil && len(inflated) == 0 {
		return nil, err
	}
	return inflated, nil
}

func Deflate(data []byte) []byte {
	var buffer bytes.Buffer
	writer, err := zlib.NewWriterLevel(&buffer, zlib.BestCompression)
	assert.That(err == nil, "the compression level is valid")
	_, err = writer.Write(data)
	assert.That(err == nil, "writing to memory cannot fail")
	err = writer.Close()
	assert.That(err == nil, "closing a writer to memory cannot fail")
	return buffer.Bytes()
}

func integerOr(dictionary pdfobject.Dictionary, key string, fallback int) int {
	value, ok := dictionary.Get(key)
	if !ok {
		return fallback
	}
	integer, ok := value.(pdfobject.Integer)
	if !ok || integer < 0 || integer > 1<<20 {
		return fallback
	}
	return int(integer)
}

func predictorUndo(data []byte, parameters pdfobject.Dictionary) ([]byte, error) {
	predictor := integerOr(parameters, "Predictor", 1)
	if predictor == 1 {
		return data, nil
	}
	if predictor < 10 {
		return nil, errPredictor
	}
	colors := integerOr(parameters, "Colors", 1)
	bits := integerOr(parameters, "BitsPerComponent", 8)
	columns := integerOr(parameters, "Columns", 1)
	rowBytes := (colors*bits*columns + 7) / 8
	pixelBytes := max((colors*bits+7)/8, 1)
	if rowBytes == 0 {
		return nil, errPredictor
	}
	rowCount := len(data) / (rowBytes + 1)
	decoded := make([]byte, rowCount*rowBytes)
	previous := make([]byte, rowBytes)
	for row := range rowCount {
		source := data[row*(rowBytes+1) : (row+1)*(rowBytes+1)]
		target, ok := pngRowUndo(source[0], source[1:], previous, pixelBytes)
		if !ok {
			return nil, errPredictor
		}
		copy(decoded[row*rowBytes:(row+1)*rowBytes], target)
		previous = target
	}
	assert.That(len(decoded) == rowCount*rowBytes, "every row is decoded")
	return decoded, nil
}

func pngRowUndo(filter byte, source []byte, previous []byte, pixelBytes int) ([]byte, bool) {
	assert.That(len(previous) == len(source), "the previous row has the same length")
	assert.That(pixelBytes > 0, "a pixel has at least one byte")
	target := make([]byte, len(source))
	for index := range source {
		left := byte(0)
		upperLeft := byte(0)
		if index >= pixelBytes {
			left = target[index-pixelBytes]
			upperLeft = previous[index-pixelBytes]
		}
		up := previous[index]
		switch filter {
		case 0:
			target[index] = source[index]
		case 1:
			target[index] = source[index] + left
		case 2:
			target[index] = source[index] + up
		case 3:
			target[index] = source[index] + byte((int(left)+int(up))/2)
		case 4:
			target[index] = source[index] + paeth(left, up, upperLeft)
		default:
			return nil, false
		}
	}
	return target, true
}

func paeth(left byte, up byte, upperLeft byte) byte {
	estimate := int(left) + int(up) - int(upperLeft)
	distanceLeft := abs(estimate - int(left))
	distanceUp := abs(estimate - int(up))
	distanceUpperLeft := abs(estimate - int(upperLeft))
	if distanceLeft <= distanceUp && distanceLeft <= distanceUpperLeft {
		return left
	}
	if distanceUp <= distanceUpperLeft {
		return up
	}
	return upperLeft
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
