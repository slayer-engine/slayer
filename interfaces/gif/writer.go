// Package gif encodes a looping GIF from a stream of developed frames.
package gif

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	stdgif "image/gif"
	"os"
	"path/filepath"
)

const (
	// MaxRate is the fastest rate representable with positive GIF delays.
	MaxRate      = 100
	maxDimension = 1<<16 - 1
	headerBytes  = 13 // signature and logical screen descriptor, without a global palette
	trailer      = 0x3b
	infiniteLoop = "\x21\xff\x0bNETSCAPE2.0\x03\x01\x00\x00\x00"
)

// CheckSize checks the unsigned 16-bit logical screen dimensions.
func CheckSize(size image.Point) error {
	if size.X <= 0 || size.Y <= 0 || size.X > maxDimension || size.Y > maxDimension {
		return fmt.Errorf("gif: frame size %v is outside the GIF dimensions 1–%d", size, maxDimension)
	}
	return nil
}

// Writer holds only the current paletted frame and its compressed bytes.
// A completed GIF is published by renaming a temporary sibling file.
type Writer struct {
	ctx                context.Context
	path               string
	temp               *os.File
	out                *bufio.Writer
	size               image.Point
	rate, frames, next int
	pixels             *image.Paletted
	quantizer          quantizer
	block              bytes.Buffer
}

// New opens a writer for whole frames at the given rate.
func New(ctx context.Context, path string, size image.Point, rate, frames int) (*Writer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if path == "" || frames < 1 || rate < 1 || rate > MaxRate {
		return nil, fmt.Errorf("gif: need an output path, at least one frame and a rate of 1–%d fps", MaxRate)
	}
	if err := CheckSize(size); err != nil {
		return nil, err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".slayer-gif-*")
	if err != nil {
		return nil, err
	}
	return &Writer{ctx: ctx, path: path, temp: temp, out: bufio.NewWriter(temp), size: size, rate: rate, frames: frames}, nil
}

// Frame fits a palette to a picture and appends it in order.
func (w *Writer) Frame(index int, picture *image.RGBA) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	if w.temp == nil || index != w.next || index >= w.frames {
		return fmt.Errorf("gif: unexpected frame %d", index)
	}
	if picture == nil || picture.Bounds().Size() != w.size {
		return fmt.Errorf("gif: frame %d must be %v", index, w.size)
	}
	if w.pixels == nil {
		w.pixels = image.NewPaletted(image.Rectangle{Max: w.size}, nil)
	}
	w.quantizer.draw(w.pixels, picture)
	// Round the boundaries in centiseconds and subtract them. At 24 fps,
	// for example, distributing 4 and 5 cs preserves the total duration.
	centiseconds := func(n int) int64 { return (int64(n)*100 + int64(w.rate)/2) / int64(w.rate) }
	withinSecond := index % w.rate
	delay := int(centiseconds(withinSecond+1) - centiseconds(withinSecond))
	w.block.Reset()
	err := stdgif.EncodeAll(&w.block, &stdgif.GIF{
		Image: []*image.Paletted{w.pixels}, Delay: []int{delay}, Disposal: []byte{stdgif.DisposalNone},
		Config: image.Config{Width: w.size.X, Height: w.size.Y},
	})
	if err != nil {
		return err
	}
	if err := w.ctx.Err(); err != nil {
		return err
	}
	// Each standard-library encoding supplies one frame with a local
	// palette. Keep one header and trailer for the entire animation.
	chunk := w.block.Bytes()
	if len(chunk) <= headerBytes || string(chunk[:6]) != "GIF89a" ||
		chunk[10]&0x80 != 0 || chunk[len(chunk)-1] != trailer {
		return errors.New("gif: unexpected frame encoding")
	}
	if index == 0 {
		if _, err := w.out.Write(chunk[:headerBytes]); err != nil {
			return err
		}
		if _, err := w.out.WriteString(infiniteLoop); err != nil {
			return err
		}
	}
	if _, err := w.out.Write(chunk[headerBytes : len(chunk)-1]); err != nil {
		return err
	}
	w.next++
	return nil
}

// Close publishes the complete GIF. A short or failed write is discarded.
func (w *Writer) Close() error {
	if w.temp == nil {
		return errors.New("gif: writer is closed")
	}
	if err := w.ctx.Err(); err != nil {
		return errors.Join(err, w.Abort())
	}
	if w.next != w.frames {
		return errors.Join(fmt.Errorf("gif: wrote %d of %d frames", w.next, w.frames), w.Abort())
	}
	if err := w.out.WriteByte(trailer); err != nil {
		return errors.Join(err, w.Abort())
	}
	if err := w.out.Flush(); err != nil {
		return errors.Join(err, w.Abort())
	}
	temp := w.temp
	w.temp = nil
	if err := temp.Close(); err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	if err := os.Rename(temp.Name(), w.path); err != nil {
		return errors.Join(err, os.Remove(temp.Name()))
	}
	return nil
}

// Abort discards unpublished output and leaves any existing GIF in place.
func (w *Writer) Abort() error {
	if w.temp == nil {
		return nil
	}
	temp := w.temp
	w.temp = nil
	return errors.Join(temp.Close(), os.Remove(temp.Name()))
}
