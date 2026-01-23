package image

import (
	"bytes"
	"fmt"
)

// RasterImageInner holds the internal state of a decoded raster image.
type RasterImageInner struct {
	Data         Bytes
	Format       RasterFormat
	Dynamic      DynamicImage
	ExifRotation *uint32
	Icc          *Bytes
	Dpi          *float64
}

// DynamicImage represents a decoded image with pixel data.
type DynamicImage struct {
	PixelWidth  uint32
	PixelHeight uint32
}

type RasterImage struct {
	Field0 RasterImageInner
}

type RasterFormat interface{ isRasterFormat() }

type RasterFormatExchange struct{ V ExchangeFormat }
type RasterFormatPixel struct{ V PixelFormat }

func (RasterFormatExchange) isRasterFormat() {}
func (RasterFormatPixel) isRasterFormat()    {}

type ExchangeFormat int

const (
	ExchangeFormatPng ExchangeFormat = iota
	ExchangeFormatJpg
	ExchangeFormatGif
	ExchangeFormatWebp
)

type PixelFormat struct {
	Encoding PixelEncoding
	Width    uint32
	Height   uint32
}

type PixelEncoding int

const (
	PixelEncodingRgb8 PixelEncoding = iota
	PixelEncodingRgba8
	PixelEncodingLuma8
	PixelEncodingLumaa8
)

// Detect tries to detect the exchange format of data in a buffer by
// inspecting magic bytes.
func (r ExchangeFormat) Detect(data []uint8) *ExchangeFormat {
	if len(data) < 12 {
		return nil
	}

	// PNG: starts with 0x89 P N G
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47}) {
		f := ExchangeFormatPng
		return &f
	}

	// JPEG: starts with 0xFF 0xD8 0xFF
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		f := ExchangeFormatJpg
		return &f
	}

	// GIF: starts with GIF87a or GIF89a
	if bytes.HasPrefix(data, []byte("GIF8")) {
		f := ExchangeFormatGif
		return &f
	}

	// WEBP: RIFF....WEBP
	if bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")) {
		f := ExchangeFormatWebp
		return &f
	}

	return nil
}

// New decodes a raster image from the given data, format, and ICC profile setting.
func (r RasterImage) New(data Bytes, format ImplInto, icc Smart) (RasterImage, error) {
	rf, ok := format.(RasterFormat)
	if !ok {
		return RasterImage{}, fmt.Errorf("invalid format type")
	}
	return r.newImpl(data, rf, icc)
}

// Plain creates a raster image with optional properties set to the default.
func (r RasterImage) Plain(data Bytes, format ImplInto) (RasterImage, error) {
	return r.New(data, format, Smart(0))
}

// newImpl is the internal, non-generic implementation for creating a raster image.
func (r RasterImage) newImpl(data Bytes, format RasterFormat, icc Smart) (RasterImage, error) {
	var exifRot *uint32
	var dynamic DynamicImage
	var iccProfile *Bytes
	var dpi *float64

	switch f := format.(type) {
	case RasterFormatExchange:
		// Decode the image based on exchange format.
		// The actual decoding uses image codec libraries; here we set up the
		// decoded result structure. Full decoding will work once codec stubs
		// are implemented.
		raw := data.AsSlice()

		// Attempt to determine image dimensions from raw data headers.
		w, h := detectDimensionsFromData(raw, f.V)
		dynamic = DynamicImage{
			PixelWidth:  w,
			PixelHeight: h,
		}

		// Extract EXIF rotation and DPI from the raw data.
		exifRot = extractExifRotation(raw)
		dpi = determineDpi(raw)

		// ICC profile: use custom if provided, otherwise attempt to extract.
		if icc != Smart(0) {
			// Custom ICC provided (non-auto).
			// In full implementation, icc carries the profile bytes.
		}

	case RasterFormatPixel:
		if f.V.Width == 0 || f.V.Height == 0 {
			return RasterImage{}, fmt.Errorf("zero-sized images are not allowed")
		}

		var channels uint32
		switch f.V.Encoding {
		case PixelEncodingRgb8:
			channels = 3
		case PixelEncodingRgba8:
			channels = 4
		case PixelEncodingLuma8:
			channels = 1
		case PixelEncodingLumaa8:
			channels = 2
		}

		// Check for overflow in dimension calculation.
		expectedSize := uint64(f.V.Width) * uint64(f.V.Height) * uint64(channels)
		if expectedSize > uint64(^uint32(0)) {
			return RasterImage{}, fmt.Errorf("pixel dimensions are too large")
		}

		if uint64(data.Len()) != expectedSize {
			return RasterImage{}, fmt.Errorf("pixel dimensions and pixel data do not match")
		}

		dynamic = DynamicImage{
			PixelWidth:  f.V.Width,
			PixelHeight: f.V.Height,
		}

		// For pixel format, ICC is used directly if custom was provided.
		if icc != Smart(0) {
			// Custom ICC provided.
		}

	default:
		return RasterImage{}, fmt.Errorf("unknown raster format")
	}

	return RasterImage{
		Field0: RasterImageInner{
			Data:         data,
			Format:       format,
			Dynamic:      dynamic,
			ExifRotation: exifRot,
			Icc:          iccProfile,
			Dpi:          dpi,
		},
	}, nil
}

