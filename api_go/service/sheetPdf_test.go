package service

import "testing"

func TestPhotoRotation(t *testing.T) {
	exif := func(value byte) []byte {
		return append([]byte("\xff\xd8\xff\xe0\x00\x04JF\xff\xe1\x00\x22Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00"),
			0x12, 1, 3, 0, 1, 0, 0, 0, value, 0, 0, 0, 0, 0, 0, 0, 0xff, 0xda, 0, 2)
	}
	for value, want := range map[byte]int{1: 0, 3: 180, 6: 90, 8: 270, 9: 0} {
		if got := photoRotation(exif(value)); got != want {
			t.Errorf("orientation %d: %d, want %d", value, got, want)
		}
	}
	// Nothing damaged may end in a crash.
	whole := exif(6)
	for end := range whole {
		photoRotation(whole[:end])
	}
}
