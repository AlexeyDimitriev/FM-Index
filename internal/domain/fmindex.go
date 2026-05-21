package domain

import (

)

type FMIndex interface {
	Count (str string) (int, error)
	Locate (str string) ([]int, error)
}