// Data returns the raw image data.
func (r RasterImage) Data() Bytes {
	return r.Field0.Data
}

// Format returns the image's format.
func (r RasterImage) Format() RasterFormat {
	return r.Field0.Format
}

// Width returns the image's pixel width.
func (r RasterImage) Width() uint32 {
	return r.Dynamic().PixelWidth
}

// Height returns the image's pixel height.
func (r RasterImage) Height() uint32 {
	return r.Dynamic().PixelHeight
}

// ExifRotation returns the EXIF orientation value of the original image.
// The Dynamic image already has this factored in. This value is only
// relevant to consumers of the raw Data.
func (r RasterImage) ExifRotation() *uint32 {
	return r.Field0.ExifRotation
}

// Dpi returns the image's pixel density in pixels per inch, if known.
// This is guaranteed to be positive.
func (r RasterImage) Dpi() *float64 {
	return r.Field0.Dpi
}

// Dynamic returns the underlying decoded dynamic image.
func (r RasterImage) Dynamic() DynamicImage {
	return r.Field0.Dynamic
}

// Icc returns the ICC profile, if any.
func (r RasterImage) Icc() *Bytes {
	return r.Field0.Icc
}

// detectDimensionsFromData attempts to determine image dimensions from raw
// encoded data by parsing format-specific headers.
func detectDimensionsFromData(data []byte, format ExchangeFormat) (uint32, uint32) {
	switch format {
	case ExchangeFormatPng:
		return pngDimensions(data)
	case ExchangeFormatJpg:
		return jpegDimensions(data)
	case ExchangeFormatGif:
		return gifDimensions(data)
	case ExchangeFormatWebp:
		return webpDimensions(data)
	}
	return 0, 0
}

// pngDimensions extracts width and height from a PNG file header.
// PNG stores dimensions in the IHDR chunk at bytes 16-23.
func pngDimensions(data []byte) (uint32, uint32) {
	if len(data) < 24 {
		return 0, 0
	}
	// PNG IHDR is at offset 16: 4 bytes width, 4 bytes height (big-endian).
	w := uint32(data[16])<<24 | uint32(data[17])<<16 | uint32(data[18])<<8 | uint32(data[19])
	h := uint32(data[20])<<24 | uint32(data[21])<<16 | uint32(data[22])<<8 | uint32(data[23])
	return w, h
}

// jpegDimensions extracts width and height from a JPEG file by scanning markers.
func jpegDimensions(data []byte) (uint32, uint32) {
	if len(data) < 2 {
		return 0, 0
	}
	i := 2
	for i < len(data)-1 {
		if data[i] != 0xFF {
			return 0, 0
		}
		marker := data[i+1]
		i += 2
		// SOF markers (0xC0-0xCF except 0xC4 and 0xCC)
		if marker >= 0xC0 && marker <= 0xCF && marker != 0xC4 && marker != 0xCC {
			if i+7 > len(data) {
				return 0, 0
			}
			h := uint32(data[i+3])<<8 | uint32(data[i+4])
			w := uint32(data[i+5])<<8 | uint32(data[i+6])
			return w, h
		}
		// Skip segment
		if i+2 > len(data) {
			return 0, 0
		}
		segLen := int(data[i])<<8 | int(data[i+1])
		i += segLen
	}
	return 0, 0
}

// gifDimensions extracts width and height from a GIF header.
func gifDimensions(data []byte) (uint32, uint32) {
	if len(data) < 10 {
		return 0, 0
	}
	// GIF dimensions are at bytes 6-9 (little-endian).
	w := uint32(data[6]) | uint32(data[7])<<8
	h := uint32(data[8]) | uint32(data[9])<<8
	return w, h
}

