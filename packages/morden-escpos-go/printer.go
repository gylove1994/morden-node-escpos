// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Options configure a Printer.
type Options struct {
	Encoding string
	Width    int
}

// Printer buffers ESC/POS commands and flushes them through an Adapter.
type Printer struct {
	adapter  Adapter
	buf      []byte
	encoding string
	width    int
	optWidth int
	model    string
}

// NewPrinter builds a printer bound to adapter.
func NewPrinter(adapter Adapter, opts Options) *Printer {
	enc := opts.Encoding
	if enc == "" {
		enc = "GB18030"
	}
	width := opts.Width
	if width == 0 {
		width = 48
	}
	return &Printer{
		adapter:  adapter,
		encoding: enc,
		width:    width,
		optWidth: opts.Width,
	}
}

func (p *Printer) write(b []byte) *Printer {
	p.buf = append(p.buf, b...)
	return p
}

func (p *Printer) writeString(s string) *Printer {
	return p.write([]byte(s))
}

// Model sets a vendor model. Supported: "", "qsprinter".
func (p *Printer) Model(model string) *Printer {
	p.model = model
	return p
}

// Encode sets the character encoding for subsequent text.
func (p *Printer) Encode(encoding string) *Printer {
	p.encoding = encoding
	return p
}

// SetCharacterCodeTable writes ESC t n.
func (p *Printer) SetCharacterCodeTable(codeTable int) *Printer {
	return p.write(setCharTable).write([]byte{byte(codeTable)})
}

// MarginBottom writes ESC O n.
func (p *Printer) MarginBottom(size int) *Printer {
	return p.write(marginBottom).write([]byte{byte(size)})
}

// MarginLeft writes ESC l n.
func (p *Printer) MarginLeft(size int) *Printer {
	return p.write(marginLeft).write([]byte{byte(size)})
}

// MarginRight writes ESC Q n.
func (p *Printer) MarginRight(size int) *Printer {
	return p.write(marginRight).write([]byte{byte(size)})
}

// Print writes raw content without encoding.
func (p *Printer) Print(content []byte) *Printer {
	return p.write(content)
}

// PrintString writes a raw string (UTF-8 bytes) without printer encoding.
func (p *Printer) PrintString(content string) *Printer {
	return p.write([]byte(content))
}

// NewLine writes LF.
func (p *Printer) NewLine() *Printer {
	return p.write(lf)
}

// Text encodes content plus a newline.
func (p *Printer) Text(content string, encoding ...string) *Printer {
	enc := p.pickEncoding(encoding)
	b, err := encodeText(content+"\n", enc)
	if err != nil {
		p.write([]byte(content))
		return p.write(lf)
	}
	return p.write(b)
}

// PureText encodes content without a newline.
func (p *Printer) PureText(content string, encoding ...string) *Printer {
	enc := p.pickEncoding(encoding)
	b, err := encodeText(content, enc)
	if err != nil {
		return p.write([]byte(content))
	}
	return p.write(b)
}

func (p *Printer) pickEncoding(encoding []string) string {
	if len(encoding) > 0 && encoding[0] != "" {
		return encoding[0]
	}
	return p.encoding
}

// DrawLine repeats character across the current width, then LF.
// The character is written as UTF-8, matching Node Buffer.from(character).
func (p *Printer) DrawLine(character string) *Printer {
	if character == "" {
		character = "-"
	}
	ch := []byte(character)
	for i := 0; i < p.width; i++ {
		p.write(ch)
	}
	return p.NewLine()
}

// Table prints equal-width cells.
func (p *Printer) Table(data []string, encoding ...string) *Printer {
	enc := p.pickEncoding(encoding)
	cellWidth := float64(p.width) / float64(len(data))
	var line strings.Builder
	for _, cell := range data {
		line.WriteString(cell)
		spaces := cellWidth - float64(utf16Len(cell))
		for j := 0.0; j < spaces; j++ {
			line.WriteByte(' ')
		}
	}
	b, err := encodeText(line.String()+"\n", enc)
	if err != nil {
		p.write([]byte(line.String()))
		return p.write(lf)
	}
	return p.write(b)
}

// TableCell is one custom-table column.
type TableCell struct {
	Text  string
	Align string
	Style string
	Width float64
	Cols  float64
	HasW  bool
	HasC  bool
}

