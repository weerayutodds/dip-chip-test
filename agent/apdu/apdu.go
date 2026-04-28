// Package apdu defines APDU commands for the Thai National ID Card (DIP Chip).
//
// Protocol: ISO 7816-4
// Applet AID: A0 00 00 00 54 48 00 01
//
// Personal data layout (offsets within the Personal Information File):
//
//	0x0000 | 13  | CID            (ASCII digits)
//	0x000D | 100 | Name TH        (TIS-620, "Firstname#Lastname#")
//	0x0071 | 100 | Name EN        (ASCII,   "Firstname#Lastname#")
//	0x00D5 |   8 | Birth date     (ASCII YYYYMMDD)
//	0x00DD |   1 | Gender         ('1'=male, '2'=female)
//	0x00DE |   8 | Card issue date(ASCII YYYYMMDD)
//	0x00E6 |   8 | Card expire date (ASCII YYYYMMDD)
//	0x00EE | 100 | Issuer         (TIS-620)
//	0x0152 | 160 | Address        (TIS-620)
package apdu

// SelectApplet selects the Thai ID card applet.
var SelectApplet = []byte{0x00, 0xA4, 0x04, 0x00, 0x08, 0xA0, 0x00, 0x00, 0x00, 0x54, 0x48, 0x00, 0x01}

// Field describes one personal data field on the card.
type Field struct {
	Offset uint16
	Length uint16
}

// Named fields.
var (
	CID        = Field{0x0000, 13}
	NameTH     = Field{0x000D, 100}
	NameEN     = Field{0x0071, 100}
	BirthDate  = Field{0x00D5, 8}
	Gender     = Field{0x00DD, 1}
	IssueDate  = Field{0x00DE, 8}
	ExpireDate = Field{0x00E6, 8}
	Issuer     = Field{0x00EE, 100}
	Address    = Field{0x0152, 160}
)

// ReadPersonalData builds the READ BINARY command for the given field.
func ReadPersonalData(f Field) []byte {
	return []byte{
		0x80, 0xB0,
		byte(f.Offset >> 8),
		byte(f.Offset & 0xFF),
		0x02,
		byte(f.Length >> 8),
		byte(f.Length & 0xFF),
	}
}

// SW returns the two-byte status word from an APDU response.
func SW(resp []byte) uint16 {
	if len(resp) < 2 {
		return 0
	}
	return uint16(resp[len(resp)-2])<<8 | uint16(resp[len(resp)-1])
}

// IsOK returns true when the status word is 0x9000.
func IsOK(resp []byte) bool { return SW(resp) == 0x9000 }

// Data strips the trailing two status bytes from a response.
func Data(resp []byte) []byte {
	if len(resp) < 2 {
		return nil
	}
	return resp[:len(resp)-2]
}