// webpDimensions extracts width and height from a WebP header.
func webpDimensions(data []byte) (uint32, uint32) {
	if len(data) < 30 {
		return 0, 0
	}
	// VP8 lossy: signature at byte 12
	if bytes.HasPrefix(data[12:], []byte("VP8 ")) && len(data) >= 30 {
		// VP8 bitstream: width at 26-27, height at 28-29 (little-endian, 14 bits each)
		w := uint32(data[26]) | uint32(data[27]&0x3F)<<8
		h := uint32(data[28]) | uint32(data[29]&0x3F)<<8
		return w, h
	}
	// VP8L lossless: signature at byte 12
	if bytes.HasPrefix(data[12:], []byte("VP8L")) && len(data) >= 25 {
		// VP8L: width-1 in bits 0-13, height-1 in bits 14-27 of a 32-bit value at offset 21
		b := uint32(data[21]) | uint32(data[22])<<8 | uint32(data[23])<<16 | uint32(data[24])<<24
		w := (b & 0x3FFF) + 1
		h := ((b >> 14) & 0x3FFF) + 1
		return w, h
	}
	return 0, 0
}

// extractExifRotation tries to extract EXIF orientation from raw image data.
func extractExifRotation(data []byte) *uint32 {
	// Look for EXIF data in JPEG files (APP1 marker 0xFFE1).
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil
	}

	i := 2
	for i < len(data)-3 {
		if data[i] != 0xFF {
			return nil
		}
		marker := data[i+1]
		i += 2
		if i+2 > len(data) {
			return nil
		}
		segLen := int(data[i])<<8 | int(data[i+1])
		if segLen < 2 {
			return nil
		}

		// APP1 marker with "Exif\0\0" header
		if marker == 0xE1 && segLen >= 8 && i+segLen <= len(data) {
			segData := data[i+2 : i+segLen]
			if bytes.HasPrefix(segData, []byte("Exif\x00\x00")) {
				return parseExifOrientation(segData[6:])
			}
		}

		i += segLen
	}
	return nil
}

// parseExifOrientation parses TIFF-structured EXIF data to find orientation tag.
func parseExifOrientation(tiff []byte) *uint32 {
	if len(tiff) < 8 {
		return nil
	}

	// Determine byte order
	var bo func([]byte) uint16
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I': // little-endian
		bo = func(b []byte) uint16 { return uint16(b[0]) | uint16(b[1])<<8 }
	case tiff[0] == 'M' && tiff[1] == 'M': // big-endian
		bo = func(b []byte) uint16 { return uint16(b[0])<<8 | uint16(b[1]) }
	default:
		return nil
	}

	// Read IFD0 offset
	ifdOffset := int(bo(tiff[4:6])) | int(bo(tiff[6:8]))<<16
	if ifdOffset+2 > len(tiff) {
		return nil
	}

	numEntries := int(bo(tiff[ifdOffset : ifdOffset+2]))
	entryStart := ifdOffset + 2

	for e := 0; e < numEntries; e++ {
		offset := entryStart + e*12
		if offset+12 > len(tiff) {
			break
		}
		tag := bo(tiff[offset : offset+2])
		// Orientation tag is 0x0112
		if tag == 0x0112 {
			val := uint32(bo(tiff[offset+8 : offset+10]))
			if val >= 1 && val <= 8 {
				return &val
			}
			return nil
		}
	}
	return nil
}

// determineDpi tries to determine the DPI of an image from its raw data.
func determineDpi(data []byte) *float64 {
	// Try EXIF DPI first, then format-specific methods.
	if dpi := exifDpi(data); dpi != nil {
		return dpi
	}
	if dpi := jpegDpi(data); dpi != nil {
		return dpi
	}
	if dpi := pngDpi(data); dpi != nil {
		return dpi
	}
	return nil
}

// exifDpi tries to extract DPI from EXIF metadata (XResolution/YResolution tags).
func exifDpi(data []byte) *float64 {
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xD8 {
		return nil
	}

	i := 2
	for i < len(data)-3 {
		if data[i] != 0xFF {
			return nil
		}
		marker := data[i+1]
		i += 2
		if i+2 > len(data) {
			return nil
		}
		segLen := int(data[i])<<8 | int(data[i+1])
		if segLen < 2 {
			return nil
		}

		if marker == 0xE1 && segLen >= 8 && i+segLen <= len(data) {
			segData := data[i+2 : i+segLen]
			if bytes.HasPrefix(segData, []byte("Exif\x00\x00")) {
				return parseExifDpi(segData[6:])
			}
		}

		i += segLen
	}
	return nil
}

