package main

import (
	"fmt"

	"github.com/defts/advent-of-code/utils"
	"github.com/samber/lo"
)

type equation struct {
	coefs map[string]int
	rhs   utils.Position
}

func (d definition) equation(name string) equation {
	k := max(1, len(d.refs))
	coefs := map[string]int{name: k}
	for _, ref := range d.refs {
		coefs[ref]--
	}
	return equation{coefs, utils.NewPosition(k*d.offset.Row, k*d.offset.Col)}
}

func (e equation) eliminate(name string, p equation) equation {
	a, b := p.coefs[name], e.coefs[name]
	res := equation{coefs: map[string]int{}}
	for n, c := range e.coefs {
		res.coefs[n] += a * c
	}
	for n, c := range p.coefs {
		res.coefs[n] -= b * c
	}
	for n, c := range res.coefs {
		if c == 0 {
			delete(res.coefs, n)
		}
	}
	res.rhs = utils.NewPosition(a*e.rhs.Row-b*p.rhs.Row, a*e.rhs.Col-b*p.rhs.Col)

	// Divide by the GCD of all its numbers to keep them small.
	if g := utils.GCD(append(lo.Values(res.coefs), res.rhs.Row, res.rhs.Col)...); g > 1 {
		for n := range res.coefs {
			res.coefs[n] /= g
		}
		res.rhs = utils.NewPosition(res.rhs.Row/g, res.rhs.Col/g)
	}
	return res
}

func solve(locations map[string][]definition) map[string]utils.Position {
	pivots := map[string]equation{}
	for name, defs := range locations {
		for _, d := range defs {
			e := d.equation(name)
			for _, n := range lo.Keys(e.coefs) {
				if p, ok := pivots[n]; ok {
					e = e.eliminate(n, p)
				}
			}
			if len(e.coefs) == 0 {
				if e.rhs != (utils.Position{}) {
					panic(fmt.Sprintf("a definition of %s contradicts the others", name))
				}
				continue
			}

			pivot := lo.MinBy(lo.Keys(e.coefs), func(a, b string) bool {
				return e.coefs[a]*e.coefs[a] < e.coefs[b]*e.coefs[b]
			})
			for n, p := range pivots {
				if _, ok := p.coefs[pivot]; ok {
					pivots[n] = p.eliminate(pivot, e)
				}
			}
			pivots[pivot] = e
		}
	}

	solved := map[string]utils.Position{}
	for name, e := range pivots {
		c := e.coefs[name]
		if len(e.coefs) == 1 && e.rhs.Row%c == 0 && e.rhs.Col%c == 0 {
			solved[name] = utils.NewPosition(e.rhs.Row/c, e.rhs.Col/c)
		}
	}
	return solved
}

func where(input arg, name string) string {
	p, ok := solve(input.locations)[name]
	if !ok {
		panic(fmt.Sprintf("%s can't be located at whole coordinates", name))
	}
	return fmt.Sprintf("%d,%d", p.Row, p.Col)
}

func part1(input arg) string {
	defer utils.Timer("part1")()

	return where(input, "SHOVEL")
}

func part2(input arg) string {
	defer utils.Timer("part2")()

	return where(input, "X")
}

func main() {
	loadFile("input.txt")

	fmt.Println("part1: ", part1(input))
	fmt.Println("part2: ", part2(input))
}