// TableCustomOptions control custom table size and encoding.
type TableCustomOptions struct {
	Size     [2]int
	Encoding string
}

// TableCustom prints a styled row and wraps overflow onto following rows.
func (p *Printer) TableCustom(data []TableCell, opts TableCustomOptions) *Printer {
	width, height := 1, 1
	if opts.Size[0] > 0 {
		width = opts.Size[0]
	}
	if opts.Size[1] > 0 {
		height = opts.Size[1]
	}
	enc := opts.Encoding
	if enc == "" {
		enc = p.encoding
	}
	baseWidth := math.Floor(float64(p.width) / float64(width))
	cellWidth := math.Floor(baseWidth / float64(len(data)))
	leftoverSpace := baseWidth - cellWidth*float64(len(data))
	var lineStr strings.Builder
	secondLineEnabled := false
	second := make([]TableCell, 0, len(data))

	cells := make([]TableCell, len(data))
	copy(cells, data)

	for i := range cells {
		obj := &cells[i]
		align := strings.ToUpper(obj.Align)
		if align == "" {
			align = "LEFT"
		}
		textLen := float64(textDisplayLength(obj.Text))
		if obj.HasW {
			cellWidth = baseWidth * obj.Width
		} else if obj.HasC {
			cellWidth = obj.Cols / float64(width)
			leftoverSpace = 0
		}
		original := ""
		if cellWidth < textLen {
			original = obj.Text
			obj.Text = textDisplaySubstring(obj.Text, 0, int(cellWidth))
		}
		styled := func(text string) string {
			if obj.Style != "" {
				return string(p.styleBytes(obj.Style)) + text + string(p.styleBytes("NORMAL"))
			}
			return text
		}
		switch align {
		case "CENTER":
			spaces := (cellWidth - textLen) / 2
			for s := 0.0; s < spaces; s++ {
				lineStr.WriteByte(' ')
			}
			if obj.Text != "" {
				lineStr.WriteString(styled(obj.Text))
			}
			for s := 0.0; s < spaces-1; s++ {
				lineStr.WriteByte(' ')
			}
		case "RIGHT":
			spaces := cellWidth - textLen
			if leftoverSpace > 0 {
				spaces += leftoverSpace
				leftoverSpace = 0
			}
			for s := 0.0; s < spaces; s++ {
				lineStr.WriteByte(' ')
			}
			if obj.Text != "" {
				lineStr.WriteString(styled(obj.Text))
			}
		default:
			if obj.Text != "" {
				lineStr.WriteString(styled(obj.Text))
			}
			spaces := math.Floor(cellWidth - textLen)
			if leftoverSpace > 0 {
				spaces += leftoverSpace
				leftoverSpace = 0
			}
			for s := 0.0; s < spaces; s++ {
				lineStr.WriteByte(' ')
			}
		}
		if original != "" {
			secondLineEnabled = true
			obj.Text = textDisplaySubstring(original, int(cellWidth), 0)
			second = append(second, *obj)
		} else {
			obj.Text = ""
			second = append(second, *obj)
		}
	}

	payload := lineStr.String()
	if width > 1 || height > 1 {
		payload = string(txtCustomSize(width, height)) + payload + string(txtNormal)
	}
	b, err := encodeText(payload+"\n", enc)
	if err != nil {
		p.write([]byte(payload))
		p.write(lf)
	} else {
		p.write(b)
	}
	if secondLineEnabled {
		return p.TableCustom(second, opts)
	}
	return p
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// Feed writes n newlines.
func (p *Printer) Feed(n int) *Printer {
	if n <= 0 {
		n = 1
	}
	for i := 0; i < n; i++ {
		p.write(lf)
	}
	return p
}

// Control writes a feed-control sequence.
func (p *Printer) Control(ctrl string) *Printer {
	switch strings.ToUpper(ctrl) {
	case "LF":
		return p.write(ctlLF)
	case "GLF":
		return p.write(ctlGLF)
	case "FF":
		return p.write(ctlFF)
	case "CR":
		return p.write(ctlCR)
	case "HT":
		return p.write(ctlHT)
	case "VT":
		return p.write(ctlVT)
	default:
		return p
	}
}

// Align sets justification.
func (p *Printer) Align(align string) *Printer {
	switch strings.ToUpper(align) {
	case "CT":
		return p.write(txtAlignCT)
	case "RT":
		return p.write(txtAlignRT)
	default:
		return p.write(txtAlignLT)
	}
}

// Font selects A/B/C and updates the wrap width like the TypeScript driver.
func (p *Printer) Font(family string) *Printer {
	switch strings.ToUpper(family) {
	case "B":
		p.write(txtFontB)
		if p.optWidth != 0 {
			p.width = p.optWidth
		} else {
			p.width = 56
		}
	case "C":
		p.write(txtFontC)
		if p.optWidth != 0 {
			p.width = p.optWidth
		} else {
			p.width = 56
		}
	default:
		p.write(txtFontA)
		if p.optWidth != 0 {
			p.width = p.optWidth
		} else {
			p.width = 42
		}
	}
	return p
}

func (p *Printer) styleBytes(spec string) []byte {
	switch strings.ToUpper(spec) {
	case "B":
		return p.styleFlags(true, false, 0)
	case "I":
		return p.styleFlags(false, true, 0)
	case "U":
		return p.styleFlags(false, false, 1)
	case "U2":
		return p.styleFlags(false, false, 2)
	case "BI":
		return p.styleFlags(true, true, 0)
	case "BIU":
		return p.styleFlags(true, true, 1)
	case "BIU2":
		return p.styleFlags(true, true, 2)
	case "BU":
		return p.styleFlags(true, false, 1)
	case "BU2":
		return p.styleFlags(true, false, 2)
	case "IU":
		return p.styleFlags(false, true, 1)
	case "IU2":
		return p.styleFlags(false, true, 2)
	default:
		return p.styleFlags(false, false, 0)
	}
}

func (p *Printer) styleFlags(bold, italic bool, underline int) []byte {
	var out []byte
	if bold {
		out = append(out, txtBoldOn...)
	} else {
		out = append(out, txtBoldOff...)
	}
	if italic {
		out = append(out, txtItalicOn...)
	} else {
		out = append(out, txtItalicOff...)
	}
	switch underline {
	case 1:
		out = append(out, txtUnderOn...)
	case 2:
		out = append(out, txtUnder2On...)
	default:
		out = append(out, txtUnderOff...)
	}
	return out
}

// Style applies a named style string or explicit flags.
func (p *Printer) Style(spec string) *Printer {
	return p.write(p.styleBytes(spec))
}

// StyleFlags applies bold/italic/underline.
func (p *Printer) StyleFlags(bold, italic bool, underline int) *Printer {
	return p.write(p.styleFlags(bold, italic, underline))
}

// Size sets GS ! n character size.
func (p *Printer) Size(width, height int) *Printer {
	return p.write(txtCustomSize(width, height))
}

// Spacing sets character spacing. nil resets to default.
func (p *Printer) Spacing(n *int) *Printer {
	if n == nil {
		return p.write(csDefault)
	}
	return p.write(csSet).write([]byte{byte(*n)})
}

// LineSpace sets line spacing. nil resets to default.
func (p *Printer) LineSpace(n *int) *Printer {
	if n == nil {
		return p.write(lsDefault)
	}
	return p.write(lsSet).write([]byte{byte(*n)})
}

// Hardware writes init/select/reset.
func (p *Printer) Hardware(cmd string) *Printer {
	switch strings.ToUpper(cmd) {
	case "SELECT":
		return p.write(hwSelect)
	case "RESET":
		return p.write(hwReset)
	default:
		return p.write(hwInit)
	}
}

// BarcodeOptions configure a barcode command.
type BarcodeOptions struct {
	Width         int
	Height        int
	Position      string
	Font          string
	IncludeParity *bool
}

// Barcode writes a 1D barcode. code is formatted in base 10 like the TS driver.
func (p *Printer) Barcode(code int, barcodeType string, opts BarcodeOptions) error {
	if barcodeType == "" {
		return fmt.Errorf("barcode type is required")
	}
	font := opts.Font
	if font == "" {
		font = "a"
	}
	position := opts.Position
	if position == "" {
		position = "blw"
	}
	includeParity := true
	if opts.IncludeParity != nil {
		includeParity = *opts.IncludeParity
	}
	convertCode := strconv.Itoa(code)
	if strings.EqualFold(barcodeType, "EAN13") && len(convertCode) != 12 {
		return fmt.Errorf("EAN13 Barcode type requires code length 12")
	}
	if strings.EqualFold(barcodeType, "EAN8") && len(convertCode) != 7 {
		return fmt.Errorf("EAN8 Barcode type requires code length 7")
	}
	if p.model == "qsprinter" {
		p.write(qsBarcodeOn)
	}
	if p.model != "qsprinter" {
		if w, ok := barcodeWidth[opts.Width]; ok {
			p.write(w)
		} else {
			p.write(barcodeWidthDefault)
		}
	}
	if opts.Height >= 1 && opts.Height <= 255 {
		p.write(barcodeHeight(opts.Height))
	} else if p.model == "qsprinter" {
		p.write(qsBarcodeHeightDefault)
	} else {
		p.write(barcodeHeightDefault)
	}
	if p.model != "qsprinter" {
		if strings.EqualFold(font, "b") {
			p.write(barcodeFontB)
		} else {
			p.write(barcodeFontA)
		}
	}
	switch strings.ToUpper(position) {
	case "OFF":
		p.write(barcodeTxtOff)
	case "ABV":
		p.write(barcodeTxtAbv)
	case "BTH":
		p.write(barcodeTxtBth)
	default:
		p.write(barcodeTxtBlw)
	}
	normalized := strings.ToUpper(barcodeType)
	normalized = strings.ReplaceAll(normalized, "-", "_")
	switch normalized {
	case "UPC_A":
		p.write(barcodeUPCA)
	case "UPC_E":
		p.write(barcodeUPCE)
	case "EAN13":
		p.write(barcodeEAN13)
	case "EAN8":
		p.write(barcodeEAN8)
	case "CODE39":
		p.write(barcodeCODE39)
	case "ITF":
		p.write(barcodeITF)
	case "NW7":
		p.write(barcodeNW7)
	case "CODE93":
		p.write(barcodeCODE93)
	case "CODE128":
		p.write(barcodeCODE128)
	default:
		return fmt.Errorf("unsupported barcode type %q", barcodeType)
	}
	var payload []byte
	if strings.EqualFold(barcodeType, "CODE128") || strings.EqualFold(barcodeType, "CODE93") {
		payload = append(payload, codeLengthPrefix(convertCode)...)
	}
	payload = append(payload, []byte(convertCode)...)
	if includeParity && (strings.EqualFold(barcodeType, "EAN13") || strings.EqualFold(barcodeType, "EAN8")) {
		payload = append(payload, []byte(getParityBit(convertCode))...)
	}
	payload = append(payload, 0x00)
	p.write(payload)
	if p.model == "qsprinter" {
		p.write(qsBarcodeOff)
	}
	return nil
}

// QRCode writes a native ESC/POS QR command (GS ( k).
func (p *Printer) QRCode(content string, version int, level string, size int) error {
	_ = version
	dataRaw := []byte(content) // iconv.encode(content, 'utf8')
	if len(dataRaw) < 1 || len(dataRaw) > 2710 {
		return fmt.Errorf("invalid code length in byte. Must be between 1 and 2710")
	}
	p.write(qrModel2)
	qrSize := size
	if qrSize == 0 {
		qrSize = 6
	}
	if qrSize < 1 {
		qrSize = 1
	}
	if qrSize > 16 {
		qrSize = 16
	}
	p.write(qrSizePref)
	p.write([]byte{byte(qrSize)})
	levelMap := map[string]byte{"L": 48, "M": 49, "Q": 50, "H": 51}
	qrLevel := byte(48)
	if v, ok := levelMap[strings.ToUpper(level)]; ok {
		qrLevel = v
	}
	p.write(qrLevelPref)
	p.write([]byte{qrLevel})
	pL := (len(dataRaw) + 3) % 256
	pH := (len(dataRaw) + 3) / 256
	p.write([]byte{0x1D, 0x28, 0x6B, byte(pL), byte(pH), 0x31, 0x50, 0x30})
	p.write(dataRaw)
	p.write(qrPrint)
	return nil
}

// Image writes a column-bitmap image.
func (p *Printer) Image(img *Image, density string) *Printer {
	if img == nil {
		return p
	}
	d := strings.ToUpper(density)
	if d == "" {
		d = "D24"
	}
	n := 3
	if d == "D8" || d == "S8" {
		n = 1
	}
	var header []byte
	switch d {
	case "S8":
		header = bitmapS8
	case "D8":
		header = bitmapD8
	case "S24":
		header = bitmapS24
	default:
		header = bitmapD24
	}
	bitmap := img.ToBitmap(n * 8)
	zero := 0
	p.LineSpace(&zero)
	le := make([]byte, 2)
	for _, line := range bitmap {
		p.write(header)
		binary.LittleEndian.PutUint16(le, uint16(len(line)/n))
		p.write(le)
		p.write(line)
		p.write(lf)
	}
	return p.LineSpace(nil)
}

// Raster writes a GS v 0 raster image.
func (p *Printer) Raster(img *Image, mode string) *Printer {
	if img == nil {
		return p
	}
	m := strings.ToUpper(mode)
	if m == "" {
		m = "NORMAL"
	}
	if m == "DHDW" || m == "DWH" || m == "DHW" {
		m = "DWDH"
	}
	raster := img.ToRaster()
	var header []byte
	switch m {
	case "DW":
		header = gsv0DW
	case "DH":
		header = gsv0DH
	case "DWDH":
		header = gsv0DWDH
	default:
		header = gsv0Normal
	}
	p.write(header)
	le := make([]byte, 2)
	binary.LittleEndian.PutUint16(le, uint16(raster.Width))
	p.write(le)
	binary.LittleEndian.PutUint16(le, uint16(raster.Height))
	p.write(le)
	p.write(raster.Data)
	return p
}

// Cashdraw kicks pin 2 or 5.
func (p *Printer) Cashdraw(pin int) *Printer {
	if pin == 5 {
		return p.write(cashKick5)
	}
	return p.write(cashKick2)
}

// Beep sounds the buzzer.
func (p *Printer) Beep(times, duration int) *Printer {
	return p.write(beepCmd).write([]byte{byte(times), byte(duration)})
}

// PrintSpeed lowers mechanical speed.
func (p *Printer) PrintSpeed(level int) *Printer {
	n := level
	if n < 0 {
		n = 0
	}
	if n > 9 {
		n = 9
	}
	return p.write(printSpeedESC(n)).write(printSpeedGS(n))
}

// Cut feeds then cuts. partial selects a partial cut.
func (p *Printer) Cut(partial bool, feed int) *Printer {
	if feed == 0 {
		feed = 3
	}
	p.Feed(feed)
	if partial {
		return p.write(paperPartCut)
	}
	return p.write(paperFullCut)
}

// Color selects black (0) or red (1).
func (p *Printer) Color(color int) *Printer {
	if color == 1 {
		return p.write(color1)
	}
	return p.write(color0)
}

// SetReverseColors toggles white-on-black.
func (p *Printer) SetReverseColors(reverse bool) *Printer {
	if reverse {
		return p.write(reverseOn)
	}
	return p.write(reverseOff)
}

// Raw writes a Buffer or a hex string (spaces/colons ignored).
func (p *Printer) Raw(data string) error {
	b, err := parseHexBytes(strings.ToLower(data))
	if err != nil {
		return err
	}
	p.write(b)
	return nil
}

// RawBytes writes already-decoded bytes.
func (p *Printer) RawBytes(data []byte) *Printer {
	return p.write(data)
}

// StarFullCut writes the STAR full-cut sequence.
func (p *Printer) StarFullCut() *Printer { return p.write(starFullCut) }

// Emphasize writes STAR emphasized-on.
func (p *Printer) Emphasize() *Printer { return p.write(starEmphasize) }

// CancelEmphasize writes STAR emphasized-off.
func (p *Printer) CancelEmphasize() *Printer { return p.write(starCancelEmp) }

// Flush sends the buffer to the adapter.
func (p *Printer) Flush() error {
	if len(p.buf) == 0 {
		return nil
	}
	data := p.buf
	p.buf = nil
	return p.adapter.Write(data)
}

// Close flushes and closes the adapter.
func (p *Printer) Close() error {
	if err := p.Flush(); err != nil {
		return err
	}
	return p.adapter.Close()
}
