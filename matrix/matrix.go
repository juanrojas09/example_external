package matrix

import (
	"fmt"
	"math"
)

type Matrix struct {
	M         [][]float64
	H         int64
	W         int64
	quadratic bool
	maxValue  float64
}

func New(values ...[]float64) *Matrix {
	m := Matrix{}
	m.Set(values)
	return &m
}

func (m *Matrix) Set(v [][]float64) {
	m.H = int64(len(v))
	for i := range v {
		if i == 0 {
			m.W = int64(len(v[i]))
		} else {
			if m.W != int64(len(v[i])) {
				fmt.Println("Error en la size de la matrix")
			}
		}

		for j := range i {
			value := math.Sqrt(v[i][j] * v[i][j])
			if value > m.maxValue {
				m.maxValue = value
			}
		}
		m.M = v
		m.quadratic = m.H == m.W

	}
}
