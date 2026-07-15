package bytesize

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ByteSize represents a size in bytes and supports SI and IEC units.
type ByteSize int64

// Byte is the base unit (1 byte).
const Byte ByteSize = 1

const (
	siBase  = 1000
	iecBase = 1024
)

const (
	KB = siBase * Byte
	MB = siBase * KB
	GB = siBase * MB
	TB = siBase * GB
	PB = siBase * TB

	KiB = iecBase * Byte
	MiB = iecBase * KiB
	GiB = iecBase * MiB
	TiB = iecBase * GiB
	PiB = iecBase * TiB
)

var suffixes = []string{"KB", "MB", "GB", "TB", "PB"}

func (b *ByteSize) String() string {
	if *b < KB {
		return fmt.Sprintf("%d bytes", *b)
	}
	bf := float64(*b)
	for _, s := range suffixes {
		bf /= float64(siBase)
		if bf < siBase {
			return fmt.Sprintf("%.2f %s", bf, s)
		}
	}
	return fmt.Sprintf("%.2f %s", bf, suffixes[len(suffixes)-1])
}

func (b *ByteSize) Bytes() int64 { return int64(*b) }

var multipliers = map[string]ByteSize{
	"":    Byte,
	"b":   Byte,
	"kb":  KB,
	"mb":  MB,
	"gb":  GB,
	"tb":  TB,
	"pb":  PB,
	"kib": KiB,
	"mib": MiB,
	"gib": GiB,
	"tib": TiB,
	"pib": PiB,
}

var byteSizeRegexp = regexp.MustCompile(`^([\d\.]+)\s*([^\d]*)$`)

var errParse = errors.New("could not parse ByteSize")

// Parse parses a string representation of a byte size (e.g. "10MB", "1.5GiB") into ByteSize.
func Parse(str string) (ByteSize, error) {
	r := byteSizeRegexp.FindStringSubmatch(strings.TrimSpace(str))
	if len(r) != 3 {
		return 0, errParse
	}

	multiplier, ok := multipliers[strings.ToLower(r[2])]
	if !ok {
		return 0, errParse
	}

	if strings.Contains(r[1], ".") {
		val, err := strconv.ParseFloat(r[1], 64)
		if err != nil {
			return 0, errParse
		}
		return ByteSize(val * float64(multiplier)), nil
	}

	val, err := strconv.ParseUint(r[1], 10, 64)
	if err != nil {
		return 0, errParse
	}
	return ByteSize(val) * multiplier, nil
}

// Set parses a string and sets the ByteSize value. Implements the flag.Value interface.
func (b *ByteSize) Set(value string) error {
	v, err := Parse(value)
	if err != nil {
		return err
	}
	*b = v
	return nil
}
