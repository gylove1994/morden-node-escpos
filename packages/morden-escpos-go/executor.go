// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package escpos

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// ImageLoader loads a raster source for image/raster commands.
type ImageLoader func(path string) (*Image, error)

// Executor turns a PrintJob into printer API calls.
type Executor struct {
	printer   *Printer
	loadImage ImageLoader
}

// NewExecutor binds a printer. loadImage may be nil to use LoadImage.
func NewExecutor(printer *Printer, loadImage ImageLoader) *Executor {
	if loadImage == nil {
		loadImage = LoadImage
	}
	return &Executor{printer: printer, loadImage: loadImage}
}

// ExecuteJob applies config then each command.
func (e *Executor) ExecuteJob(job PrintJob) error {
	if job.Config != nil {
		if job.Config.Encoding != "" {
			e.printer.Encode(job.Config.Encoding)
		}
		if job.Config.Model != nil {
			e.printer.Model(*job.Config.Model)
		}
	}
	for i, cmd := range job.Commands {
		if err := e.ExecuteCommand(cmd); err != nil {
			return fmt.Errorf("command %d (%s): %w", i, cmd.Type, err)
		}
	}
	return nil
}

// ExecuteCommand dispatches one PrintCommandUnion member.
func (e *Executor) ExecuteCommand(cmd Command) error {
	switch cmd.Type {
	case "text":
		e.printer.Text(cmd.Content, cmd.Encoding)
	case "pureText":
		e.printer.PureText(cmd.Content, cmd.Encoding)
	case "print":
		e.printer.PrintString(cmd.Content)
	case "newLine":
		e.printer.NewLine()
	case "align":
		e.printer.Align(asString(cmd.Value))
	case "style":
		return e.execStyle(cmd)
	case "size":
		w, h := 1, 1
		if cmd.Width != nil {
			w = *cmd.Width
		}
		if cmd.Height != nil {
			h = *cmd.Height
		}
		e.printer.Size(w, h)
	case "font":
		e.printer.Font(cmd.Family)
	case "barcode":
		return e.execBarcode(cmd)
	case "qrcode":
		version := 0
		if cmd.Version != nil {
			version = *cmd.Version
		}
		size := 0
		if cmd.Size != nil {
			size = *cmd.Size
		}
		return e.printer.QRCode(cmd.Content, version, cmd.Level, size)
	case "qrimage":
		return e.execQRImage(cmd)
	case "image":
		img, err := e.loadImage(cmd.Path)
		if err != nil {
			return err
		}
		e.printer.Image(img, cmd.Density)
	case "raster":
		img, err := e.loadImage(cmd.Path)
		if err != nil {
			return err
		}
		e.printer.Raster(img, cmd.Mode)
	case "cut":
		partial := false
		if cmd.Partial != nil {
			partial = *cmd.Partial
		}
		feed := 3
		if cmd.Feed != nil {
			feed = *cmd.Feed
		}
		e.printer.Cut(partial, feed)
	case "feed":
		n := 1
		if cmd.Lines != nil {
			n = *cmd.Lines
		}
		e.printer.Feed(n)
	case "control":
		e.printer.Control(asString(cmd.Value))
	case "hardware":
		e.printer.Hardware(asString(cmd.Value))
	case "marginLeft":
		e.printer.MarginLeft(derefInt(cmd.Size))
	case "marginRight":
		e.printer.MarginRight(derefInt(cmd.Size))
	case "marginBottom":
		e.printer.MarginBottom(derefInt(cmd.Size))
	case "drawLine":
		e.printer.DrawLine(cmd.Character)
	case "table":
		cells, err := stringList(cmd.Data)
		if err != nil {
			return err
		}
		e.printer.Table(cells, cmd.Encoding)
	case "tableCustom":
		return e.execTableCustom(cmd)
	case "spacing":
		e.printer.Spacing(intPtrFromAny(cmd.Value))
	case "lineSpace":
		e.printer.LineSpace(intPtrFromAny(cmd.Value))
	case "cashdraw":
		pin := 2
		if cmd.Pin != nil {
			pin = *cmd.Pin
		}
		e.printer.Cashdraw(pin)
	case "beep":
		times, duration := 1, 1
		if cmd.Times != nil {
			times = *cmd.Times
		}
		if cmd.Duration != nil {
			duration = *cmd.Duration
		}
		e.printer.Beep(times, duration)
	case "color":
		e.printer.Color(asInt(cmd.Value))
	case "reverseColors":
		rev := false
		if cmd.Reverse != nil {
			rev = *cmd.Reverse
		}
		e.printer.SetReverseColors(rev)
	case "raw":
		return e.execRaw(cmd)
	case "encode":
		e.printer.Encode(cmd.Encoding)
	case "characterCodeTable":
		n := 0
		if cmd.CodeTable != nil {
			n = *cmd.CodeTable
		}
		e.printer.SetCharacterCodeTable(n)
	case "model":
		e.printer.Model(asString(cmd.Value))
	case "starFullCut":
		e.printer.StarFullCut()
	case "emphasize":
		e.printer.Emphasize()
	case "cancelEmphasize":
		e.printer.CancelEmphasize()
	default:
		return fmt.Errorf("unknown command type: %s", cmd.Type)
	}
	return nil
}

