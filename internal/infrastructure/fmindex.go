package infrastructure

import (
	"fm-index/internal/domain"
	"strings"
	"sort"
)

var term byte = '$'

type FMIndexImpl struct {
	BWT []byte
	SA []int
	C map[byte]int
	Occ map[byte][]int
	Size int
}

func NewFMIndexImpl(text string) (*FMIndexImpl, error) {
	if len(text) == 0 {
		return nil, domain.ErrEmptyText
	}
	if strings.ContainsRune(text, rune(term)) {
		return nil, domain.ErrSymbolNotSupported
	}

	text = text + string(term)
	bwt, sa := buildBWT(text)
	c := buildC(bwt)
	occ := buildOcc(bwt)

	return &FMIndexImpl{
		BWT: bwt,
		SA: sa,
		C: c,
		Occ: occ,
		Size: len(text),
	}, nil
}

func (idx *FMIndexImpl) Count(s string) (int, error) {
	if len(s) == 0 {
		return 0, domain.ErrEmptyText
	}

	L := 0
	R := idx.Size - 1

	for i := len(s) - 1; i >= 0; i-- {
		sym := byte(s[i])
		if _, ok := idx.C[sym]; !ok {
			return 0, nil
		}

		L = idx.C[sym] + idx.Occ[sym][L]
		R = idx.C[sym] + idx.Occ[sym][R + 1] - 1

		if L > R {
			return 0, nil
		}
	}

	return R - L + 1, nil
}

func (idx *FMIndexImpl) Locate(s string) ([]int, error) {
	if len(s) == 0 {
		return []int{}, domain.ErrEmptyText
	}

	L := 0
	R := idx.Size - 1

	for i := len(s) - 1; i >= 0; i-- {
		sym := byte(s[i])
		if _, ok := idx.C[sym]; !ok {
			return []int{}, nil
		}

		L = idx.C[sym] + idx.Occ[sym][L]
		R = idx.C[sym] + idx.Occ[sym][R + 1] - 1

		if L > R {
			return []int{}, nil
		}
	}

	res := make([]int, R - L + 1)
	copy(res, idx.SA[L:R + 1])
	sort.Ints(res)
	return res, nil
}

func buildBWT(text string) ([]byte, []int) {
	type permStruct struct {
		s string
		idx int
	}
	perms := make([]permStruct, len(text))
	for i := range len(text) {
		perms[i] = permStruct{
			text[i:] + text[:i],
			i,
		}
	}

	sort.Slice(
		perms,
		func(i, j int) bool {
			return perms[i].s < perms[j].s
		},
	)

	bwt := make([]byte, len(text))
	sa := make([]int, len(text))

	for i := range(len(text)) {
		bwt[i] = byte(perms[i].s[len(text) - 1])
		sa[i] = perms[i].idx
	}

	return bwt, sa
}

func buildC(text []byte) (map[byte]int) {
	cnt := make(map[byte]int, 0)
	for i := range len(text) {
		cnt[byte(text[i])]++
	}

	symbols := make([]byte, 0)
	for k, _ := range cnt {
		symbols = append(symbols, k)
	}
	sort.Slice(
		symbols,
		func (i, j int) bool {
			return symbols[i] < symbols[j]
		},
	)

	c := make(map[byte]int, 0)
	total := 0
	for i := range(len(symbols)) {
		c[symbols[i]] = total
		total += cnt[symbols[i]]
	}
	return c
}

func buildOcc(text []byte) (map[byte][]int) {
	symbols := make(map[byte]bool, 0)
	for i := range len(text) {
		symbols[byte(text[i])]   = true
	}

	occ := make(map[byte][]int, 0)
	for sym, _ := range symbols {
		arr := make([]int, len(text) + 1)
		cnt := 0
		for i := range(len(text)) {
			arr[i] = cnt
			if byte(text[i]) == sym {
				cnt++
			}
		}
		arr[len(text)] = cnt
		occ[sym] = arr
	}

	return occ
}
