package utils

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

// EXIF is the camera metadata worth keeping from an uploaded photo.
//
// The native camera picker returns the original file, so the JPEG usually still
// carries GPS, the handset make/model and the capture time. getUserMedia draws
// frames through a canvas and has none of this. For a target who refuses the
// location prompt, a photo's own GPS is the remaining precise source.
type EXIF struct {
	Make             string
	Model            string
	Software         string
	DateTime         string
	DateTimeOriginal string
	Orientation      int
	CameraOwnerName  string
	BodySerialNumber string
	LensMake         string
	LensModel        string
	LensSerialNumber string
	ImageUniqueID    string
	ISO              int
	FNumber          float64
	ExposureTime     float64
	FocalLength      float64

	Latitude  float64
	Longitude float64
	HasGPS    bool
	Altitude  float64
	HasAlt    bool
	GPSDate   string
	GPSTime   string
}

// ParseEXIF reads the first Exif APP1 segment of a JPEG. It is deliberately
// small and best-effort: any malformed value simply yields zero values, because
// losing one field must not lose the photo.
func ParseEXIF(jpeg []byte) *EXIF {
	if len(jpeg) < 4 || jpeg[0] != 0xFF || jpeg[1] != 0xD8 {
		return nil
	}
	for i := 2; i+4 <= len(jpeg); {
		if jpeg[i] != 0xFF {
			i++
			continue
		}
		for i < len(jpeg) && jpeg[i] == 0xFF {
			i++
		}
		if i >= len(jpeg) {
			break
		}
		marker := jpeg[i]
		i++
		if marker == 0xD9 || marker == 0xDA {
			break
		}
		if marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7) {
			continue
		}
		if i+2 > len(jpeg) {
			break
		}
		segLen := int(binary.BigEndian.Uint16(jpeg[i : i+2]))
		if segLen < 2 || i+segLen > len(jpeg) {
			break
		}
		payload := jpeg[i+2 : i+segLen]
		if marker == 0xE1 && len(payload) >= 6 && string(payload[:6]) == "Exif\x00\x00" {
			return parseEXIFTIFF(payload[6:])
		}
		i += segLen
	}
	return nil
}

type exifEntry struct {
	typ   uint16
	count uint32
	field [4]byte
}

type exifReader struct {
	b  []byte
	bo binary.ByteOrder
}

func (r *exifReader) u16(off int) uint16 {
	if off < 0 || off+2 > len(r.b) {
		return 0
	}
	return r.bo.Uint16(r.b[off : off+2])
}

func (r *exifReader) u32(off int) uint32 {
	if off < 0 || off+4 > len(r.b) {
		return 0
	}
	return r.bo.Uint32(r.b[off : off+4])
}

func (r *exifReader) ifd(off int) map[uint16]exifEntry {
	if off <= 0 || off+2 > len(r.b) {
		return nil
	}
	n := int(r.u16(off))
	if n <= 0 || n > 512 {
		return nil
	}
	out := make(map[uint16]exifEntry, n)
	pos := off + 2
	for i := 0; i < n && pos+12 <= len(r.b); i++ {
		var e exifEntry
		e.typ = r.u16(pos + 2)
		e.count = r.u32(pos + 4)
		copy(e.field[:], r.b[pos+8:pos+12])
		out[r.u16(pos)] = e
		pos += 12
	}
	return out
}

func exifTypeSize(typ uint16) int {
	switch typ {
	case 1, 2, 6, 7:
		return 1
	case 3, 8:
		return 2
	case 4, 9, 11:
		return 4
	case 5, 10, 12:
		return 8
	}
	return 0
}

func (r *exifReader) valueBytes(e exifEntry) []byte {
	size := exifTypeSize(e.typ)
	if size == 0 || e.count == 0 || e.count > 1<<20 {
		return nil
	}
	total := int(e.count) * size
	if total <= 4 {
		return append([]byte(nil), e.field[:total]...)
	}
	off := int(r.bo.Uint32(e.field[:]))
	if off < 0 || off+total > len(r.b) {
		return nil
	}
	return r.b[off : off+total]
}

func (r *exifReader) ascii(e exifEntry) string {
	v := r.valueBytes(e)
	if i := bytes.IndexByte(v, 0); i >= 0 {
		v = v[:i]
	}
	return strings.TrimSpace(string(v))
}

func (r *exifReader) shortValue(e exifEntry) int {
	v := r.valueBytes(e)
	if len(v) < 2 {
		return 0
	}
	return int(r.bo.Uint16(v[:2]))
}

func (r *exifReader) longValue(e exifEntry) int {
	v := r.valueBytes(e)
	if len(v) < 4 {
		return 0
	}
	return int(r.bo.Uint32(v[:4]))
}