func (e *Executor) execStyle(cmd Command) error {
	switch v := cmd.Value.(type) {
	case string:
		e.printer.Style(v)
	case map[string]any:
		bold, _ := v["bold"].(bool)
		italic, _ := v["italic"].(bool)
		underline := underlineInt(v["underline"])
		e.printer.StyleFlags(bold, italic, underline)
	default:
		raw, err := json.Marshal(cmd.Value)
		if err != nil {
			return err
		}
		var obj StyleObject
		if err := json.Unmarshal(raw, &obj); err != nil {
			return fmt.Errorf("invalid style value")
		}
		e.printer.StyleFlags(obj.Bold, obj.Italic, underlineInt(obj.Underline))
	}
	return nil
}

func (e *Executor) execBarcode(cmd Command) error {
	if cmd.Code == nil {
		return fmt.Errorf("barcode code is required")
	}
	// The TypeScript Printer.barcode rest-parameter check treats a
	// BarcodeOptions object as the legacy (width, height, ...) form, so JSON
	// jobs currently emit default width/height/font/position. Match that.
	return e.printer.Barcode(*cmd.Code, cmd.BarcodeType, BarcodeOptions{})
}

func (e *Executor) execQRImage(cmd Command) error {
	// Native QR bytes are deterministic. Rasterized QR (qr-image) is not
	// byte-identical across languages; emit the native QR command instead of
	// inventing a second rasterizer. Callers who need raster can send image.
	mode := cmd.Mode
	_ = mode
	size := 6
	if cmd.Size != nil {
		size = *cmd.Size
	}
	return e.printer.QRCode(cmd.Content, 0, "M", size)
}

func (e *Executor) execTableCustom(cmd Command) error {
	items, err := tableItems(cmd.Data)
	if err != nil {
		return err
	}
	opts := TableCustomOptions{}
	if len(cmd.Options) > 0 {
		var raw map[string]any
		if err := json.Unmarshal(cmd.Options, &raw); err == nil {
			if size, ok := raw["size"].([]any); ok && len(size) >= 2 {
				opts.Size = [2]int{asInt(size[0]), asInt(size[1])}
			}
			opts.Encoding, _ = raw["encoding"].(string)
		}
	}
	cells := make([]TableCell, 0, len(items))
	for _, item := range items {
		cell := TableCell{Text: item.Text, Align: item.Align, Style: item.Style}
		if item.Width != nil {
			cell.Width = *item.Width
			cell.HasW = true
		}
		if item.Cols != nil {
			cell.Cols = *item.Cols
			cell.HasC = true
		}
		cells = append(cells, cell)
	}
	e.printer.TableCustom(cells, opts)
	return nil
}

func (e *Executor) execRaw(cmd Command) error {
	switch v := cmd.Data.(type) {
	case string:
		return e.printer.Raw(v)
	default:
		s := asString(v)
		return e.printer.Raw(s)
	}
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	default:
		return fmt.Sprint(t)
	}
}

func asInt(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case json.Number:
		n, _ := t.Int64()
		return int(n)
	case string:
		n, _ := strconv.Atoi(t)
		return n
	default:
		return 0
	}
}

func intPtrFromAny(v any) *int {
	if v == nil {
		return nil
	}
	n := asInt(v)
	return &n
}

func underlineInt(v any) int {
	switch t := v.(type) {
	case bool:
		if t {
			return 1
		}
		return 0
	case float64:
		return int(t)
	case int:
		return t
	default:
		return 0
	}
}

func derefInt(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func stringList(v any) ([]string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var items []any
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("table data must be an array")
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, fmt.Sprint(item))
	}
	return out, nil
}

func tableItems(v any) ([]TableCustomItem, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var items []TableCustomItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("tableCustom data must be an array of cells")
	}
	return items, nil
}
