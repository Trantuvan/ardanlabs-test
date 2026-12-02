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

type Puller interface {
	Pull(d *Data) error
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

type Storer interface {
	Store(d *Data) error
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
func Pull(p Puller, data []Data) (int, error) {
	for i := range data {
		if err := p.Pull(&data[i]); err != nil {
			return i, err
		}
	}
	return len(data), nil
}

// biz batch storing
// fail return error and exact string value index
func Store(s Storer, data []Data) (int, error) {
	for i := range data {
		if err := s.Store(&data[i]); err != nil {
			return i, err
		}
	}
	return len(data), nil
}

// biz Copying from 2 systems
func Copy(s Storer, p Puller, batch int) error {
	// memory sharing between 2 systems
	data := make([]Data, batch)

	for {
		i, err := Pull(p, data)
		if i > 0 {
			if _, err := Store(s, data[:i]); err != nil {
				return err
			}
		}

		if err != nil {
			return err
		}
	}
}

func main() {
	xenia := Xenia{Host: "localhost:8000", Timeout: time.Second}
	pillar := Pillar{Host: "localhost:9000", Timeout: time.Second}

	// alice := Alice{Host: "localhost:8000", Timeout: time.Second}
	// bob := Bob{Host: "localhost:9000", Timeout: time.Second}

	if err := Copy(&pillar, &xenia, 3); err != io.EOF {
		fmt.Println(err)
	}
}