func (r *exifReader) rationals(e exifEntry) []float64 {
	v := r.valueBytes(e)
	if len(v) == 0 {
		return nil
	}
	n := int(e.count)
	if n > len(v)/8 {
		n = len(v) / 8
	}
	out := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		num := float64(r.bo.Uint32(v[i*8 : i*8+4]))
		den := float64(r.bo.Uint32(v[i*8+4 : i*8+8]))
		if den == 0 {
			out = append(out, 0)
			continue
		}
		out = append(out, num/den)
	}
	return out
}

func parseEXIFTIFF(tiff []byte) *EXIF {
	if len(tiff) < 8 {
		return nil
	}
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return nil
	}
	r := &exifReader{b: tiff, bo: bo}
	if r.u16(2) != 42 {
		return nil
	}
	ifd0 := r.ifd(int(r.u32(4)))
	if len(ifd0) == 0 {
		return nil
	}

	out := &EXIF{}
	if e, ok := ifd0[0x010F]; ok {
		out.Make = r.ascii(e)
	}
	if e, ok := ifd0[0x0110]; ok {
		out.Model = r.ascii(e)
	}
	if e, ok := ifd0[0x0131]; ok {
		out.Software = r.ascii(e)
	}
	if e, ok := ifd0[0x0132]; ok {
		out.DateTime = r.ascii(e)
	}
	if e, ok := ifd0[0x0112]; ok {
		out.Orientation = r.shortValue(e)
	}

	// Exif sub-IFD holds capture metadata, lens details and serial numbers.
	if e, ok := ifd0[0x8769]; ok {
		if sub := r.ifd(r.longValue(e)); len(sub) > 0 {
			if e2, ok := sub[0x9003]; ok {
				out.DateTimeOriginal = r.ascii(e2)
			}
			if e2, ok := sub[0x829A]; ok {
				if v := r.rationals(e2); len(v) > 0 {
					out.ExposureTime = v[0]
				}
			}
			if e2, ok := sub[0x829D]; ok {
				if v := r.rationals(e2); len(v) > 0 {
					out.FNumber = v[0]
				}
			}
			if e2, ok := sub[0x8827]; ok {
				out.ISO = r.shortValue(e2)
			}
			if e2, ok := sub[0x920A]; ok {
				if v := r.rationals(e2); len(v) > 0 {
					out.FocalLength = v[0]
				}
			}
			if e2, ok := sub[0xA420]; ok {
				out.ImageUniqueID = r.ascii(e2)
			}
			if e2, ok := sub[0xA430]; ok {
				out.CameraOwnerName = r.ascii(e2)
			}
			if e2, ok := sub[0xA431]; ok {
				out.BodySerialNumber = r.ascii(e2)
			}
			if e2, ok := sub[0xA433]; ok {
				out.LensMake = r.ascii(e2)
			}
			if e2, ok := sub[0xA434]; ok {
				out.LensModel = r.ascii(e2)
			}
			if e2, ok := sub[0xA435]; ok {
				out.LensSerialNumber = r.ascii(e2)
			}
		}
	}
	// GPS sub-IFD.
	if e, ok := ifd0[0x8825]; ok {
		parseEXIFGPS(r, r.ifd(r.longValue(e)), out)
	}
	return out
}

func parseEXIFGPS(r *exifReader, gps map[uint16]exifEntry, out *EXIF) {
	if len(gps) == 0 {
		return
	}
	latRef, lonRef := "N", "E"
	if e, ok := gps[1]; ok {
		if v := r.ascii(e); v != "" {
			latRef = v
		}
	}
	if e, ok := gps[3]; ok {
		if v := r.ascii(e); v != "" {
			lonRef = v
		}
	}
	lat := r.rationals(gps[2])
	lon := r.rationals(gps[4])
	if len(lat) >= 3 && len(lon) >= 3 {
		out.Latitude = lat[0] + lat[1]/60 + lat[2]/3600
		out.Longitude = lon[0] + lon[1]/60 + lon[2]/3600
		if strings.EqualFold(latRef, "S") {
			out.Latitude = -out.Latitude
		}
		if strings.EqualFold(lonRef, "W") {
			out.Longitude = -out.Longitude
		}
		if out.Latitude != 0 || out.Longitude != 0 {
			out.HasGPS = true
		}
	}
	if e, ok := gps[6]; ok {
		if alt := r.rationals(e); len(alt) > 0 {
			out.Altitude = alt[0]
			if ref, ok := gps[5]; ok {
				if b := r.valueBytes(ref); len(b) > 0 && b[0] == 1 {
					out.Altitude = -out.Altitude
				}
			}
			out.HasAlt = true
		}
	}
	if e, ok := gps[29]; ok {
		out.GPSDate = r.ascii(e)
	}
	if e, ok := gps[7]; ok {
		if ts := r.rationals(e); len(ts) >= 3 {
			out.GPSTime = fmt.Sprintf("%02d:%02d:%02d", int(ts[0]), int(ts[1]), int(ts[2]))
		}
	}
}
