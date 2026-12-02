package main

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"time"
)

// data flow between 2 system
type Data struct {
	Line string
}

// primitive system pull
type Xenia struct {
	Host    string
	Timeout time.Duration
}

// Pull random string data
// outcomes: succeed, fail, EOF
func (*Xenia) Pull(d *Data) error {
	switch rand.IntN(10) {
	case 1, 9:
		return io.EOF
	case 5:
		return errors.New("Error reading data from Xenia")
	default:
		d.Line = "Data"
		fmt.Println("In:", d.Line)
		return nil
	}
}

// primitive system Store
type Pillar struct {
	Host    string
	Timeout time.Duration
}

// Store random string
// outcomes: succeed, fail
func (*Pillar) Store(d *Data) error {
	fmt.Println("Out:", d.Line)
	return nil
}

// biz batch Pulling
// fail return error and exact string value index
func Pull(x *Xenia, data []Data) (int, error) {
	for i := range data {
		if err := x.Pull(&data[i]); err != nil {
			return i, err
		}
	}
	return len(data), nil
}

// biz batch storing
// fail return error and exact string value index
func Store(p *Pillar, data []Data) (int, error) {
	for i := range data {
		if err := p.Store(&data[i]); err != nil {
			return i, err
		}
	}
	return len(data), nil
}

// embeded type. Behavior Pull and Store
type System struct {
	*Pillar
	*Xenia
}

// biz Copying from 2 systems
func Copy(sys *System, batch int) error {
	// memory sharing between 2 systems
	data := make([]Data, batch)

	for {
		i, err := Pull(sys.Xenia, data)
		if i > 0 {
			if _, err := Store(sys.Pillar, data[:i]); err != nil {
				return err
			}
		}

		if err != nil {
			return err
		}
	}
}

func main() {
	sys := System{
		Xenia:  &Xenia{Host: "localhost:8000", Timeout: time.Second},
		Pillar: &Pillar{Host: "localhost:9000", Timeout: time.Second},
	}

	if err := Copy(&sys, 3); err != io.EOF {
		fmt.Println(err)
	}
}
