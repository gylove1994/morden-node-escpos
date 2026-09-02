// Copyright (c) 2026 morden-escpos-contributors
// SPDX-License-Identifier: MIT

package usb

import (
	"fmt"

	"github.com/google/gousb"
)

const printerClass = 0x07

// Adapter writes to a USB printer interface via libusb.
type Adapter struct {
	ctx  *gousb.Context
	dev  *gousb.Device
	cfg  *gousb.Config
	intf *gousb.Interface
	ep   *gousb.OutEndpoint
}

// OpenFirstPrinter claims the first USB device with a printer-class interface.
func OpenFirstPrinter() (*Adapter, error) {
	ctx := gousb.NewContext()
	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return hasPrinterInterface(desc)
	})
	if err != nil {
		ctx.Close()
		return nil, err
	}
	if len(devs) == 0 {
		ctx.Close()
		return nil, fmt.Errorf("can not find printer")
	}
	for i, extra := range devs[1:] {
		_ = i
		extra.Close()
	}
	return claimDevice(ctx, devs[0])
}

func hasPrinterInterface(desc *gousb.DeviceDesc) bool {
	for _, cfg := range desc.Configs {
		for _, iface := range cfg.Interfaces {
			for _, alt := range iface.AltSettings {
				if alt.Class == printerClass {
					return true
				}
			}
		}
	}
	return false
}

func claimDevice(ctx *gousb.Context, dev *gousb.Device) (*Adapter, error) {
	if err := dev.SetAutoDetach(true); err != nil {
		dev.Close()
		ctx.Close()
		return nil, err
	}
	cfgNum, ifaceNum, altNum, err := printerIface(dev.Desc)
	if err != nil {
		dev.Close()
		ctx.Close()
		return nil, err
	}
	cfg, err := dev.Config(cfgNum)
	if err != nil {
		dev.Close()
		ctx.Close()
		return nil, err
	}
	intf, err := cfg.Interface(ifaceNum, altNum)
	if err != nil {
		cfg.Close()
		dev.Close()
		ctx.Close()
		return nil, err
	}
	var out *gousb.OutEndpoint
	for _, desc := range intf.Setting.Endpoints {
		if desc.Direction == gousb.EndpointDirectionOut {
			out, err = intf.OutEndpoint(desc.Number)
			if err != nil {
				intf.Close()
				cfg.Close()
				dev.Close()
				ctx.Close()
				return nil, err
			}
			break
		}
	}
	if out == nil {
		intf.Close()
		cfg.Close()
		dev.Close()
		ctx.Close()
		return nil, fmt.Errorf("can not find endpoint from printer")
	}
	return &Adapter{ctx: ctx, dev: dev, cfg: cfg, intf: intf, ep: out}, nil
}

func printerIface(desc *gousb.DeviceDesc) (cfgNum, ifaceNum, altNum int, err error) {
	for _, cfg := range desc.Configs {
		for _, iface := range cfg.Interfaces {
			for _, alt := range iface.AltSettings {
				if alt.Class == printerClass {
					return cfg.Number, iface.Number, alt.Alternate, nil
				}
			}
		}
	}
	return 0, 0, 0, fmt.Errorf("can not find printer")
}

func (a *Adapter) Open() error { return nil }

func (a *Adapter) Write(data []byte) error {
	_, err := a.ep.Write(data)
	return err
}

func (a *Adapter) Close() error {
	if a.intf != nil {
		a.intf.Close()
	}
	var first error
	if a.cfg != nil {
		if err := a.cfg.Close(); err != nil && first == nil {
			first = err
		}
	}
	if a.dev != nil {
		if err := a.dev.Close(); err != nil && first == nil {
			first = err
		}
	}
	if a.ctx != nil {
		if err := a.ctx.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}