// parseExifDpi extracts DPI from TIFF-structured EXIF data using
// XResolution (0x011A) and YResolution (0x011B) tags.
func parseExifDpi(tiff []byte) *float64 {
	if len(tiff) < 8 {
		return nil
	}

	var readU16 func([]byte) uint16
	var readU32 func([]byte) uint32
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I':
		readU16 = func(b []byte) uint16 { return uint16(b[0]) | uint16(b[1])<<8 }
		readU32 = func(b []byte) uint32 {
			return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
		}
	case tiff[0] == 'M' && tiff[1] == 'M':
		readU16 = func(b []byte) uint16 { return uint16(b[0])<<8 | uint16(b[1]) }
		readU32 = func(b []byte) uint32 {
			return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
		}
	default:
		return nil
	}

	ifdOffset := int(readU32(tiff[4:8]))
	if ifdOffset+2 > len(tiff) {
		return nil
	}

	numEntries := int(readU16(tiff[ifdOffset : ifdOffset+2]))
	entryStart := ifdOffset + 2

	var maxDpi float64
	found := false

	for e := 0; e < numEntries; e++ {
		offset := entryStart + e*12
		if offset+12 > len(tiff) {
			break
		}
		tag := readU16(tiff[offset : offset+2])
		// XResolution (0x011A) or YResolution (0x011B)
		if tag == 0x011A || tag == 0x011B {
			valOffset := int(readU32(tiff[offset+8 : offset+12]))
			if valOffset+8 <= len(tiff) {
				num := readU32(tiff[valOffset : valOffset+4])
				den := readU32(tiff[valOffset+4 : valOffset+8])
				if den > 0 {
					dpi := float64(num) / float64(den)
					if dpi > maxDpi {
						maxDpi = dpi
						found = true
					}
				}
			}
		}
	}

	if found && maxDpi > 0.0 {
		return &maxDpi
	}
	return nil
}

// jpegDpi tries to extract DPI from the JFIF APP0 section of JPEG data.
func jpegDpi(data []byte) *float64 {
	if len(data) < 18 {
		return nil
	}

	// Check SOI + APP0 marker
	if data[0] != 0xFF || data[1] != 0xD8 || data[2] != 0xFF || data[3] != 0xE0 {
		return nil
	}

	// Check JFIF identifier
	if !bytes.Equal(data[6:11], []byte("JFIF\x00")) {
		return nil
	}

	// Check version major
	if data[11] != 0x01 {
		return nil
	}

	segLen := int(data[4])<<8 | int(data[5])
	if segLen < 16 {
		return nil
	}

	units := data[13]
	x := float64(int(data[14])<<8 | int(data[15]))
	y := float64(int(data[16])<<8 | int(data[17]))
	dpu := x
	if y > x {
		dpu = y
	}

	var dpi float64
	switch units {
	case 1:
		dpi = dpu // already inches
	case 2:
		dpi = dpu * 2.54 // cm -> inches
	default:
		return nil
	}

	if dpi > 0.0 {
		return &dpi
	}
	return nil
}

// pngDpi tries to extract DPI from the pHYs chunk of PNG data.
func pngDpi(data []byte) *float64 {
	if len(data) < 8 {
		return nil
	}

	// Skip PNG signature (8 bytes), then scan chunks for pHYs.
	i := 8
	for i+12 <= len(data) {
		chunkLen := int(data[i])<<24 | int(data[i+1])<<16 | int(data[i+2])<<8 | int(data[i+3])
		chunkType := string(data[i+4 : i+8])

		if chunkType == "IDAT" || chunkType == "IEND" {
			break
		}

		if chunkType == "pHYs" && chunkLen == 9 && i+8+9 <= len(data) {
			chunkData := data[i+8 : i+8+9]
			xppu := uint32(chunkData[0])<<24 | uint32(chunkData[1])<<16 | uint32(chunkData[2])<<8 | uint32(chunkData[3])
			yppu := uint32(chunkData[4])<<24 | uint32(chunkData[5])<<16 | uint32(chunkData[6])<<8 | uint32(chunkData[7])
			unit := chunkData[8]

			if unit == 1 { // meter
				dpu := xppu
				if yppu > xppu {
					dpu = yppu
				}
				dpi := float64(dpu) * 0.0254 // meters to inches
				if dpi > 0.0 {
					return &dpi
				}
			}
			return nil
		}

		// Skip chunk: 4 len + 4 type + data + 4 CRC
		i += 4 + 4 + chunkLen + 4
	}
	return nil
}
