module github.com/gylove1994/morden-escpos/apps/print-webhook

go 1.24.0

require github.com/gylove1994/morden-escpos/packages/morden-escpos-go v0.0.0

require (
	github.com/google/gousb v1.1.3 // indirect
	golang.org/x/text v0.29.0 // indirect
)

replace github.com/gylove1994/morden-escpos/packages/morden-escpos-go => ../../packages/morden-escpos-go
